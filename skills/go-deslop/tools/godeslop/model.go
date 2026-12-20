package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
)

// ItemID 唯一标识语义模型中的一个声明项（类型、字段、方法、自由函数、包级变量）。
type ItemID int

// ItemKind 区分声明项的语义类别。
type ItemKind int

const (
	ItemType ItemKind = iota
	ItemField
	ItemMethod
	ItemFunc
	ItemVar
)

// Item 是语义模型中的单个声明项。
type Item struct {
	ID              ItemID
	PkgPath         string
	PkgRel          string
	Name            string // 例如 "Call"、"Call.state"、"Call.Close"、"NewCall"
	BareName        string // 例如 "state"、"Close"
	Kind            ItemKind
	Parent          ItemID // -1 表示顶层声明；字段/方法指向所属 ItemType
	Exported        bool
	TakesRecv       bool
	HoldsNothing    bool // 空标记字段（如 struct{} / noCopy）
	IsStruct        bool
	IsInterface     bool
	IsInterfaceImpl bool // 满足某个非空接口的方法（等价于 Rust trait_impl）
	IsConstructor   bool // 包内构造函数（New* / new*）或 Functional Option，用于豁免构造期字段初始化
	ConstructedType ItemID
	File            string
	Line            int
	Obj             types.Object
	FuncDecl        *ast.FuncDecl
	LoadedPkg       *LoadedPackage
}

// WrapperKind 区分反作弊透视识别出的包装函数类别。
type WrapperKind int

const (
	WrapperNone WrapperKind = iota
	WrapperForwarder
	WrapperAccessor
)

// Wrapper 记录纯转发器或字段访问器的目标，用于在构图时穿透外壳。
type Wrapper struct {
	Kind   WrapperKind
	Target ItemID   // Forwarder 的目标函数/方法
	Fields []ItemID // Forwarder 链路上经过的接收者字段，或 Accessor 访问的字段
	Lent   []ItemID // Accessor 泄露可变引用或执行写入的字段
	Copied []ItemID // Accessor 只读值拷贝的字段
}

// Reference 表示生产代码中的一次符号引用。
type Reference struct {
	FromPkg string
	File    string
	Line    int
	Holder  ItemID // 发起引用的函数/方法/变量（-1 表示包级）
	Target  ItemID // 被引用的声明项
	Copies  bool   // 对字段引用：是否仅作纯值读取（非写入、非取地址、非可变句柄暴露、非调方法）
}

// Model 是由 LoadedWorkspace 构建的语言级语义模型。
type Model struct {
	Root         string
	ModulePath   string
	Packages     []*LoadedPackage
	PkgByImport  map[string]*LoadedPackage
	Items        []*Item
	ObjToItem    map[types.Object]ItemID
	FieldToItem  map[fieldKey]ItemID
	MethodToItem map[methodKey]ItemID
	Wrappers     map[ItemID]Wrapper
	References   []Reference
}

type fieldKey struct {
	pkgPath   string
	typeName  string
	fieldName string
}

type methodKey struct {
	pkgPath    string
	typeName   string
	methodName string
}

func buildModel(ws *LoadedWorkspace, cfg Config) *Model {
	m := &Model{
		Root:         ws.Root,
		ModulePath:   ws.ModulePath,
		Packages:     ws.TargetPkgs,
		PkgByImport:  ws.PkgByImport,
		ObjToItem:    make(map[types.Object]ItemID),
		FieldToItem:  make(map[fieldKey]ItemID),
		MethodToItem: make(map[methodKey]ItemID),
		Wrappers:     make(map[ItemID]Wrapper),
	}

	// 第 1 阶段：收集全部生产声明项（类型、字段、方法、自由函数、包级变量）。
	for _, lp := range ws.TargetPkgs {
		collectPackageItems(m, ws.FileSet, lp)
	}

	// 第 2 阶段：基于真实类型系统识别满足非空接口的方法（等价于 Rust trait_impl）。
	markInterfaceImplementations(m, ws)

	// 第 3 阶段：识别包内构造函数与 Functional Option，避免把合法构造初始化误报为 field-leak。
	markConstructorsAndOptions(m)

	// 第 4 阶段：扫描生产代码中的真实引用关系（区分纯值读取与可变/写/方法调用操作）。
	for _, lp := range ws.TargetPkgs {
		collectPackageReferences(m, ws.FileSet, lp)
	}

	// 第 5 阶段：识别纯转发器（Forwarder）与字段访问器（Accessor）以实现反作弊穿透。
	detectWrappers(m)

	return m
}

func (m *Model) addItem(item *Item) ItemID {
	id := ItemID(len(m.Items))
	item.ID = id
	m.Items = append(m.Items, item)
	if item.Obj != nil {
		m.ObjToItem[item.Obj] = id
	}
	return id
}

func collectPackageItems(m *Model, fset *token.FileSet, lp *LoadedPackage) {
	if lp.TypesPkg == nil || lp.TypesInfo == nil {
		return
	}

	typeIDByName := make(map[string]ItemID)

	// 先收集所有包级类型声明
	for _, lf := range lp.Files {
		if lf.IsGenerated || lf.Syntax == nil {
			continue
		}
		for _, decl := range lf.Syntax.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || ts.Name == nil || ts.Name.Name == "_" {
					continue
				}
				obj := lp.TypesInfo.Defs[ts.Name]
				if obj == nil {
					continue
				}
				pos := fset.Position(ts.Name.Pos())
				isStruct := false
				isIface := false
				if named, ok := obj.Type().(*types.Named); ok {
					switch named.Underlying().(type) {
					case *types.Struct:
						isStruct = true
					case *types.Interface:
						isIface = true
					}
				} else if _, ok := ts.Type.(*ast.StructType); ok {
					isStruct = true
				} else if _, ok := ts.Type.(*ast.InterfaceType); ok {
					isIface = true
				}

				tid := m.addItem(&Item{
					PkgPath:     lp.ImportPath,
					PkgRel:      lp.RelDir,
					Name:        ts.Name.Name,
					BareName:    ts.Name.Name,
					Kind:        ItemType,
					Parent:      -1,
					Exported:    ts.Name.IsExported(),
					IsStruct:    isStruct,
					IsInterface: isIface,
					File:        lf.RelPath,
					Line:        pos.Line,
					Obj:         obj,
					LoadedPkg:   lp,
				})
				typeIDByName[ts.Name.Name] = tid

				// 注册结构体字段
				if isStruct {
					st, ok := obj.Type().Underlying().(*types.Struct)
					if ok {
						for f := range st.Fields() {
							if f.Name() == "_" {
								continue
							}
							fpos := fset.Position(f.Pos())
							fid := m.addItem(&Item{
								PkgPath:      lp.ImportPath,
								PkgRel:       lp.RelDir,
								Name:         ts.Name.Name + "." + f.Name(),
								BareName:     f.Name(),
								Kind:         ItemField,
								Parent:       tid,
								Exported:     f.Exported(),
								HoldsNothing: isZeroSizedMarker(f.Type(), f.Name()),
								File:         relFilePath(m.Root, fpos.Filename, lf.RelPath),
								Line:         fpos.Line,
								Obj:          f,
								LoadedPkg:    lp,
							})
							m.FieldToItem[fieldKey{lp.ImportPath, ts.Name.Name, f.Name()}] = fid
						}
					}
				}
			}
		}
	}

	// 再收集函数、方法与包级变量
	for _, lf := range lp.Files {
		if lf.IsGenerated || lf.Syntax == nil {
			continue
		}
		for _, decl := range lf.Syntax.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name == nil || d.Name.Name == "_" || d.Name.Name == "init" {
					continue
				}
				obj := lp.TypesInfo.Defs[d.Name]
				if obj == nil {
					continue
				}
				pos := fset.Position(d.Name.Pos())
				if d.Recv != nil && len(d.Recv.List) > 0 {
					recvName := receiverTypeName(d.Recv.List[0].Type)
					parentID, hasParent := typeIDByName[recvName]
					if !hasParent {
						parentID = -1
					}
					fullName := d.Name.Name
					if recvName != "" {
						fullName = recvName + "." + d.Name.Name
					}
					mid := m.addItem(&Item{
						PkgPath:         lp.ImportPath,
						PkgRel:          lp.RelDir,
						Name:            fullName,
						BareName:        d.Name.Name,
						Kind:            ItemMethod,
						Parent:          parentID,
						Exported:        d.Name.IsExported(),
						TakesRecv:       true,
						ConstructedType: -1,
						File:            lf.RelPath,
						Line:            pos.Line,
						Obj:             obj,
						FuncDecl:        d,
						LoadedPkg:       lp,
					})
					if recvName != "" {
						m.MethodToItem[methodKey{lp.ImportPath, recvName, d.Name.Name}] = mid
					}
				} else {
					m.addItem(&Item{
						PkgPath:         lp.ImportPath,
						PkgRel:          lp.RelDir,
						Name:            d.Name.Name,
						BareName:        d.Name.Name,
						Kind:            ItemFunc,
						Parent:          -1,
						Exported:        d.Name.IsExported(),
						ConstructedType: -1,
						File:            lf.RelPath,
						Line:            pos.Line,
						Obj:             obj,
						FuncDecl:        d,
						LoadedPkg:       lp,
					})
				}
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for _, name := range vs.Names {
						if name == nil || name.Name == "_" {
							continue
						}
						obj := lp.TypesInfo.Defs[name]
						if obj == nil {
							continue
						}
						pos := fset.Position(name.Pos())
						m.addItem(&Item{
							PkgPath:         lp.ImportPath,
							PkgRel:          lp.RelDir,
							Name:            name.Name,
							BareName:        name.Name,
							Kind:            ItemVar,
							Parent:          -1,
							Exported:        name.IsExported(),
							ConstructedType: -1,
							File:            lf.RelPath,
							Line:            pos.Line,
							Obj:             obj,
							LoadedPkg:       lp,
						})
					}
				}
			}
		}
	}
}

func markInterfaceImplementations(m *Model, ws *LoadedWorkspace) {
	// 按方法名索引工作区与已导入包中的全部非空接口
	ifacesByMethod := make(map[string][]*types.Interface)
	seenIfaces := make(map[*types.Interface]bool)

	addIface := func(iface *types.Interface) {
		if iface == nil || iface.NumMethods() == 0 || seenIfaces[iface] {
			return
		}
		seenIfaces[iface] = true
		for m := range iface.Methods() {
			mname := m.Name()
			ifacesByMethod[mname] = append(ifacesByMethod[mname], iface)
		}
	}

	// 内置 error 接口
	if errObj := types.Universe.Lookup("error"); errObj != nil {
		if iface, ok := errObj.Type().Underlying().(*types.Interface); ok {
			addIface(iface)
		}
	}

	// 扫描所有已加载包（包含标准库与第三方依赖）的包级接口定义
	for _, pkg := range ws.AllDeps {
		if pkg == nil || pkg.Scope() == nil {
			continue
		}
		for _, name := range pkg.Scope().Names() {
			obj := pkg.Scope().Lookup(name)
			tn, ok := obj.(*types.TypeName)
			if !ok {
				continue
			}
			if iface, ok := tn.Type().Underlying().(*types.Interface); ok {
				addIface(iface)
			}
		}
	}
	for _, lp := range ws.TargetPkgs {
		if lp.TypesInfo == nil {
			continue
		}
		for _, tv := range lp.TypesInfo.Types {
			if tv.Type == nil {
				continue
			}
			if iface, ok := tv.Type.Underlying().(*types.Interface); ok {
				addIface(iface)
			}
		}
	}

	// 判定每个导出方法是否实现某个非空接口，或属于 Go 标准库隐式协议方法（errors.Unwrap/Is/As 等）。
	for _, item := range m.Items {
		if item.Kind != ItemMethod || !item.Exported || item.Parent < 0 {
			continue
		}
		if isStdImplicitProtocolMethod(item) {
			item.IsInterfaceImpl = true
			continue
		}
		candidates := ifacesByMethod[item.BareName]
		if len(candidates) == 0 {
			continue
		}
		parent := m.Items[item.Parent]
		if parent.Obj == nil {
			continue
		}
		t := parent.Obj.Type()
		ptrT := types.NewPointer(t)
		for _, iface := range candidates {
			if types.Implements(t, iface) || types.Implements(ptrT, iface) {
				item.IsInterfaceImpl = true
				break
			}
		}
	}
}

func isStdImplicitProtocolMethod(item *Item) bool {
	switch item.BareName {
	case "Unwrap", "Is", "As", "Format", "MarshalJSON", "UnmarshalJSON", "MarshalText", "UnmarshalText", "Scan", "Value", "String", "Error":
		return true
	}
	return false
}

func markConstructorsAndOptions(m *Model) {
	for _, item := range m.Items {
		if item.Kind != ItemFunc || item.Obj == nil {
			continue
		}
		sig, ok := item.Obj.Type().(*types.Signature)
		if !ok {
			continue
		}
		// 1) 同包构造器：NewXxx / newXxx 返回同包具名结构体（或其指针）
		if strings.HasPrefix(item.BareName, "New") || strings.HasPrefix(item.BareName, "new") ||
			strings.HasPrefix(item.BareName, "Build") || strings.HasPrefix(item.BareName, "build") ||
			strings.HasPrefix(item.BareName, "Restore") || strings.HasPrefix(item.BareName, "Default") {
			if tid := returnedSamePkgStruct(m, item.PkgPath, sig); tid >= 0 {
				item.IsConstructor = true
				item.ConstructedType = tid
				continue
			}
		}
		// 2) Functional Option：WithXxx(...) Option，或直接接收 *SamePkgStruct 的配置函数
		if strings.HasPrefix(item.BareName, "With") || strings.HasPrefix(item.BareName, "with") {
			if tid := optionTargetSamePkgStruct(m, item.PkgPath, sig); tid >= 0 {
				item.IsConstructor = true
				item.ConstructedType = tid
			}
		}
	}
}

func returnedSamePkgStruct(m *Model, pkgPath string, sig *types.Signature) ItemID {
	for v := range sig.Results().Variables() {
		if tid := namedSamePkgStruct(m, pkgPath, v.Type()); tid >= 0 {
			return tid
		}
	}
	return -1
}

func optionTargetSamePkgStruct(m *Model, pkgPath string, sig *types.Signature) ItemID {
	for v := range sig.Results().Variables() {
		if optSig, ok := v.Type().Underlying().(*types.Signature); ok {
			if optSig.Params().Len() == 1 {
				if tid := namedSamePkgStruct(m, pkgPath, optSig.Params().At(0).Type()); tid >= 0 {
					return tid
				}
			}
		}
	}
	return -1
}

func namedSamePkgStruct(m *Model, pkgPath string, t types.Type) ItemID {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return -1
	}
	if named.Obj().Pkg().Path() != pkgPath {
		return -1
	}
	if id, ok := m.ObjToItem[named.Obj()]; ok && m.Items[id].IsStruct {
		return id
	}
	return -1
}

func collectPackageReferences(m *Model, fset *token.FileSet, lp *LoadedPackage) {
	if lp.TypesPkg == nil || lp.TypesInfo == nil {
		return
	}
	for _, lf := range lp.Files {
		if lf.IsGenerated || lf.Syntax == nil {
			continue
		}
		for _, decl := range lf.Syntax.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name == nil || d.Name.Name == "_" || d.Name.Name == "init" {
					continue
				}
				holderID := ItemID(-1)
				if obj := lp.TypesInfo.Defs[d.Name]; obj != nil {
					if id, ok := m.ObjToItem[obj]; ok {
						holderID = id
					}
				}
				walkNodeReferences(m, fset, lp, lf.RelPath, holderID, d)
			case *ast.GenDecl:
				if d.Tok != token.VAR && d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					switch sp := spec.(type) {
					case *ast.ValueSpec:
						holderID := ItemID(-1)
						if len(sp.Names) == 1 {
							if obj := lp.TypesInfo.Defs[sp.Names[0]]; obj != nil {
								if id, ok := m.ObjToItem[obj]; ok {
									holderID = id
								}
							}
						}
						walkNodeReferences(m, fset, lp, lf.RelPath, holderID, sp)
					case *ast.TypeSpec:
						holderID := ItemID(-1)
						if obj := lp.TypesInfo.Defs[sp.Name]; obj != nil {
							if id, ok := m.ObjToItem[obj]; ok {
								holderID = id
							}
						}
						walkNodeReferences(m, fset, lp, lf.RelPath, holderID, sp.Type)
					}
				}
			}
		}
	}
}

func walkNodeReferences(m *Model, fset *token.FileSet, lp *LoadedPackage, relFile string, holder ItemID, root ast.Node) {
	if root == nil {
		return
	}
	info := lp.TypesInfo
	var stack []ast.Node

	var visit func(n ast.Node)
	visit = func(n ast.Node) {
		if n == nil {
			return
		}
		// 结构体字面量中的 key（如 T{Field: val}）属于构造初始化，不视为 field-leak
		if kv, ok := n.(*ast.KeyValueExpr); ok && len(stack) > 0 {
			if _, isLit := stack[len(stack)-1].(*ast.CompositeLit); isLit {
				stack = append(stack, n)
				visit(kv.Value)
				stack = stack[:len(stack)-1]
				return
			}
		}

		// 处理 SelectorExpr（字段选择与方法选择）
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if selection, ok := info.Selections[sel]; ok {
				obj := selection.Obj()
				targetID := resolveObjectItem(m, obj)
				if targetID >= 0 {
					copies := true
					if selection.Kind() == types.FieldVal {
						copies = isPlainValueFieldRead(sel, stack, info)
					}
					pos := fset.Position(sel.Sel.Pos())
					m.References = append(m.References, Reference{
						FromPkg: lp.ImportPath,
						File:    relFile,
						Line:    pos.Line,
						Holder:  holder,
						Target:  targetID,
						Copies:  copies,
					})
				}
				// 只继续遍历接收者表达式，不再重复记录 sel.Sel
				stack = append(stack, n)
				visit(sel.X)
				stack = stack[:len(stack)-1]
				return
			}
			// 包限定标识符 pkg.Sym：由子节点 sel.Sel 的 Ident 处理
		}

		if id, ok := n.(*ast.Ident); ok {
			if obj := info.Uses[id]; obj != nil {
				targetID := resolveObjectItem(m, obj)
				if targetID >= 0 {
					pos := fset.Position(id.Pos())
					m.References = append(m.References, Reference{
						FromPkg: lp.ImportPath,
						File:    relFile,
						Line:    pos.Line,
						Holder:  holder,
						Target:  targetID,
						Copies:  true,
					})
				}
			}
			return
		}

		stack = append(stack, n)
		ast.Inspect(n, func(child ast.Node) bool {
			if child == nil || child == n {
				return true
			}
			visit(child)
			return false
		})
		stack = stack[:len(stack)-1]
	}

	visit(root)
}

func resolveObjectItem(m *Model, obj types.Object) ItemID {
	if obj == nil {
		return -1
	}
	if id, ok := m.ObjToItem[obj]; ok {
		return id
	}
	// 兜底处理通过 export data 导入的跨包对象（按 pkgPath + owner + name 对齐）
	if obj.Pkg() == nil {
		return -1
	}
	pkgPath := obj.Pkg().Path()
	switch o := obj.(type) {
	case *types.Func:
		sig, ok := o.Type().(*types.Signature)
		if ok && sig.Recv() != nil {
			tname := namedTypeName(sig.Recv().Type())
			if id, ok := m.MethodToItem[methodKey{pkgPath, tname, o.Name()}]; ok {
				return id
			}
		}
	case *types.Var:
		if o.IsField() {
			// 通过位置与名称反向查找（极少路径，正常拓扑顺序已共享指针）
			for fk, id := range m.FieldToItem {
				if fk.pkgPath == pkgPath && fk.fieldName == o.Name() {
					if m.Items[id].Obj != nil && m.Items[id].Obj.Pos() == o.Pos() {
						return id
					}
				}
			}
		}
	}
	return -1
}

// isPlainValueFieldRead 判断对字段 sel（如 x.items）的访问是否仅为“纯值读取”。
// 凡是写入、自增、取地址、索引写入、发送 channel、作为方法调用接收者、
// 传入 append/delete/copy/clear/close，或把可变引用类型字段（slice/map/chan/指针/锁）
// 直接交出/使用，均返回 false（非纯值拷贝）。
func isPlainValueFieldRead(sel *ast.SelectorExpr, ancestors []ast.Node, info *types.Info) bool {
	if len(ancestors) == 0 {
		return true
	}
	var child ast.Node = sel
	for i, parent := range slices.Backward(ancestors) {
		switch p := parent.(type) {
		case *ast.ParenExpr:
			child = p
			continue
		case *ast.AssignStmt:
			for _, lhs := range p.Lhs {
				if lhs == child {
					return false
				}
			}
		case *ast.IncDecStmt:
			if p.X == child {
				return false
			}
		case *ast.SendStmt:
			if p.Chan == child {
				return false
			}
		case *ast.UnaryExpr:
			if p.Op == token.AND && p.X == child {
				return false
			}
		case *ast.IndexExpr:
			if p.X == child {
				// 检查索引结果是否被写入或调方法
				child = p
				continue
			}
		case *ast.SelectorExpr:
			if p.X == child {
				// x.field.Method(...) 或 x.field.SubField = ...
				if i > 0 {
					if call, ok := ancestors[i-1].(*ast.CallExpr); ok && call.Fun == p {
						return false
					}
				}
				child = p
				continue
			}
		case *ast.CallExpr:
			if ident, ok := p.Fun.(*ast.Ident); ok {
				switch ident.Name {
				case "len", "cap":
					return true
				case "append", "delete", "copy", "clear", "close":
					if len(p.Args) > 0 && p.Args[0] == child {
						return false
					}
				}
			}
			// 作为实参传递给其他函数时，若字段是可变引用类型则视为句柄外泄
			if selType := info.TypeOf(sel); selType != nil && isMutableReferenceType(selType) {
				return false
			}
		case *ast.BinaryExpr:
			// 与 nil 判空属于纯读
			if (p.Op == token.EQL || p.Op == token.NEQ) && (isNilIdent(p.X) || isNilIdent(p.Y)) {
				return true
			}
		case *ast.ReturnStmt:
			if selType := info.TypeOf(sel); selType != nil && isMutableReferenceType(selType) {
				return false
			}
		}
		break
	}
	return true
}

func isNilIdent(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "nil"
}

// isMutableReferenceType 判断类型是否携带共享可变状态或同步原语所有权。
func isMutableReferenceType(t types.Type) bool {
	if t == nil {
		return false
	}
	if named, ok := t.(*types.Named); ok && named.Obj() != nil && named.Obj().Pkg() != nil {
		full := named.Obj().Pkg().Path() + "." + named.Obj().Name()
		if full == "time.Time" || full == "time.Duration" {
			return false
		}
		if strings.HasPrefix(named.Obj().Pkg().Path(), "sync") {
			return true
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan:
		return true
	case *types.Basic:
		return false
	case *types.Struct:
		for f := range u.Fields() {
			if isMutableReferenceType(f.Type()) {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func isZeroSizedMarker(t types.Type, name string) bool {
	if strings.Contains(strings.ToLower(name), "nocopy") {
		return true
	}
	if t == nil {
		return false
	}
	if st, ok := t.Underlying().(*types.Struct); ok && st.NumFields() == 0 {
		return true
	}
	return false
}

func receiverTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return receiverTypeName(e.X)
	case *ast.IndexExpr:
		return receiverTypeName(e.X)
	case *ast.IndexListExpr:
		return receiverTypeName(e.X)
	case *ast.Ident:
		return e.Name
	default:
		return ""
	}
}

func namedTypeName(t types.Type) string {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if named, ok := t.(*types.Named); ok && named.Obj() != nil {
		return named.Obj().Name()
	}
	return ""
}

func relFilePath(root, abs, fallback string) string {
	if abs == "" {
		return fallback
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return fallback
	}
	return filepath.ToSlash(rel)
}
