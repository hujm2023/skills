package main

import "slices"

// ThingID 唯一标识语义图中的顶层事物（具名类型及其全部字段/方法、包级自由函数、包级变量）。
type ThingID int

// TangleID 唯一标识一个大小 >= 2 的强连通分量。
type TangleID int

// Thing 表示语义依赖图中的一个节点。
type Thing struct {
	ID      ThingID
	Item    ItemID
	PkgPath string
	PkgRel  string
}

// Use 表示穿透 Wrapper 后的一条有效使用边。
type Use struct {
	RefIndex int
	User     ThingID // -1 表示无宿主
	Target   ItemID  // 穿透包装器后的最终目标项
	Through  ItemID  // 若经由包装器到达，记录该包装器 ItemID，否则为 -1
	Copies   bool    // 对字段而言：是否仅作纯值读取
}

// Graph 持有 Thing 节点、穿透后的 Use 边，以及 Tarjan 算法求出的全部强连通缠结（Tangles）。
type Graph struct {
	Things   []Thing
	ThingOf  []ThingID // ItemID -> ThingID（-1 表示未归属）
	Uses     []Use
	Tangles  [][]ThingID
	TangleOf []TangleID // ThingID -> TangleID（-1 表示不在环中）
}

func buildGraph(m *Model) *Graph {
	thingOf := make([]ThingID, len(m.Items))
	for i := range thingOf {
		thingOf[i] = -1
	}
	ofRoot := make([]ThingID, len(m.Items))
	for i := range ofRoot {
		ofRoot[i] = -1
	}

	var things []Thing
	for idx, item := range m.Items {
		root := ItemID(idx)
		for m.Items[root].Parent >= 0 {
			root = m.Items[root].Parent
		}
		rItem := m.Items[root]
		if rItem.Kind != ItemType && rItem.Kind != ItemFunc && rItem.Kind != ItemVar {
			continue
		}
		tid := ofRoot[root]
		if tid < 0 {
			tid = ThingID(len(things))
			things = append(things, Thing{
				ID:      tid,
				Item:    root,
				PkgPath: rItem.PkgPath,
				PkgRel:  rItem.PkgRel,
			})
			ofRoot[root] = tid
		}
		thingOf[idx] = tid
		_ = item
	}

	// 穿透 Wrapper 解析全部生产引用
	var uses []Use
	for refIdx, ref := range m.References {
		if ref.Holder >= 0 {
			if _, isWrap := m.Wrappers[ref.Holder]; isWrap {
				continue
			}
		}
		user := ThingID(-1)
		if ref.Holder >= 0 {
			user = thingOf[ref.Holder]
		}
		through := ItemID(-1)
		if _, isWrap := m.Wrappers[ref.Target]; isWrap {
			through = ref.Target
		}
		for _, resolved := range resolveBehind(m, ref) {
			if thingOf[resolved.item] >= 0 {
				uses = append(uses, Use{
					RefIndex: refIdx,
					User:     user,
					Target:   resolved.item,
					Through:  through,
					Copies:   resolved.copies,
				})
			}
		}
	}

	// 构建 Thing -> Thing 有向邻接表并求强连通分量
	adj := make([][]int, len(things))
	seenEdge := make(map[[2]int]bool)
	for _, u := range uses {
		if u.User < 0 {
			continue
		}
		used := thingOf[u.Target]
		if used < 0 || u.User == used {
			continue
		}
		// 构造函数/Option 指向它构造的类型是正常创建关系，但被构造类型若不反向引用构造函数则不成环。
		edge := [2]int{int(u.User), int(used)}
		if !seenEdge[edge] {
			seenEdge[edge] = true
			adj[edge[0]] = append(adj[edge[0]], edge[1])
		}
	}
	for i := range adj {
		slices.Sort(adj[i])
	}

	rawSCCs := tarjanSCC(adj)
	tangles := make([][]ThingID, 0, len(rawSCCs))
	tangleOf := make([]TangleID, len(things))
	for i := range tangleOf {
		tangleOf[i] = -1
	}
	for _, scc := range rawSCCs {
		members := make([]ThingID, len(scc))
		tid := TangleID(len(tangles))
		for i, v := range scc {
			members[i] = ThingID(v)
			tangleOf[v] = tid
		}
		tangles = append(tangles, members)
	}

	return &Graph{
		Things:   things,
		ThingOf:  thingOf,
		Uses:     uses,
		Tangles:  tangles,
		TangleOf: tangleOf,
	}
}

type resolvedTarget struct {
	item   ItemID
	copies bool
}

func resolveBehind(m *Model, ref Reference) []resolvedTarget {
	var out []resolvedTarget
	cur := ref.Target
	for range 32 {
		w, ok := m.Wrappers[cur]
		if !ok {
			direct := cur == ref.Target
			out = append(out, resolvedTarget{item: cur, copies: direct && ref.Copies})
			return out
		}
		switch w.Kind {
		case WrapperForwarder:
			for _, f := range w.Fields {
				out = append(out, resolvedTarget{item: f, copies: true})
			}
			cur = w.Target
		case WrapperAccessor:
			for _, f := range w.Lent {
				out = append(out, resolvedTarget{item: f, copies: false})
			}
			for _, f := range w.Copied {
				out = append(out, resolvedTarget{item: f, copies: true})
			}
			return out
		default:
			out = append(out, resolvedTarget{item: cur, copies: ref.Copies})
			return out
		}
	}
	out = append(out, resolvedTarget{item: cur, copies: ref.Copies})
	return out
}

// tarjanSCC 返回所有大小 >= 2 的强连通分量（按成员编号升序排列）。
func tarjanSCC(adj [][]int) [][]int {
	n := len(adj)
	index := 0
	indices := make([]int, n)
	lowlink := make([]int, n)
	onStack := make([]bool, n)
	for i := range indices {
		indices[i] = -1
	}
	var stack []int
	var sccs [][]int

	var strongConnect func(v int)
	strongConnect = func(v int) {
		indices[v] = index
		lowlink[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true

		for _, w := range adj[v] {
			if indices[w] == -1 {
				strongConnect(w)
				if lowlink[w] < lowlink[v] {
					lowlink[v] = lowlink[w]
				}
			} else if onStack[w] {
				if indices[w] < lowlink[v] {
					lowlink[v] = indices[w]
				}
			}
		}

		if lowlink[v] == indices[v] {
			var comp []int
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				if w == v {
					break
				}
			}
			if len(comp) >= 2 {
				slices.Sort(comp)
				sccs = append(sccs, comp)
			}
		}
	}

	for v := range n {
		if indices[v] == -1 {
			strongConnect(v)
		}
	}
	return sccs
}
