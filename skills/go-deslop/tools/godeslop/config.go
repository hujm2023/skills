package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// HeldInMind 是 Miller 定律（7±2）对应的人类单次心智容量上限，
// 与 deslop-please 的 HELD_IN_MIND=7 保持一致。
const HeldInMind = 7

// BreakEven 是浅模块判定的隐藏/暴露盈亏平衡比（hidden <= shown * BreakEven）。
const BreakEven = 1

// Config 控制 godeslop 的扫描范围、阈值、分层规则与排除项。
type Config struct {
	Packages           []string    `json:"packages,omitempty"`
	ScopePrefixes      []string    `json:"scope_prefixes,omitempty"`
	ExcludePatterns    []string    `json:"exclude_patterns,omitempty"`
	EnabledRules       []string    `json:"enabled_rules,omitempty"`
	MaxFileLines       int         `json:"max_file_lines,omitempty"`
	MaxDirMembers      int         `json:"max_dir_members,omitempty"`
	IncludeTestsLayout bool        `json:"include_tests_layout,omitempty"`
	LayerRules         []LayerRule `json:"layer_rules,omitempty"`
	BannedPkgNames     []string    `json:"banned_pkg_names,omitempty"`
	ContractPackages   []string    `json:"contract_packages,omitempty"`
	CheckOverExported  bool        `json:"check_over_exported,omitempty"`
}

// LayerRule 描述一条基于包路径前缀/片段的单向依赖禁止规则。
type LayerRule struct {
	Name        string   `json:"name"`
	FromMatch   []string `json:"from_match"`
	DenyImports []string `json:"deny_imports"`
	Description string   `json:"description"`
}

// defaultConfig 返回通用 Go 项目的默认配置；若检测到 pkg/ + services/ 布局则默认聚焦这两个核心业务目录。
func defaultConfig(root string) Config {
	cfg := Config{
		Packages: []string{"./..."},
		ExcludePatterns: []string{
			"gen/",
			"third_party/",
			"vendor/",
			".worktrees/",
			".artifacts/",
			"node_modules/",
		},
		MaxFileLines:   2000,
		MaxDirMembers:  15,
		BannedPkgNames: []string{"util", "utils", "common", "helpers", "helper", "shared", "misc"},
		LayerRules: []LayerRule{
			{
				Name:      "domain-isolation",
				FromMatch: []string{"/internal/domain", "internal/domain"},
				DenyImports: []string{
					"/internal/app",
					"/internal/adapter",
					"/internal/runtime",
					"/cfg/",
					"/cfg",
					"database/sql",
					"gorm.io/",
					"github.com/cloudwego/hertz",
					"github.com/cloudwego/kitex",
					"github.com/gin-gonic/gin",
					"github.com/redis/go-redis",
					"github.com/apache/rocketmq-clients",
					"github.com/IBM/sarama",
					"github.com/segmentio/kafka-go",
				},
				Description: "domain 层只承载纯领域状态与不变量，不得反向依赖 app/adapter/runtime/cfg 或外部基础设施框架",
			},
			{
				Name:      "app-no-runtime-or-cfg",
				FromMatch: []string{"/internal/app", "internal/app"},
				DenyImports: []string{
					"/internal/runtime",
					"/cfg/",
					"/cfg",
				},
				Description: "app 层不得反向依赖 runtime 装配层或全局 cfg schema",
			},
			{
				Name:      "adapter-no-runtime-or-cfg",
				FromMatch: []string{"/internal/adapter", "internal/adapter"},
				DenyImports: []string{
					"/internal/runtime",
					"/cfg/",
					"/cfg",
				},
				Description: "adapter 层不得反向依赖 runtime 装配层或全局 cfg schema",
			},
			{
				Name:      "pkg-no-services-or-cfg",
				FromMatch: []string{"pkg/"},
				DenyImports: []string{
					"/services/",
					"/cfg/",
					"/cfg",
				},
				Description: "pkg 共享库不得反向依赖具体服务或进程级 cfg schema",
			},
		},
		CheckOverExported: true,
	}

	// 若目标仓库采用 pkg/ + services/ 布局，默认聚焦这两个核心业务目录；仓库特有的排除路径可通过 .godeslop.json 配置。
	if dirExists(filepath.Join(root, "pkg")) && dirExists(filepath.Join(root, "services")) {
		cfg.Packages = []string{"./pkg/...", "./services/..."}
		cfg.ScopePrefixes = []string{"pkg", "services"}
	}
	return cfg
}

func loadConfig(root, explicitPath string) (Config, error) {
	cfg := defaultConfig(root)
	path := explicitPath
	if path == "" {
		candidate := filepath.Join(root, ".godeslop.json")
		if _, err := os.Stat(candidate); err == nil {
			path = candidate
		}
	} else {
		path = resolveAgainstRoot(root, path)
	}
	if path == "" {
		return cfg, nil
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	var override Config
	if err := json.Unmarshal(raw, &override); err != nil {
		return cfg, err
	}
	if len(override.Packages) > 0 {
		cfg.Packages = override.Packages
	}
	if len(override.ScopePrefixes) > 0 {
		cfg.ScopePrefixes = override.ScopePrefixes
	}
	if len(override.ExcludePatterns) > 0 {
		cfg.ExcludePatterns = override.ExcludePatterns
	}
	if len(override.EnabledRules) > 0 {
		cfg.EnabledRules = override.EnabledRules
	}
	if override.MaxFileLines > 0 {
		cfg.MaxFileLines = override.MaxFileLines
	}
	if override.MaxDirMembers > 0 {
		cfg.MaxDirMembers = override.MaxDirMembers
	}
	if override.IncludeTestsLayout {
		cfg.IncludeTestsLayout = true
	}
	if len(override.LayerRules) > 0 {
		cfg.LayerRules = override.LayerRules
	}
	if len(override.BannedPkgNames) > 0 {
		cfg.BannedPkgNames = override.BannedPkgNames
	}
	if len(override.ContractPackages) > 0 {
		cfg.ContractPackages = override.ContractPackages
	}
	return cfg, nil
}

func (c Config) ruleEnabled(rule Rule) bool {
	if len(c.EnabledRules) == 0 {
		return true
	}
	name := string(rule)
	for _, r := range c.EnabledRules {
		if strings.EqualFold(strings.TrimSpace(r), name) {
			return true
		}
	}
	return false
}

func (c Config) isExcludedRel(rel string) bool {
	rel = filepath.ToSlash(strings.TrimPrefix(rel, "./"))
	for _, pattern := range c.ExcludePatterns {
		p := filepath.ToSlash(strings.TrimSpace(pattern))
		if p == "" {
			continue
		}
		if trimmed, ok := strings.CutSuffix(p, "/"); ok {
			if rel == trimmed || strings.HasPrefix(rel, p) || strings.Contains(rel, "/"+trimmed+"/") {
				return true
			}
			continue
		}
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
		if matched, err := filepath.Match(p, rel); err == nil && matched {
			return true
		}
	}
	return false
}

func (c Config) inScopeRel(rel string) bool {
	if len(c.ScopePrefixes) == 0 {
		return true
	}
	rel = filepath.ToSlash(strings.TrimPrefix(rel, "./"))
	for _, prefix := range c.ScopePrefixes {
		p := strings.Trim(filepath.ToSlash(prefix), "/")
		if p == "" {
			return true
		}
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}

func (c Config) isContractPackage(rel string) bool {
	rel = filepath.ToSlash(strings.TrimPrefix(rel, "./"))
	for _, p := range c.ContractPackages {
		p = strings.Trim(filepath.ToSlash(p), "/")
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return !errors.Is(err, os.ErrNotExist) && false
	}
	return info.IsDir()
}
