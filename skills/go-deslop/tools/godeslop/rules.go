package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// Rule 标识 godeslop 支持的 7 条结构检查规则。
type Rule string

const (
	RuleLayerViolation Rule = "layer-violation"
	RuleTangle         Rule = "tangle"
	RuleFieldLeak      Rule = "field-leak"
	RuleShallowPackage Rule = "shallow-package"
	RuleOverExported   Rule = "over-exported"
	RuleWideDirectory  Rule = "wide-directory"
	RuleLongFile       Rule = "long-file"
)

var allRules = map[Rule]bool{
	RuleLayerViolation: true,
	RuleTangle:         true,
	RuleFieldLeak:      true,
	RuleShallowPackage: true,
	RuleOverExported:   true,
	RuleWideDirectory:  true,
	RuleLongFile:       true,
}

// Location 定位源码文件与行号。
type Location struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// PictureKind 区分诊断附带的 ASCII 结构图样式。
type PictureKind string

const (
	PictureNone   PictureKind = ""
	PictureCircle PictureKind = "circle"
	PictureSpread PictureKind = "spread"
	PictureLists  PictureKind = "lists"
	PictureBar    PictureKind = "bar"
)

// CircleStep 描述循环依赖图中的一步。
type CircleStep struct {
	Member string   `json:"member"`
	Site   Location `json:"site"`
	Uses   string   `json:"uses"`
}

// SpreadModule 描述字段泄漏到的单个包及引用点数量。
type SpreadModule struct {
	Count  int    `json:"count"`
	Module string `json:"module"`
}

// ListEntry 描述浅模块中超长清单的名称和长度。
type ListEntry struct {
	Label  string `json:"label"`
	Length int    `json:"length"`
}

// Picture 是供文本渲染与 JSON/SARIF 输出的结构化图模型。
type Picture struct {
	Kind    PictureKind    `json:"kind,omitempty"`
	Steps   []CircleStep   `json:"steps,omitempty"`
	Rest    string         `json:"rest,omitempty"`
	Owner   string         `json:"owner,omitempty"`
	Field   string         `json:"field,omitempty"`
	Modules []SpreadModule `json:"modules,omitempty"`
	Others  []string       `json:"others,omitempty"`
	Shown   int            `json:"shown,omitempty"`
	Hidden  int            `json:"hidden,omitempty"`
	Lists   []ListEntry    `json:"lists,omitempty"`
	Label   string         `json:"label,omitempty"`
	Length  int            `json:"length,omitempty"`
	Most    int            `json:"most,omitempty"`
}

// Diagnostic 表示一条确定性的结构检查发现。
type Diagnostic struct {
	Rule     Rule      `json:"rule"`
	Key      string    `json:"key"`
	Message  string    `json:"message"`
	Location *Location `json:"location,omitempty"`
	Notes    []string  `json:"notes,omitempty"`
	Picture  Picture   `json:"picture,omitzero"`
}

func runChecks(m *Model, g *Graph, cfg Config) []Diagnostic {
	var diags []Diagnostic
	if cfg.ruleEnabled(RuleLayerViolation) {
		diags = append(diags, checkLayerViolations(m, cfg)...)
	}
	if cfg.ruleEnabled(RuleTangle) {
		diags = append(diags, checkTangles(m, g)...)
	}
	if cfg.ruleEnabled(RuleFieldLeak) {
		diags = append(diags, checkFieldLeaks(m, g)...)
	}
	if cfg.ruleEnabled(RuleShallowPackage) {
		diags = append(diags, checkShallowPackages(m, g, cfg)...)
	}
	if cfg.ruleEnabled(RuleOverExported) && cfg.CheckOverExported {
		diags = append(diags, checkOverExported(m, g)...)
	}
	if cfg.ruleEnabled(RuleWideDirectory) || cfg.ruleEnabled(RuleLongFile) {
		diags = append(diags, checkLayout(m, cfg)...)
	}

	sort.Slice(diags, func(i, j int) bool {
		if diags[i].Rule != diags[j].Rule {
			return diags[i].Rule < diags[j].Rule
		}
		return diags[i].Key < diags[j].Key
	})
	return diags
}

// checkLayerViolations 检查包级单向依赖违背与垃圾桶包名。
func checkLayerViolations(m *Model, cfg Config) []Diagnostic {
	var diags []Diagnostic
	bannedSet := make(map[string]bool, len(cfg.BannedPkgNames))
	for _, b := range cfg.BannedPkgNames {
		bannedSet[strings.ToLower(strings.TrimSpace(b))] = true
	}

	for _, lp := range m.Packages {
		rel := lp.RelDir
		base := strings.ToLower(filepath.Base(rel))
		if rel != "" && bannedSet[base] {
			loc := firstProdLocation(lp)
			diags = append(diags, Diagnostic{
				Rule:     RuleLayerViolation,
				Key:      "grab-bag:" + rel,
				Message:  fmt.Sprintf("package `%s` uses grab-bag name `%s`; organize by capability instead", rel, base),
				Location: loc,
				Notes:    []string{"grab-bag packages accumulate unrelated types and become hub dependencies"},
			})
		}

		for _, lr := range cfg.LayerRules {
			if !matchesAnySegment(rel, lp.ImportPath, lr.FromMatch) {
				continue
			}
			for _, imp := range lp.Imports {
				if !matchesAnyImport(imp, m.ModulePath, lr.DenyImports) {
					continue
				}
				loc := findImportLocation(lp, imp)
				diags = append(diags, Diagnostic{
					Rule:     RuleLayerViolation,
					Key:      fmt.Sprintf("%s:%s->%s", lr.Name, rel, shortenImport(imp, m.ModulePath)),
					Message:  fmt.Sprintf("`%s` imports forbidden `%s` (%s)", rel, shortenImport(imp, m.ModulePath), lr.Name),
					Location: loc,
					Notes:    []string{lr.Description},
				})
			}
		}
	}
	return diags
}

func matchesAnySegment(rel, impPath string, patterns []string) bool {
	rel = filepath.ToSlash(rel)
	for _, p := range patterns {
		p = filepath.ToSlash(p)
		if strings.HasSuffix(p, "/") {
			if strings.HasPrefix(rel, p) || strings.Contains("/"+rel+"/", "/"+p) {
				return true
			}
		} else if rel == p || strings.HasPrefix(rel, p+"/") || strings.Contains("/"+rel+"/", p+"/") || strings.HasSuffix("/"+rel, p) || strings.Contains(impPath, p) {
			return true
		}
	}
	return false
}

func matchesAnyImport(imp, modulePath string, denies []string) bool {
	short := shortenImport(imp, modulePath)
	for _, d := range denies {
		if trimmed, ok := strings.CutPrefix(d, "/"); ok {
			// 匹配本模块子路径或特定片段
			if strings.HasSuffix(d, "/") {
				if strings.HasPrefix(short, trimmed) || strings.Contains(imp, d) {
					return true
				}
			} else if short == trimmed || strings.HasPrefix(short, trimmed+"/") || strings.Contains("/"+short+"/", d+"/") || strings.HasSuffix("/"+short, d) {
				return true
			}
		} else if strings.HasSuffix(d, "/") {
			if strings.HasPrefix(imp, d) || strings.HasPrefix(short, d) {
				return true
			}
		} else if imp == d || strings.HasPrefix(imp, d+"/") || short == d || strings.HasPrefix(short, d+"/") {
			return true
		}
	}
	return false
}

func findImportLocation(lp *LoadedPackage, targetImp string) *Location {
	for _, lf := range lp.Files {
		if lf.IsGenerated || lf.Syntax == nil {
			continue
		}
		for _, imp := range lf.Syntax.Imports {
			val := strings.Trim(imp.Path.Value, `"`)
			if val == targetImp {
				// 粗略行号回退为 1；如有精确 pos 则由 FileSet 解析，此处简化取 import 所在文件首部。
				return &Location{File: lf.RelPath, Line: 1}
			}
		}
	}
	return firstProdLocation(lp)
}

// checkTangles 检查跨包或单包内超过 HELD_IN_MIND(7) 个成员的强连通缠结。
func checkTangles(m *Model, g *Graph) []Diagnostic {
	type tieData struct {
		items   map[ItemID]bool
		holders map[ItemID]bool
		sites   []Location
	}
	type tangleAcc struct {
		pkgs map[string]bool
		ties map[[2]ThingID]*tieData
	}

	accs := make([]tangleAcc, len(g.Tangles))
	for i, members := range g.Tangles {
		pkgs := make(map[string]bool)
		for _, tid := range members {
			pkgs[g.Things[tid].PkgRel] = true
		}
		accs[i] = tangleAcc{pkgs: pkgs, ties: make(map[[2]ThingID]*tieData)}
	}

	for _, u := range g.Uses {
		if u.User < 0 {
			continue
		}
		used := g.ThingOf[u.Target]
		if used < 0 || used == u.User {
			continue
		}
		t1, t2 := g.TangleOf[u.User], g.TangleOf[used]
		if t1 < 0 || t1 != t2 {
			continue
		}
		ref := m.References[u.RefIndex]
		acc := &accs[t1]
		if lp, ok := m.PkgByImport[ref.FromPkg]; ok {
			acc.pkgs[lp.RelDir] = true
		}
		key := [2]ThingID{u.User, used}
		td := acc.ties[key]
		if td == nil {
			td = &tieData{
				items:   make(map[ItemID]bool),
				holders: make(map[ItemID]bool),
			}
			acc.ties[key] = td
		}
		td.items[u.Target] = true
		if ref.Holder >= 0 {
			td.holders[ref.Holder] = true
		}
		td.sites = append(td.sites, Location{File: ref.File, Line: ref.Line})
	}

	var diags []Diagnostic
	for idx, members := range g.Tangles {
		acc := accs[idx]
		if len(acc.pkgs) <= 1 && len(members) <= HeldInMind {
			continue
		}

		memberNames := make([]string, len(members))
		for i, tid := range members {
			memberNames[i] = fullThingName(m, g, tid)
		}
		slices.Sort(memberNames)

		type namedTie struct {
			user string
			used string
			cost int
			site Location
			desc string
			uses string
		}
		var ties []namedTie
		for k, td := range acc.ties {
			sort.Slice(td.sites, func(i, j int) bool {
				if td.sites[i].File != td.sites[j].File {
					return td.sites[i].File < td.sites[j].File
				}
				return td.sites[i].Line < td.sites[j].Line
			})
			site := td.sites[0]
			var itemNames []string
			for iid := range td.items {
				itemNames = append(itemNames, m.Items[iid].Name)
			}
			slices.Sort(itemNames)
			uName := fullThingName(m, g, k[0])
			vName := fullThingName(m, g, k[1])
			usesDesc := "uses " + listed(itemNames)
			if len(td.holders) == 1 {
				for h := range td.holders {
					usesDesc = m.Items[h].Name + " uses " + listed(itemNames)
				}
			}
			ties = append(ties, namedTie{
				user: uName,
				used: vName,
				cost: len(td.items),
				site: site,
				desc: fmt.Sprintf("%s:%d: `%s` knows `%s` by %s: %s", site.File, site.Line, uName, vName, counted(len(td.items), "item"), listed(itemNames)),
				uses: usesDesc,
			})
		}

		sort.Slice(ties, func(i, j int) bool {
			if ties[i].cost != ties[j].cost {
				return ties[i].cost < ties[j].cost
			}
			if ties[i].user != ties[j].user {
				return ties[i].user < ties[j].user
			}
			return ties[i].used < ties[j].used
		})

		notes := []string{"members: " + listed(memberNames)}
		if len(acc.pkgs) > 1 {
			var pkgList []string
			for p := range acc.pkgs {
				pkgList = append(pkgList, p)
			}
			slices.Sort(pkgList)
			notes = append(notes, "written in: "+listed(pkgList))
		}
		for i, t := range ties {
			if i >= HeldInMind {
				notes = append(notes, fmt.Sprintf("and %s", counted(len(ties)-HeldInMind, "more tie")))
				break
			}
			notes = append(notes, t.desc)
		}

		// 求通过最便宜切断边的最短环
		var steps []CircleStep
		var loc *Location
		if len(ties) > 0 {
			l := ties[0].site
			loc = &l
			circleIdxs := shortestCircle(len(ties), func(i int) (string, string) {
				return ties[i].user, ties[i].used
			})
			for _, ci := range circleIdxs {
				steps = append(steps, CircleStep{
					Member: ties[ci].user,
					Site:   ties[ci].site,
					Uses:   ties[ci].uses,
				})
			}
		}

		var leftOut []string
		if rem := len(members) - len(steps); rem > 0 {
			leftOut = append(leftOut, counted(rem, "more thing"))
		}
		if rem := len(ties) - len(steps); rem > 0 {
			leftOut = append(leftOut, counted(rem, "more tie"))
		}
		rest := ""
		if len(leftOut) > 0 {
			rest = "not drawn: " + strings.Join(leftOut, ", ")
		}

		var msg string
		if len(acc.pkgs) == 1 {
			onlyPkg := ""
			for p := range acc.pkgs {
				onlyPkg = p
			}
			msg = fmt.Sprintf("%d things know each other in a circle, all in `%s`", len(members), onlyPkg)
		} else {
			msg = fmt.Sprintf("%d things know each other in a circle, across %s", len(members), counted(len(acc.pkgs), "package"))
		}

		diags = append(diags, Diagnostic{
			Rule:     RuleTangle,
			Key:      strings.Join(memberNames, ","),
			Message:  msg,
			Location: loc,
			Notes:    notes,
			Picture: Picture{
				Kind:  PictureCircle,
				Steps: steps,
				Rest:  rest,
			},
		})
	}
	return diags
}

// checkFieldLeaks 检查守卫型 struct 的字段是否被外部（含同包自由函数/其他类型、以及经由可变 getter/setter）修改或暴露可变句柄。
func checkFieldLeaks(m *Model, g *Graph) []Diagnostic {
	fieldsByThing := make(map[ThingID][]ItemID)
	for idx, item := range m.Items {
		if item.Kind != ItemField || item.HoldsNothing || item.Parent < 0 {
			continue
		}
		if !m.Items[item.Parent].IsStruct {
			continue
		}
		tid := g.ThingOf[idx]
		if tid >= 0 {
			fieldsByThing[tid] = append(fieldsByThing[tid], ItemID(idx))
		}
	}

	outside := make(map[ItemID][]Use)
	working := make(map[ThingID]bool)

	for _, u := range g.Uses {
		field := m.Items[u.Target]
		if field.Kind != ItemField {
			continue
		}
		owner := g.ThingOf[u.Target]
		if owner < 0 {
			continue
		}
		ref := m.References[u.RefIndex]
		tangle := g.TangleOf[owner]

		isInsider := false
		if u.User >= 0 {
			if u.User == owner || (tangle >= 0 && g.TangleOf[u.User] == tangle) {
				isInsider = true
			}
		}
		// 豁免同包构造函数与 Functional Option 的构造期字段初始化
		if !isInsider && ref.Holder >= 0 {
			h := m.Items[ref.Holder]
			if h.IsConstructor && h.ConstructedType == m.Items[u.Target].Parent {
				isInsider = true
			}
		}

		if !isInsider {
			outside[u.Target] = append(outside[u.Target], u)
		} else if u.User == owner && ref.Holder >= 0 {
			h := m.Items[ref.Holder]
			if h.Kind == ItemMethod && h.TakesRecv {
				working[owner] = true
			}
		}
	}

	var diags []Diagnostic
	for owner, fields := range fieldsByThing {
		// 只有“守卫型 struct”（至少包含 1 个未导出非标记字段且未被外部可变访问，
		// 并且至少有 1 个自身非包装方法操作字段）才检查 field-leak。
		// 全部字段均为导出的结构体在 Go 中属于纯数据记录 / DTO / Wire / Config，自动豁免。
		keptAny := false
		for _, fid := range fields {
			if m.Items[fid].Exported {
				continue
			}
			ou := outside[fid]
			if len(ou) == 0 {
				keptAny = true
				break
			}
			allCopies := true
			for _, u := range ou {
				if !u.Copies {
					allCopies = false
					break
				}
			}
			if allCopies {
				keptAny = true
				break
			}
		}
		if !keptAny || !working[owner] {
			continue
		}

		ownerItem := m.Items[g.Things[owner].Item]
		for _, fid := range fields {
			var leaks []Use
			for _, u := range outside[fid] {
				if !u.Copies {
					leaks = append(leaks, u)
				}
			}
			if len(leaks) == 0 {
				continue
			}

			fieldItem := m.Items[fid]
			sites := make(map[Location]string)
			pkgSites := make(map[string]map[Location]bool)

			for _, u := range leaks {
				ref := m.References[u.RefIndex]
				loc := Location{File: ref.File, Line: ref.Line}
				pkgRel := ref.FromPkg
				if lp, ok := m.PkgByImport[ref.FromPkg]; ok {
					pkgRel = lp.RelDir
				}
				userDesc := pkgRel
				if ref.Holder >= 0 {
					h := m.Items[ref.Holder]
					userDesc = h.PkgRel + "." + h.Name
				}
				through := ""
				if u.Through >= 0 {
					through = fmt.Sprintf(", through `%s`", m.Items[u.Through].Name)
				}
				if _, exists := sites[loc]; !exists {
					sites[loc] = fmt.Sprintf("`%s`%s", userDesc, through)
				}
				if pkgSites[pkgRel] == nil {
					pkgSites[pkgRel] = make(map[Location]bool)
				}
				pkgSites[pkgRel][loc] = true
			}

			sortedLocs := make([]Location, 0, len(sites))
			for loc := range sites {
				sortedLocs = append(sortedLocs, loc)
			}
			sort.Slice(sortedLocs, func(i, j int) bool {
				if sortedLocs[i].File != sortedLocs[j].File {
					return sortedLocs[i].File < sortedLocs[j].File
				}
				return sortedLocs[i].Line < sortedLocs[j].Line
			})

			var notes []string
			for i, loc := range sortedLocs {
				if i >= HeldInMind {
					notes = append(notes, fmt.Sprintf("and %s", counted(len(sortedLocs)-HeldInMind, "more place")))
					break
				}
				notes = append(notes, fmt.Sprintf("%s:%d: %s", loc.File, loc.Line, sites[loc]))
			}

			modules := make([]SpreadModule, 0, len(pkgSites))
			for p, ls := range pkgSites {
				modules = append(modules, SpreadModule{Count: len(ls), Module: p})
			}
			sort.Slice(modules, func(i, j int) bool {
				if modules[i].Count != modules[j].Count {
					return modules[i].Count > modules[j].Count
				}
				return modules[i].Module < modules[j].Module
			})
			totalModules := len(modules)
			if len(modules) > HeldInMind {
				extraCount := 0
				for _, em := range modules[HeldInMind:] {
					extraCount += em.Count
				}
				moreMods := len(modules) - HeldInMind
				modules = append(modules[:HeldInMind], SpreadModule{
					Count:  extraCount,
					Module: fmt.Sprintf("in %s", counted(moreMods, "more package")),
				})
			}

			var alsoKnown, kept []string
			for _, other := range fields {
				if other == fid {
					continue
				}
				ou := outside[other]
				if len(ou) == 0 {
					kept = append(kept, m.Items[other].BareName)
				} else {
					leaked := false
					for _, u := range ou {
						if !u.Copies {
							leaked = true
							break
						}
					}
					if leaked {
						alsoKnown = append(alsoKnown, m.Items[other].BareName)
					}
				}
			}
			var others []string
			if len(alsoKnown) > 0 {
				others = append(others, "also leaked: "+listed(alsoKnown))
			}
			if len(kept) > 0 {
				others = append(others, "kept: "+listed(kept))
			}

			firstLoc := sortedLocs[0]
			key := fmt.Sprintf("%s.%s", ownerItem.PkgRel, fieldItem.Name)
			diags = append(diags, Diagnostic{
				Rule:     RuleFieldLeak,
				Key:      key,
				Message:  fmt.Sprintf("`%s` is mutated/exposed outside `%s`: %s in %s", fieldItem.Name, ownerItem.Name, counted(len(sortedLocs), "place"), counted(totalModules, "package")),
				Location: &firstLoc,
				Notes:    notes,
				Picture: Picture{
					Kind:    PictureSpread,
					Owner:   ownerItem.PkgRel + "." + ownerItem.Name,
					Field:   fieldItem.BareName,
					Modules: modules,
					Others:  others,
				},
			})
		}
	}
	return diags
}

// checkShallowPackages 检查非纯契约包的浅模块异味（剔除接口实现方法与包装器）。
func checkShallowPackages(m *Model, g *Graph, cfg Config) []Diagnostic {
	// 统计哪些包包含守卫型结构体（区分行为包与纯 Schema/Wire/DTO 契约包）
	hasGuardingStruct := make(map[string]bool)
	pkgStructCount := make(map[string]int)
	pkgMethodCount := make(map[string]int)
	for _, item := range m.Items {
		if item.Kind == ItemType && item.IsStruct {
			pkgStructCount[item.PkgPath]++
		}
		if item.Kind == ItemMethod && !item.IsInterfaceImpl {
			if _, isWrap := m.Wrappers[item.ID]; !isWrap {
				pkgMethodCount[item.PkgPath]++
			}
		}
		if item.Kind == ItemField && !item.Exported && !item.HoldsNothing {
			hasGuardingStruct[item.PkgPath] = true
		}
	}

	isWorking := func(id ItemID) bool {
		it := m.Items[id]
		if it.Kind != ItemFunc && it.Kind != ItemMethod {
			return false
		}
		if it.IsInterfaceImpl {
			return false
		}
		if _, isWrap := m.Wrappers[id]; isWrap {
			return false
		}
		return true
	}

	totalByPkg := make(map[string]int)
	for idx, it := range m.Items {
		if isWorking(ItemID(idx)) {
			totalByPkg[it.PkgPath]++
		}
	}

	shownByPkg := make(map[string]map[ItemID]bool)
	for _, u := range g.Uses {
		if !isWorking(u.Target) {
			continue
		}
		targetPkg := m.Items[u.Target].PkgPath
		ref := m.References[u.RefIndex]
		if ref.FromPkg == targetPkg {
			continue
		}
		if shownByPkg[targetPkg] == nil {
			shownByPkg[targetPkg] = make(map[ItemID]bool)
		}
		shownByPkg[targetPkg][u.Target] = true
	}

	// 计算自由函数关联的同包类型（与 deslop-please shallow.rs types_known 一致）
	typesKnown := make(map[ThingID]map[ThingID]bool)
	for _, u := range g.Uses {
		if u.User < 0 {
			continue
		}
		used := g.ThingOf[u.Target]
		if used < 0 {
			continue
		}
		if m.Items[g.Things[u.User].Item].Kind == ItemFunc && m.Items[g.Things[used].Item].Kind == ItemType {
			if typesKnown[u.User] == nil {
				typesKnown[u.User] = make(map[ThingID]bool)
			}
			typesKnown[u.User][used] = true
		}
	}

	var diags []Diagnostic
	for _, lp := range m.Packages {
		if lp.Name == "main" || cfg.isContractPackage(lp.RelDir) {
			continue
		}
		// 豁免纯契约/Schema/DTO 包：没有私有守卫字段且无实质状态方法时，跳过 shallow-package
		if !hasGuardingStruct[lp.ImportPath] && pkgMethodCount[lp.ImportPath] == 0 {
			continue
		}

		shownSet := shownByPkg[lp.ImportPath]
		shownCount := len(shownSet)
		if shownCount <= HeldInMind {
			continue
		}
		total := totalByPkg[lp.ImportPath]
		hidden := max(total-shownCount, 0)
		if hidden > shownCount*BreakEven {
			continue
		}

		// 按类型/自由函数分组，检查是否存在长度 > 7 的认知列表
		listsMap := make(map[ThingID][]string)
		for fnID := range shownSet {
			tid := g.ThingOf[fnID]
			if tid < 0 {
				continue
			}
			targets := []ThingID{tid}
			if g.Things[tid].Item == fnID {
				var samePkgTypes []ThingID
				for kt := range typesKnown[tid] {
					if g.Things[kt].PkgPath == lp.ImportPath {
						samePkgTypes = append(samePkgTypes, kt)
					}
				}
				if len(samePkgTypes) > 0 {
					targets = samePkgTypes
				}
			}
			for _, t := range targets {
				listsMap[t] = append(listsMap[t], m.Items[fnID].Name)
			}
		}

		type group struct {
			name  string
			funcs []string
		}
		groups := make([]group, 0, len(listsMap))
		for tid, fns := range listsMap {
			slices.Sort(fns)
			fns = slices.Compact(fns)
			groups = append(groups, group{name: m.Items[g.Things[tid].Item].Name, funcs: fns})
		}
		sort.Slice(groups, func(i, j int) bool {
			if len(groups[i].funcs) != len(groups[j].funcs) {
				return len(groups[i].funcs) > len(groups[j].funcs)
			}
			return groups[i].name < groups[j].name
		})

		var notes []string
		var longLists []ListEntry
		if len(groups) > HeldInMind {
			names := make([]string, len(groups))
			for i, gr := range groups {
				names[i] = gr.name
			}
			notes = append(notes, fmt.Sprintf("shows %s: %s", counted(len(groups), "thing"), listed(names)))
			longLists = append(longLists, ListEntry{Label: "things", Length: len(groups)})
		}
		for _, gr := range groups {
			if len(gr.funcs) > HeldInMind {
				notes = append(notes, fmt.Sprintf("`%s` shows %s: %s", gr.name, counted(len(gr.funcs), "function"), listed(gr.funcs)))
				longLists = append(longLists, ListEntry{Label: gr.name, Length: len(gr.funcs)})
			}
		}
		if len(longLists) == 0 {
			continue
		}

		diags = append(diags, Diagnostic{
			Rule:     RuleShallowPackage,
			Key:      lp.RelDir,
			Message:  fmt.Sprintf("`%s` is shallow: external packages call %d of its %s (hides %d)", lp.RelDir, shownCount, counted(total, "working function"), hidden),
			Location: firstProdLocation(lp),
			Notes:    notes,
			Picture: Picture{
				Kind:   PictureLists,
				Shown:  shownCount,
				Hidden: hidden,
				Lists:  longLists,
			},
		})
	}
	return diags
}

// checkOverExported 检查 internal/ 路径下从未被其他生产包调用的非接口导出函数/方法。
// 仅在加载了足够上下文（例如该 internal 的父子树存在 cmd/runtime 或同服务包）时报告，减少局部扫描误报。
func checkOverExported(m *Model, g *Graph) []Diagnostic {
	extUsed := make(map[ItemID]bool)
	for _, ref := range m.References {
		target := m.Items[ref.Target]
		if ref.FromPkg != target.PkgPath {
			extUsed[ref.Target] = true
		}
	}
	// 同时把穿透后的目标标记为外部已用
	for _, u := range g.Uses {
		target := m.Items[u.Target]
		ref := m.References[u.RefIndex]
		if ref.FromPkg != target.PkgPath {
			extUsed[u.Target] = true
			if u.Through >= 0 {
				extUsed[u.Through] = true
			}
		}
	}

	// 统计每个 internal 根前缀下已加载的包数量，至少加载了 2 个包才进行跨包未用判定
	internalRootCount := make(map[string]int)
	for _, lp := range m.Packages {
		if root, ok := internalOwnerRoot(lp.RelDir); ok {
			internalRootCount[root]++
		}
	}

	unusedByPkg := make(map[string][]*Item)
	for _, item := range m.Items {
		if (item.Kind != ItemFunc && item.Kind != ItemMethod) || !item.Exported || item.IsInterfaceImpl {
			continue
		}
		root, ok := internalOwnerRoot(item.PkgRel)
		if !ok || internalRootCount[root] < 2 {
			continue
		}
		if item.Kind == ItemMethod && item.Parent >= 0 && !m.Items[item.Parent].Exported {
			// 未导出类型上的导出方法多用于反射/RPC/接口回调，跳过噪音
			continue
		}
		if extUsed[item.ID] {
			continue
		}
		unusedByPkg[item.PkgRel] = append(unusedByPkg[item.PkgRel], item)
	}

	var diags []Diagnostic
	for pkgRel, items := range unusedByPkg {
		if len(items) <= HeldInMind {
			// 少量可容忍（如仅供跨包白盒测试调用的辅助方法）；超过 7 个即构成显著的导出面膨胀信号
			continue
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		names := make([]string, len(items))
		for i, it := range items {
			names[i] = it.Name
		}
		loc := &Location{File: items[0].File, Line: items[0].Line}
		diags = append(diags, Diagnostic{
			Rule:     RuleOverExported,
			Key:      pkgRel,
			Message:  fmt.Sprintf("`%s` has %s with no external non-test callers", pkgRel, counted(len(items), "exported function")),
			Location: loc,
			Notes: []string{
				"unused outside package: " + listed(names),
				"keep symbols unexported inside internal/ unless another package actually calls them",
			},
			Picture: Picture{
				Kind:   PictureBar,
				Label:  "over-exp",
				Length: len(items),
				Most:   HeldInMind,
			},
		})
	}
	return diags
}

func internalOwnerRoot(rel string) (string, bool) {
	rel = filepath.ToSlash(rel)
	if idx := strings.Index(rel, "/internal/"); idx >= 0 {
		return rel[:idx], true
	}
	if root, ok := strings.CutSuffix(rel, "/internal"); ok {
		return root, true
	}
	if strings.HasPrefix(rel, "internal/") || rel == "internal" {
		return "", true
	}
	return "", false
}

// checkLayout 检查 wide-directory 与 long-file。
func checkLayout(m *Model, cfg Config) []Diagnostic {
	var diags []Diagnostic
	dirMembers := make(map[string]map[string]bool)

	recordFile := func(relPath string) {
		relPath = filepath.ToSlash(relPath)
		parts := strings.Split(relPath, "/")
		for i := range parts {
			dir := strings.Join(parts[:i], "/")
			member := parts[i]
			if i < len(parts)-1 {
				member += "/"
			}
			if dirMembers[dir] == nil {
				dirMembers[dir] = make(map[string]bool)
			}
			dirMembers[dir][member] = true
		}
	}

	for _, lp := range m.Packages {
		for _, lf := range lp.Files {
			if lf.IsGenerated {
				continue
			}
			recordFile(lf.RelPath)
			if cfg.ruleEnabled(RuleLongFile) && lf.Lines > cfg.MaxFileLines {
				diags = append(diags, Diagnostic{
					Rule:     RuleLongFile,
					Key:      lf.RelPath,
					Message:  fmt.Sprintf("`%s` is long: %d lines, more than %d", lf.RelPath, lf.Lines, cfg.MaxFileLines),
					Location: &Location{File: lf.RelPath, Line: 1},
					Picture: Picture{
						Kind:   PictureBar,
						Label:  "lines",
						Length: lf.Lines,
						Most:   cfg.MaxFileLines,
					},
				})
			}
		}
		if cfg.IncludeTestsLayout {
			for _, lf := range lp.TestFiles {
				recordFile(lf.RelPath)
				if cfg.ruleEnabled(RuleLongFile) && lf.Lines > cfg.MaxFileLines {
					diags = append(diags, Diagnostic{
						Rule:     RuleLongFile,
						Key:      lf.RelPath,
						Message:  fmt.Sprintf("`%s` is long: %d lines, more than %d", lf.RelPath, lf.Lines, cfg.MaxFileLines),
						Location: &Location{File: lf.RelPath, Line: 1},
						Picture: Picture{
							Kind:   PictureBar,
							Label:  "lines",
							Length: lf.Lines,
							Most:   cfg.MaxFileLines,
						},
					})
				}
			}
		}
	}

	if cfg.ruleEnabled(RuleWideDirectory) {
		for dir, members := range dirMembers {
			if len(members) <= cfg.MaxDirMembers {
				continue
			}
			shown := "./"
			if dir != "" {
				shown = dir + "/"
			}
			var files, subdirs []string
			for mem := range members {
				if strings.HasSuffix(mem, "/") {
					subdirs = append(subdirs, mem)
				} else {
					files = append(files, mem)
				}
			}
			slices.Sort(files)
			slices.Sort(subdirs)
			var notes []string
			if len(files) > 0 {
				notes = append(notes, fmt.Sprintf("%s: %s", counted(len(files), "file"), listed(files)))
			}
			if len(subdirs) > 0 {
				noun := "directories"
				if len(subdirs) == 1 {
					noun = "directory"
				}
				notes = append(notes, fmt.Sprintf("%d %s: %s", len(subdirs), noun, listed(subdirs)))
			}
			var loc *Location
			if len(files) > 0 {
				prefix := ""
				if dir != "" {
					prefix = dir + "/"
				}
				loc = &Location{File: prefix + files[0], Line: 1}
			}
			diags = append(diags, Diagnostic{
				Rule:     RuleWideDirectory,
				Key:      shown,
				Message:  fmt.Sprintf("`%s` is wide: holds %d production Go files/directories, more than %d", shown, len(members), cfg.MaxDirMembers),
				Location: loc,
				Notes:    notes,
				Picture: Picture{
					Kind:   PictureBar,
					Label:  "holds",
					Length: len(members),
					Most:   cfg.MaxDirMembers,
				},
			})
		}
	}

	return diags
}

// shortestCircle 用 BFS 查找经过第 0 条（最便宜切断）边的最短环。
func shortestCircle(n int, edge func(int) (string, string)) []int {
	if n == 0 {
		return nil
	}
	start, end := edge(0)
	reached := map[string]int{end: -1}
	queue := []string{end}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		if at == start {
			break
		}
		for i := range n {
			u, v := edge(i)
			if u == at {
				if _, ok := reached[v]; !ok {
					reached[v] = i
					queue = append(queue, v)
				}
			}
		}
	}
	if _, ok := reached[start]; !ok {
		return []int{0}
	}
	var circle []int
	at := start
	for {
		idx := reached[at]
		if idx < 0 {
			break
		}
		circle = append(circle, idx)
		u, _ := edge(idx)
		at = u
	}
	circle = append(circle, 0)
	slices.Reverse(circle)
	return circle
}

func firstProdLocation(lp *LoadedPackage) *Location {
	var best string
	for _, lf := range lp.Files {
		if lf.IsGenerated {
			continue
		}
		if best == "" || lf.RelPath < best {
			best = lf.RelPath
		}
	}
	if best == "" {
		return nil
	}
	return &Location{File: best, Line: 1}
}

func fullThingName(m *Model, g *Graph, tid ThingID) string {
	t := g.Things[tid]
	it := m.Items[t.Item]
	if t.PkgRel == "" {
		return it.Name
	}
	return t.PkgRel + "." + it.Name
}

func shortenImport(imp, modulePath string) string {
	if modulePath != "" && strings.HasPrefix(imp, modulePath+"/") {
		return strings.TrimPrefix(imp, modulePath+"/")
	}
	return imp
}

func listed(names []string) string {
	if len(names) <= HeldInMind {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s, +%d more", strings.Join(names[:HeldInMind], ", "), len(names)-HeldInMind)
}

func counted(n int, singular string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %ss", n, singular)
}
