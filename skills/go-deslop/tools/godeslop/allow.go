package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// AllowEntry 表示棘轮白名单中的一条历史债务记录。
type AllowEntry struct {
	Rule Rule
	Key  string
}

// AllowList 实现单调棘轮机制：消除条目不报错、缩小 tangle 环不报错，但新增或扩大环立即失败。
type AllowList struct {
	entries []AllowEntry
}

func newAllowListFromDiagnostics(diags []Diagnostic) *AllowList {
	seen := make(map[AllowEntry]bool, len(diags))
	entries := make([]AllowEntry, 0, len(diags))
	for _, d := range diags {
		e := AllowEntry{Rule: d.Rule, Key: d.Key}
		if !seen[e] {
			seen[e] = true
			entries = append(entries, e)
		}
	}
	sortAllowEntries(entries)
	return &AllowList{entries: entries}
}

func readAllowList(path string) (*AllowList, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseAllowList(string(raw))
}

func parseAllowList(text string) (*AllowList, error) {
	seen := make(map[AllowEntry]bool)
	var entries []AllowEntry
	lines := strings.Split(text, "\n")
	for idx, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		ruleStr, key, ok := strings.Cut(trimmed, " ")
		if !ok {
			return nil, fmt.Errorf("line %d: invalid allowlist entry %q", idx+1, trimmed)
		}
		r := Rule(strings.TrimSpace(ruleStr))
		if !allRules[r] {
			return nil, fmt.Errorf("line %d: unknown rule %q", idx+1, ruleStr)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("line %d: empty key", idx+1)
		}
		e := AllowEntry{Rule: r, Key: key}
		if !seen[e] {
			seen[e] = true
			entries = append(entries, e)
		}
	}
	sortAllowEntries(entries)
	return &AllowList{entries: entries}, nil
}

func (a *AllowList) toText() string {
	var b strings.Builder
	b.WriteString("# Existing Go architectural debt suppressed by `godeslop -allow`.\n")
	b.WriteString("# Fixing an entry never fails CI; shrinking a tangle stays allowed; new or expanded issues fail.\n")
	for _, e := range a.entries {
		fmt.Fprintf(&b, "%s %s\n", e.Rule, e.Key)
	}
	return b.String()
}

func (a *AllowList) write(path string) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(a.toText()), 0o644)
}

func (a *AllowList) isAllowed(d Diagnostic) bool {
	for _, e := range a.entries {
		if entryCovers(e, d) {
			return true
		}
	}
	return false
}

func (a *AllowList) fixedCount(diags []Diagnostic) int {
	fixed := 0
	for _, e := range a.entries {
		matched := false
		for _, d := range diags {
			if entryCovers(e, d) {
				matched = true
				break
			}
		}
		if !matched {
			fixed++
		}
	}
	return fixed
}

func entryCovers(e AllowEntry, d Diagnostic) bool {
	if e.Rule != d.Rule {
		return false
	}
	if e.Key == d.Key {
		return true
	}
	// 缩小一个已豁免的 tangle 环属于正向改进，继续豁免；扩大则阻断。
	if e.Rule == RuleTangle {
		allowedMembers := splitMembers(e.Key)
		diagMembers := splitMembers(d.Key)
		if len(diagMembers) == 0 {
			return false
		}
		for _, m := range diagMembers {
			if !slices.Contains(allowedMembers, m) {
				return false
			}
		}
		return true
	}
	return false
}

func splitMembers(key string) []string {
	var out []string
	depth := 0
	start := 0
	for i, r := range key {
		switch r {
		case '[', '(', '<':
			depth++
		case ']', ')', '>':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				out = append(out, key[start:i])
				start = i + 1
			}
		}
	}
	if start <= len(key) {
		out = append(out, key[start:])
	}
	return out
}

func sortAllowEntries(entries []AllowEntry) {
	slices.SortFunc(entries, func(a, b AllowEntry) int {
		if a.Rule != b.Rule {
			return strings.Compare(string(a.Rule), string(b.Rule))
		}
		return strings.Compare(a.Key, b.Key)
	})
}
