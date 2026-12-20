package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// goListPackage 对应 `go list -json -export -deps` 输出的单条包元数据。
type goListPackage struct {
	Dir          string            `json:"Dir"`
	ImportPath   string            `json:"ImportPath"`
	Name         string            `json:"Name"`
	Export       string            `json:"Export"`
	Standard     bool              `json:"Standard"`
	Match        []string          `json:"Match"`
	GoFiles      []string          `json:"GoFiles"`
	CgoFiles     []string          `json:"CgoFiles"`
	TestGoFiles  []string          `json:"TestGoFiles"`
	XTestGoFiles []string          `json:"XTestGoFiles"`
	Imports      []string          `json:"Imports"`
	ImportMap    map[string]string `json:"ImportMap"`
	Module       *struct {
		Path string `json:"Path"`
		Main bool   `json:"Main"`
		Dir  string `json:"Dir"`
	} `json:"Module"`
}

// LoadedPackage 保存一个已解析并完成类型检查的目标 Go 包。
type LoadedPackage struct {
	ImportPath string
	RelDir     string
	Name       string
	Dir        string
	Imports    []string
	ImportMap  map[string]string
	Files      []*LoadedFile
	TestFiles  []*LoadedFile
	TypesPkg   *types.Package
	TypesInfo  *types.Info
	HasCgo     bool
}

// LoadedFile 记录单个源码文件的 AST 与基础行数统计。
type LoadedFile struct {
	RelPath     string
	AbsPath     string
	Lines       int
	IsTest      bool
	IsGenerated bool
	Syntax      *ast.File
}

// LoadedWorkspace 是完成 `go list` 与 `go/types` 类型检查后的工作区视图。
type LoadedWorkspace struct {
	Root        string
	ModulePath  string
	FileSet     *token.FileSet
	TargetPkgs  []*LoadedPackage
	PkgByImport map[string]*LoadedPackage
	ExportMap   map[string]string
	AllDeps     map[string]*types.Package
}

// loadWorkspace 调用标准 `go list -json -export -deps` 并按拓扑序对目标包执行 `go/types` 检查。
func loadWorkspace(root string, cfg Config) (*LoadedWorkspace, error) {
	patterns := cfg.Packages
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}

	args := append([]string{"list", "-json", "-export", "-deps"}, patterns...)
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("go list failed: %s", msg)
	}

	dec := json.NewDecoder(&stdout)
	var allPkgs []*goListPackage
	exportMap := make(map[string]string)
	modulePath := ""

	for {
		var pkg goListPackage
		if err := dec.Decode(&pkg); err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("decode go list output: %w", err)
		}
		allPkgs = append(allPkgs, &pkg)
		if pkg.Export != "" {
			exportMap[pkg.ImportPath] = pkg.Export
		}
		if modulePath == "" && pkg.Module != nil && pkg.Module.Main {
			modulePath = pkg.Module.Path
		}
	}

	if modulePath == "" {
		// 兜底查询主模块名
		modCmd := exec.Command("go", "list", "-m", "-f", "{{.Path}}")
		modCmd.Dir = root
		if out, err := modCmd.Output(); err == nil {
			modulePath = strings.TrimSpace(string(out))
		}
	}

	// 收集本模块内匹配目标模式的包（排除外部依赖与排除路径）
	rawTargets := make(map[string]*goListPackage)
	for _, pkg := range allPkgs {
		if pkg.Module == nil || !pkg.Module.Main {
			continue
		}
		if len(pkg.Match) == 0 {
			continue
		}
		rel, err := filepath.Rel(root, pkg.Dir)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			rel = ""
		}
		if cfg.isExcludedRel(rel) {
			continue
		}
		if !cfg.inScopeRel(rel) {
			continue
		}
		rawTargets[pkg.ImportPath] = pkg
	}

	// 拓扑排序目标包：被依赖的本模块包先完成 types.Check，以共享统一的 *types.Package 对象标识。
	orderedPaths := topoSortTargets(rawTargets)

	fset := token.NewFileSet()
	checkedPkgs := make(map[string]*types.Package)
	gcImp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		if exp, ok := exportMap[path]; ok && exp != "" {
			return os.Open(exp)
		}
		return nil, fmt.Errorf("no export data for %s", path)
	})
	defaultImp := importer.Default()

	ws := &LoadedWorkspace{
		Root:        root,
		ModulePath:  modulePath,
		FileSet:     fset,
		PkgByImport: make(map[string]*LoadedPackage, len(orderedPaths)),
		ExportMap:   exportMap,
		AllDeps:     make(map[string]*types.Package),
	}

	for _, impPath := range orderedPaths {
		raw := rawTargets[impPath]
		rel, _ := filepath.Rel(root, raw.Dir)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			rel = ""
		}

		lp := &LoadedPackage{
			ImportPath: raw.ImportPath,
			RelDir:     rel,
			Name:       raw.Name,
			Dir:        raw.Dir,
			Imports:    slices.Clone(raw.Imports),
			ImportMap:  raw.ImportMap,
			HasCgo:     len(raw.CgoFiles) > 0,
		}

		var syntaxFiles []*ast.File
		for _, fname := range raw.GoFiles {
			lf, err := parseLoadedFile(fset, root, raw.Dir, fname, false)
			if err != nil {
				return nil, err
			}
			lp.Files = append(lp.Files, lf)
			if lf.Syntax != nil {
				syntaxFiles = append(syntaxFiles, lf.Syntax)
			}
		}
		for _, fname := range raw.TestGoFiles {
			lf, err := parseLoadedFile(fset, root, raw.Dir, fname, true)
			if err != nil {
				continue
			}
			lp.TestFiles = append(lp.TestFiles, lf)
		}
		for _, fname := range raw.XTestGoFiles {
			lf, err := parseLoadedFile(fset, root, raw.Dir, fname, true)
			if err != nil {
				continue
			}
			lp.TestFiles = append(lp.TestFiles, lf)
		}

		info := &types.Info{
			Types:      make(map[ast.Expr]types.TypeAndValue),
			Defs:       make(map[*ast.Ident]types.Object),
			Uses:       make(map[*ast.Ident]types.Object),
			Selections: make(map[*ast.SelectorExpr]*types.Selection),
			Implicits:  make(map[ast.Node]types.Object),
			Scopes:     make(map[ast.Node]*types.Scope),
		}

		imp := &workspaceImporter{
			importMap: raw.ImportMap,
			checked:   checkedPkgs,
			deps:      ws.AllDeps,
			gc:        gcImp,
			fallback:  defaultImp,
		}

		tcfg := &types.Config{
			Importer:                 imp,
			DisableUnusedImportCheck: true,
			Error:                    func(error) {}, // 对含 cgo 或条件编译残留的包保持弹性
		}

		tpkg, _ := tcfg.Check(raw.ImportPath, fset, syntaxFiles, info)
		if tpkg != nil {
			checkedPkgs[raw.ImportPath] = tpkg
			ws.AllDeps[raw.ImportPath] = tpkg
		}
		lp.TypesPkg = tpkg
		lp.TypesInfo = info
		ws.TargetPkgs = append(ws.TargetPkgs, lp)
		ws.PkgByImport[lp.ImportPath] = lp
	}

	return ws, nil
}

type workspaceImporter struct {
	importMap map[string]string
	checked   map[string]*types.Package
	deps      map[string]*types.Package
	gc        types.Importer
	fallback  types.Importer
}

func (w *workspaceImporter) Import(path string) (*types.Package, error) {
	resolved := path
	if mapped, ok := w.importMap[path]; ok && mapped != "" {
		resolved = mapped
	}
	if pkg, ok := w.checked[resolved]; ok {
		return pkg, nil
	}
	if pkg, ok := w.deps[resolved]; ok {
		return pkg, nil
	}
	if pkg, err := w.gc.Import(resolved); err == nil {
		w.deps[resolved] = pkg
		return pkg, nil
	}
	if resolved != path {
		if pkg, err := w.gc.Import(path); err == nil {
			w.deps[resolved] = pkg
			return pkg, nil
		}
	}
	if pkg, err := w.fallback.Import(path); err == nil {
		w.deps[resolved] = pkg
		return pkg, nil
	}
	return nil, fmt.Errorf("cannot import %q", path)
}

func parseLoadedFile(fset *token.FileSet, root, dir, fname string, isTest bool) (*LoadedFile, error) {
	abs := filepath.Join(dir, fname)
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	lines := countLines(raw)
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		rel = abs
	}
	rel = filepath.ToSlash(rel)

	lf := &LoadedFile{
		RelPath: rel,
		AbsPath: abs,
		Lines:   lines,
		IsTest:  isTest,
	}
	if isTest {
		// 测试文件不进入语义引用图，仅用于可选布局统计，跳过 AST 解析提升速度。
		return lf, nil
	}
	parsed, err := parser.ParseFile(fset, abs, raw, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", rel, err)
	}
	lf.Syntax = parsed
	lf.IsGenerated = ast.IsGenerated(parsed)
	return lf, nil
}

func countLines(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	n := bytes.Count(b, []byte{'\n'})
	if b[len(b)-1] != '\n' {
		n++
	}
	return n
}

func topoSortTargets(targets map[string]*goListPackage) []string {
	inDegree := make(map[string]int, len(targets))
	dependents := make(map[string][]string, len(targets))
	for p := range targets {
		inDegree[p] = 0
	}
	for p, pkg := range targets {
		seen := make(map[string]bool)
		for _, imp := range pkg.Imports {
			resolved := imp
			if m, ok := pkg.ImportMap[imp]; ok && m != "" {
				resolved = m
			}
			if _, ok := targets[resolved]; ok && resolved != p && !seen[resolved] {
				seen[resolved] = true
				inDegree[p]++
				dependents[resolved] = append(dependents[resolved], p)
			}
		}
	}
	var ready []string
	for p, deg := range inDegree {
		if deg == 0 {
			ready = append(ready, p)
		}
	}
	slices.Sort(ready)
	result := make([]string, 0, len(targets))
	for len(ready) > 0 {
		curr := ready[0]
		ready = ready[1:]
		result = append(result, curr)
		for _, dep := range dependents[curr] {
			inDegree[dep]--
			if inDegree[dep] == 0 {
				ready = append(ready, dep)
			}
		}
		slices.Sort(ready)
	}
	// 若有残余（正常 Go 编译不会成环），按字典序追加。
	if len(result) < len(targets) {
		inRes := make(map[string]bool, len(result))
		for _, r := range result {
			inRes[r] = true
		}
		var rest []string
		for p := range targets {
			if !inRes[p] {
				rest = append(rest, p)
			}
		}
		slices.Sort(rest)
		result = append(result, rest...)
	}
	return result
}
