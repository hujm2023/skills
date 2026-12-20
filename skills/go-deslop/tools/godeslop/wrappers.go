package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// detectWrappers 识别纯转发函数（Forwarder）和字段访问器（Accessor）。
// 构图阶段将穿透这些包装器，防止用薄 getter/setter 或无意义转发层规避 field-leak 与 shallow-package 检查。
func detectWrappers(m *Model) {
	// 1) 识别 Forwarder：函数体仅由单次直接转发调用组成（允许前导 nil/锁保护语句）。
	for _, item := range m.Items {
		if (item.Kind != ItemFunc && item.Kind != ItemMethod) || item.FuncDecl == nil || item.FuncDecl.Body == nil {
			continue
		}
		if item.IsInterfaceImpl {
			continue
		}
		if fw, ok := classifyForwarder(m, item); ok {
			if !forwarderReaches(m.Wrappers, fw.Target, item.ID) {
				m.Wrappers[item.ID] = fw
			}
		}
	}

	// 2) 识别 Accessor：接收者方法仅读取/返回或写入自身结构体字段。
	for _, item := range m.Items {
		if item.Kind != ItemMethod || item.Parent < 0 || item.FuncDecl == nil || item.FuncDecl.Body == nil {
			continue
		}
		if _, already := m.Wrappers[item.ID]; already {
			continue
		}
		if item.IsInterfaceImpl {
			continue
		}
		if acc, ok := classifyAccessor(m, item); ok {
			m.Wrappers[item.ID] = acc
		}
	}
}

func classifyForwarder(m *Model, item *Item) (Wrapper, bool) {
	stmts := stripLockAndNilGuards(item.FuncDecl.Body.List, item.FuncDecl)
	if len(stmts) != 1 {
		return Wrapper{}, false
	}

	var call *ast.CallExpr
	switch s := stmts[0].(type) {
	case *ast.ReturnStmt:
		if len(s.Results) != 1 {
			return Wrapper{}, false
		}
		c, ok := s.Results[0].(*ast.CallExpr)
		if !ok {
			return Wrapper{}, false
		}
		call = c
	case *ast.ExprStmt:
		c, ok := s.X.(*ast.CallExpr)
		if !ok {
			return Wrapper{}, false
		}
		call = c
	default:
		return Wrapper{}, false
	}

	// 检查实参是否仅转发参数、常量或接收者（不含复杂逻辑表达式）
	params := collectParamNames(item.FuncDecl)
	for _, arg := range call.Args {
		if !isSimpleForwardedArg(arg, params) {
			return Wrapper{}, false
		}
	}

	info := item.LoadedPkg.TypesInfo
	if info == nil {
		return Wrapper{}, false
	}

	targetID := ItemID(-1)
	var fields []ItemID

	switch fun := call.Fun.(type) {
	case *ast.Ident:
		if obj := info.Uses[fun]; obj != nil {
			targetID = resolveObjectItem(m, obj)
		}
	case *ast.SelectorExpr:
		if sel, ok := info.Selections[fun]; ok {
			targetID = resolveObjectItem(m, sel.Obj())
			// 若通过 recv.field.Method(...) 转发，记录经过的接收者字段
			fields = extractReceiverFields(m, info, item, fun.X)
		} else if obj := info.Uses[fun.Sel]; obj != nil {
			targetID = resolveObjectItem(m, obj)
		}
	}

	if targetID < 0 || targetID == item.ID {
		return Wrapper{}, false
	}
	target := m.Items[targetID]
	if target.Kind != ItemFunc && target.Kind != ItemMethod {
		return Wrapper{}, false
	}

	return Wrapper{
		Kind:   WrapperForwarder,
		Target: targetID,
		Fields: fields,
	}, true
}

func classifyAccessor(m *Model, item *Item) (Wrapper, bool) {
	stmts := stripLockAndNilGuards(item.FuncDecl.Body.List, item.FuncDecl)
	if len(stmts) != 1 {
		return Wrapper{}, false
	}
	info := item.LoadedPkg.TypesInfo
	if info == nil {
		return Wrapper{}, false
	}
	recvName := receiverIdentName(item.FuncDecl)
	if recvName == "" {
		return Wrapper{}, false
	}

	switch s := stmts[0].(type) {
	case *ast.ReturnStmt:
		if len(s.Results) != 1 {
			return Wrapper{}, false
		}
		res := s.Results[0]
		// 情况 A：直接返回 recv.field 或 &recv.field
		addrOf := false
		if u, ok := res.(*ast.UnaryExpr); ok && u.Op == token.AND {
			addrOf = true
			res = u.X
		}
		if sel, ok := res.(*ast.SelectorExpr); ok {
			if fid, ok := ownFieldFromSelector(m, info, item, recvName, sel); ok {
				ft := info.TypeOf(sel)
				if addrOf || isMutableReferenceType(ft) {
					return Wrapper{Kind: WrapperAccessor, Lent: []ItemID{fid}}, true
				}
				return Wrapper{Kind: WrapperAccessor, Copied: []ItemID{fid}}, true
			}
		}
		// 情况 B：len(recv.field) 或 recv.field != nil 属于纯值读
		if call, ok := res.(*ast.CallExpr); ok {
			if id, ok := call.Fun.(*ast.Ident); ok && (id.Name == "len" || id.Name == "cap") && len(call.Args) == 1 {
				if sel, ok := call.Args[0].(*ast.SelectorExpr); ok {
					if fid, ok := ownFieldFromSelector(m, info, item, recvName, sel); ok {
						return Wrapper{Kind: WrapperAccessor, Copied: []ItemID{fid}}, true
					}
				}
			}
		}
	case *ast.AssignStmt:
		// Setter: recv.field = param
		if s.Tok == token.ASSIGN && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
			if sel, ok := s.Lhs[0].(*ast.SelectorExpr); ok {
				if fid, ok := ownFieldFromSelector(m, info, item, recvName, sel); ok {
					params := collectParamNames(item.FuncDecl)
					if isSimpleForwardedArg(s.Rhs[0], params) {
						return Wrapper{Kind: WrapperAccessor, Lent: []ItemID{fid}}, true
					}
				}
			}
		}
	}

	return Wrapper{}, false
}

func ownFieldFromSelector(m *Model, info *types.Info, method *Item, recvName string, sel *ast.SelectorExpr) (ItemID, bool) {
	xIdent, ok := sel.X.(*ast.Ident)
	if !ok || xIdent.Name != recvName {
		return -1, false
	}
	selection, ok := info.Selections[sel]
	if !ok || selection.Kind() != types.FieldVal {
		return -1, false
	}
	fid := resolveObjectItem(m, selection.Obj())
	if fid < 0 || m.Items[fid].Parent != method.Parent {
		return -1, false
	}
	return fid, true
}

func extractReceiverFields(m *Model, info *types.Info, method *Item, expr ast.Expr) []ItemID {
	recvName := receiverIdentName(method.FuncDecl)
	if recvName == "" {
		return nil
	}
	var fields []ItemID
	cur := expr
	for {
		sel, ok := cur.(*ast.SelectorExpr)
		if !ok {
			break
		}
		if selection, ok := info.Selections[sel]; ok && selection.Kind() == types.FieldVal {
			if fid := resolveObjectItem(m, selection.Obj()); fid >= 0 && m.Items[fid].Parent == method.Parent {
				fields = append(fields, fid)
			}
		}
		cur = sel.X
	}
	if id, ok := cur.(*ast.Ident); ok && id.Name == recvName {
		return fields
	}
	return nil
}

func stripLockAndNilGuards(stmts []ast.Stmt, fn *ast.FuncDecl) []ast.Stmt {
	recvName := receiverIdentName(fn)
	out := make([]ast.Stmt, 0, len(stmts))
	for _, s := range stmts {
		// 跳过简单的 `if r == nil { return ... }` 防御语句
		if ifStmt, ok := s.(*ast.IfStmt); ok && ifStmt.Init == nil && ifStmt.Else == nil && len(ifStmt.Body.List) == 1 {
			if _, isRet := ifStmt.Body.List[0].(*ast.ReturnStmt); isRet && isNilGuardCond(ifStmt.Cond, recvName) {
				continue
			}
		}
		// 跳过简单的 `r.mu.Lock()` / `defer r.mu.Unlock()`
		if isLockStmt(s) {
			continue
		}
		out = append(out, s)
	}
	return out
}

func isNilGuardCond(cond ast.Expr, recvName string) bool {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.EQL {
		return false
	}
	if isNilIdent(bin.Y) {
		if id, ok := bin.X.(*ast.Ident); ok && id.Name == recvName {
			return true
		}
		if sel, ok := bin.X.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == recvName {
				return true
			}
		}
	}
	return false
}

func isLockStmt(s ast.Stmt) bool {
	var call *ast.CallExpr
	switch st := s.(type) {
	case *ast.ExprStmt:
		call, _ = st.X.(*ast.CallExpr)
	case *ast.DeferStmt:
		call = st.Call
	}
	if call == nil || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	name := sel.Sel.Name
	return name == "Lock" || name == "Unlock" || name == "RLock" || name == "RUnlock"
}

func collectParamNames(fn *ast.FuncDecl) map[string]bool {
	params := make(map[string]bool)
	if fn.Recv != nil {
		for _, f := range fn.Recv.List {
			for _, n := range f.Names {
				params[n.Name] = true
			}
		}
	}
	if fn.Type != nil && fn.Type.Params != nil {
		for _, f := range fn.Type.Params.List {
			for _, n := range f.Names {
				params[n.Name] = true
			}
		}
	}
	return params
}

func receiverIdentName(fn *ast.FuncDecl) string {
	if fn == nil || fn.Recv == nil || len(fn.Recv.List) == 0 || len(fn.Recv.List[0].Names) == 0 {
		return ""
	}
	return fn.Recv.List[0].Names[0].Name
}

func isSimpleForwardedArg(expr ast.Expr, params map[string]bool) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return params[e.Name] || e.Name == "nil" || e.Name == "true" || e.Name == "false"
	case *ast.BasicLit:
		return true
	case *ast.UnaryExpr:
		if e.Op == token.AND || e.Op == token.MUL {
			return isSimpleForwardedArg(e.X, params)
		}
	case *ast.SelectorExpr:
		if id, ok := e.X.(*ast.Ident); ok && (params[id.Name] || strings.HasPrefix(e.Sel.Name, "Err")) {
			return true
		}
	}
	return false
}

func forwarderReaches(wrappers map[ItemID]Wrapper, from, to ItemID) bool {
	cur := from
	for {
		if cur == to {
			return true
		}
		w, ok := wrappers[cur]
		if !ok || w.Kind != WrapperForwarder {
			return false
		}
		cur = w.Target
	}
}
