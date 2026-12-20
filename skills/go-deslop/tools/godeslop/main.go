// Command godeslop 是面向 Go 项目的结构与架构静态分析器。
//
// 它借鉴 deslop-please 与《A Philosophy of Software Design》（深模块、窄接口）以及
// Miller 定律（HELD_IN_MIND=7），基于 Go 标准库 go/ast 与 go/types 构建真实类型与引用图，
// 检查层级越界、类型缠结、状态字段泄漏、浅包、internal 过度导出、宽目录与超长文件，
// 并支持棘轮式 allowlist（冻结历史债、拦截新增与恶化）。
//
// 退出码：
//
//	0  无未豁免的结构违规
//	1  发现新的或扩大的结构违规
//	2  CLI 参数错误或目标仓库无法加载
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const toolName = "godeslop"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(toolName, flag.ContinueOnError)
	flags.SetOutput(stderr)

	root := flags.String("root", ".", "Go 模块根目录")
	configPath := flags.String("config", "", "可选 JSON 配置文件路径（默认自动探测根目录 .godeslop.json）")
	packagesFlag := flags.String("packages", "", "逗号分隔的 Go package 模式（默认按配置或 ./...）")
	scopeFlag := flags.String("scope", "", "逗号分隔的相对目录前缀过滤（例如 pkg,services）")
	excludeFlag := flags.String("exclude", "", "逗号分隔的附加排除目录/路径模式")
	rulesFlag := flags.String("rules", "", "逗号分隔的启用规则列表（留空表示全部）")
	allowPath := flags.String("allow", "", "棘轮白名单文件路径（仅拦截新增或扩大的问题）")
	updateAllow := flags.String("update-allow", "", "将当前全部发现写入白名单文件并退出")
	formatFlag := flags.String("format", "text", "输出格式：text|json|sarif")
	maxFileLines := flags.Int("max-file-lines", 0, "覆盖 long-file 阈值（默认 2000）")
	maxDirMembers := flags.Int("max-dir-members", 0, "覆盖 wide-directory 阈值（默认 15）")
	includeTestsLayout := flags.Bool("include-tests-layout", false, "布局规则是否计入 *_test.go")
	noColor := flags.Bool("no-color", false, "禁用 ANSI 颜色（保留参数兼容）")
	_ = noColor

	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, toolName+": unexpected positional arguments")
		return 2
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintf(stderr, "%s: resolve -root: %v\n", toolName, err)
		return 2
	}
	physicalRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		fmt.Fprintf(stderr, "%s: resolve symlinks for -root: %v\n", toolName, err)
		return 2
	}

	cfg, err := loadConfig(physicalRoot, *configPath)
	if err != nil {
		fmt.Fprintf(stderr, "%s: load config: %v\n", toolName, err)
		return 2
	}
	if *packagesFlag != "" {
		cfg.Packages = splitCSV(*packagesFlag)
	}
	if *scopeFlag != "" {
		cfg.ScopePrefixes = splitCSV(*scopeFlag)
	}
	if *excludeFlag != "" {
		cfg.ExcludePatterns = append(cfg.ExcludePatterns, splitCSV(*excludeFlag)...)
	}
	if *rulesFlag != "" {
		cfg.EnabledRules = splitCSV(*rulesFlag)
	}
	if *maxFileLines > 0 {
		cfg.MaxFileLines = *maxFileLines
	}
	if *maxDirMembers > 0 {
		cfg.MaxDirMembers = *maxDirMembers
	}
	if *includeTestsLayout {
		cfg.IncludeTestsLayout = true
	}

	switch *formatFlag {
	case "text", "json", "sarif":
	default:
		fmt.Fprintf(stderr, "%s: unsupported -format %q (want text|json|sarif)\n", toolName, *formatFlag)
		return 2
	}

	loaded, err := loadWorkspace(physicalRoot, cfg)
	if err != nil {
		fmt.Fprintf(stderr, "%s: load workspace: %v\n", toolName, err)
		return 2
	}

	model := buildModel(loaded, cfg)
	graph := buildGraph(model)
	allDiags := runChecks(model, graph, cfg)

	if *updateAllow != "" {
		al := newAllowListFromDiagnostics(allDiags)
		outPath := resolveAgainstRoot(physicalRoot, *updateAllow)
		if err := al.write(outPath); err != nil {
			fmt.Fprintf(stderr, "%s: write allowlist: %v\n", toolName, err)
			return 2
		}
		fmt.Fprintf(stdout, "%s: wrote %d entries to %s\n", toolName, len(al.entries), *updateAllow)
		return 0
	}

	var allow *AllowList
	if *allowPath != "" {
		alPath := resolveAgainstRoot(physicalRoot, *allowPath)
		allow, err = readAllowList(alPath)
		if err != nil {
			fmt.Fprintf(stderr, "%s: read allowlist: %v\n", toolName, err)
			return 2
		}
	}

	active := make([]Diagnostic, 0, len(allDiags))
	suppressed := 0
	for _, d := range allDiags {
		if allow != nil && allow.isAllowed(d) {
			suppressed++
			continue
		}
		active = append(active, d)
	}
	fixed := 0
	if allow != nil {
		fixed = allow.fixedCount(allDiags)
	}

	report := Report{
		Root:         physicalRoot,
		ModulePath:   loaded.ModulePath,
		ScannedPkgs:  len(loaded.TargetPkgs),
		TotalFound:   len(allDiags),
		ActiveCount:  len(active),
		Suppressed:   suppressed,
		FixedAllowed: fixed,
		Diagnostics:  active,
	}

	switch *formatFlag {
	case "text":
		formatText(stdout, report)
	case "json":
		if err := formatJSON(stdout, report); err != nil {
			fmt.Fprintf(stderr, "%s: format json: %v\n", toolName, err)
			return 2
		}
	case "sarif":
		if err := formatSARIF(stdout, report); err != nil {
			fmt.Fprintf(stderr, "%s: format sarif: %v\n", toolName, err)
			return 2
		}
	}

	if len(active) > 0 {
		return 1
	}
	return 0
}

func resolveAgainstRoot(root, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, p)
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
