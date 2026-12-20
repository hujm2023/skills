package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixtureModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if _, ok := files["go.mod"]; !ok {
		files["go.mod"] = "module example.com/testmod\n\ngo 1.22\n"
	}
	for rel, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return dir
}

func runFixture(t *testing.T, root string, extraArgs ...string) (int, Report, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := append([]string{"-root", root, "-format", "json"}, extraArgs...)
	code := run(args, &stdout, &stderr)
	if stderr.Len() > 0 && code == 2 {
		t.Fatalf("godeslop error (code=2): %s", stderr.String())
	}
	var report Report
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("unmarshal json report: %v\nstdout=%s\nstderr=%s", err, stdout.String(), stderr.String())
	}
	return code, report, stderr.String()
}

func hasDiag(diags []Diagnostic, rule Rule, keySubstr string) bool {
	for _, d := range diags {
		if d.Rule == rule && strings.Contains(d.Key, keySubstr) {
			return true
		}
	}
	return false
}

func TestFieldLeakPiercesAccessorsAndExemptsDTO(t *testing.T) {
	root := writeFixtureModule(t, map[string]string{
		"queue/queue.go": `package queue

type DTO struct {
	Items     []int
	Limit     int
	UnusedTag string // 模拟仅由 json.Unmarshal 填充的导出字段
}

func (d *DTO) Validate() bool {
	return d.Limit >= 0 && len(d.Items) >= 0 && d.UnusedTag != "bad"
}

type RunQueue struct {
	Items []int
	head  int
	limit int
}

func NewRunQueue(limit int) *RunQueue {
	q := &RunQueue{}
	q.limit = limit
	q.Items = make([]int, 0, limit)
	return q
}

func (q *RunQueue) Full() bool {
	return len(q.Items) >= q.limit && q.head >= 0
}

// 泄漏可变切片句柄的 getter（反作弊应穿透）
func (q *RunQueue) RawItems() []int {
	return q.Items
}

// 纯值拷贝 getter（不是泄漏）
func (q *RunQueue) Limit() int {
	return q.limit
}

// 同包自由函数越权修改私有字段
func CorruptHead(q *RunQueue) {
	q.head++
}
`,
		"sched/sched.go": `package sched

import "example.com/testmod/queue"

func Admit(q *queue.RunQueue, d *queue.DTO) int {
	// 合法：修改纯 DTO
	d.Items = append(d.Items, 1)
	// 非法：直接修改守卫型 struct 的导出字段
	q.Items = append(q.Items, 1)
	// 非法：通过返回可变 slice 的 getter 拿到内部句柄
	raw := q.RawItems()
	// 合法：纯值读取 Limit()
	return len(raw) + q.Limit()
}
`,
	})

	code, report, _ := runFixture(t, root, "-rules", "field-leak")
	if code != 1 {
		t.Fatalf("expected exit 1, got %d; report=%+v", code, report)
	}
	if !hasDiag(report.Diagnostics, RuleFieldLeak, "queue.RunQueue.Items") {
		t.Fatalf("expected field-leak for queue.RunQueue.Items, got %+v", report.Diagnostics)
	}
	if !hasDiag(report.Diagnostics, RuleFieldLeak, "queue.RunQueue.head") {
		t.Fatalf("expected field-leak for same-package mutation on queue.RunQueue.head, got %+v", report.Diagnostics)
	}
	if hasDiag(report.Diagnostics, RuleFieldLeak, "DTO") {
		t.Fatalf("pure DTO must not trigger field-leak, got %+v", report.Diagnostics)
	}
	if hasDiag(report.Diagnostics, RuleFieldLeak, "RunQueue.limit") {
		t.Fatalf("scalar getter Limit() must not trigger field-leak, got %+v", report.Diagnostics)
	}
}

func TestShallowPackageExcludesInterfaceImplAndForwarders(t *testing.T) {
	root := writeFixtureModule(t, map[string]string{
		"ports/ports.go": `package ports

type BigPort interface {
	P0() int
	P1() int
	P2() int
	P3() int
	P4() int
	P5() int
	P6() int
	P7() int
}
`,
		// 1) 通过实现接口产生的 8 个导出方法不应被误判为 shallow-package
		"implpkg/impl.go": `package implpkg

import "example.com/testmod/ports"

var _ ports.BigPort = (*Bridge)(nil)

type Bridge struct {
	state int
}

func (b *Bridge) P0() int { return b.state }
func (b *Bridge) P1() int { return b.state + 1 }
func (b *Bridge) P2() int { return b.state + 2 }
func (b *Bridge) P3() int { return b.state + 3 }
func (b *Bridge) P4() int { return b.state + 4 }
func (b *Bridge) P5() int { return b.state + 5 }
func (b *Bridge) P6() int { return b.state + 6 }
func (b *Bridge) P7() int { return b.state + 7 }
`,
		// 2) 真正的浅包：Store 暴露 8 个工作方法给外部，且试图用 8 个无意义私有转发器凑 hidden 数量
		"store/store.go": `package store

type Store struct {
	data int
}

func (s *Store) M0() int { s.data += 1; return s.data }
func (s *Store) M1() int { s.data += 2; return s.data }
func (s *Store) M2() int { s.data += 3; return s.data }
func (s *Store) M3() int { s.data += 4; return s.data }
func (s *Store) M4() int { s.data += 5; return s.data }
func (s *Store) M5() int { s.data += 6; return s.data }
func (s *Store) M6() int { s.data += 7; return s.data }
func (s *Store) M7() int { s.data += 8; return s.data }

// 试图靠纯转发器垫高 hidden 计数：应被反作弊穿透忽略
func (s *Store) pad0() int { return s.M0() }
func (s *Store) pad1() int { return s.M1() }
func (s *Store) pad2() int { return s.M2() }
func (s *Store) pad3() int { return s.M3() }
func (s *Store) pad4() int { return s.M4() }
func (s *Store) pad5() int { return s.M5() }
func (s *Store) pad6() int { return s.M6() }
func (s *Store) pad7() int { return s.M7() }
`,
		"app/app.go": `package app

import (
	"example.com/testmod/implpkg"
	"example.com/testmod/store"
)

func Run(b *implpkg.Bridge, s *store.Store) int {
	return b.P0() + b.P1() + b.P2() + b.P3() + b.P4() + b.P5() + b.P6() + b.P7() +
		s.M0() + s.M1() + s.M2() + s.M3() + s.M4() + s.M5() + s.M6() + s.M7()
}
`,
	})

	code, report, _ := runFixture(t, root, "-rules", "shallow-package")
	if code != 1 {
		t.Fatalf("expected exit 1, got %d; report=%+v", code, report)
	}
	if !hasDiag(report.Diagnostics, RuleShallowPackage, "store") {
		t.Fatalf("expected shallow-package for store, got %+v", report.Diagnostics)
	}
	if hasDiag(report.Diagnostics, RuleShallowPackage, "implpkg") {
		t.Fatalf("interface-impl bridge implpkg must not be flagged as shallow-package, got %+v", report.Diagnostics)
	}
}

func TestTangleDetectsLargeIntraPackageRing(t *testing.T) {
	// 8 个类型在同一个包内首尾互引（> HELD_IN_MIND=7）
	var sb strings.Builder
	sb.WriteString("package ring\n\n")
	for i := range 8 {
		next := (i + 1) % 8
		fmt.Fprintf(&sb, "type T%d struct { next *T%d }\n", i, next)
		fmt.Fprintf(&sb, "func (t *T%d) Step() *T%d { return t.next }\n\n", i, next)
	}
	// 另一个只有 3 个类型的合法小环（<= 7），不应报错
	for i := range 3 {
		next := (i + 1) % 3
		fmt.Fprintf(&sb, "type S%d struct { next *S%d }\n", i, next)
	}

	root := writeFixtureModule(t, map[string]string{
		"ring/ring.go": sb.String(),
	})

	code, report, _ := runFixture(t, root, "-rules", "tangle")
	if code != 1 {
		t.Fatalf("expected exit 1, got %d; report=%+v", code, report)
	}
	if len(report.Diagnostics) != 1 {
		t.Fatalf("expected exactly 1 tangle diagnostic (8-member ring), got %d: %+v", len(report.Diagnostics), report.Diagnostics)
	}
	if !strings.Contains(report.Diagnostics[0].Key, "ring.T0") {
		t.Fatalf("unexpected tangle key: %s", report.Diagnostics[0].Key)
	}
}

func TestLayerViolationAndLayoutRules(t *testing.T) {
	files := map[string]string{
		"services/demo/internal/adapter/db.go": `package adapter
type Repo struct{}
`,
		"services/demo/internal/domain/entity.go": `package domain

import "example.com/testmod/services/demo/internal/adapter"

type Order struct {
	R *adapter.Repo
}
`,
		"pkg/util/u.go": `package util
func Help() int { return 1 }
`,
	}
	// 构造宽目录（16 个生产文件）与超长文件（> 20 行测试阈值）
	for i := range 16 {
		files[fmt.Sprintf("pkg/wide/f%02d.go", i)] = fmt.Sprintf("package wide\nfunc F%02d() int { return %d }\n", i, i)
	}
	files["pkg/longpkg/long.go"] = "package longpkg\n" + strings.Repeat("// line\n", 35) + "func X() {}\n"

	root := writeFixtureModule(t, files)
	code, report, _ := runFixture(t, root, "-max-file-lines", "25", "-max-dir-members", "15", "-rules", "layer-violation,wide-directory,long-file")
	if code != 1 {
		t.Fatalf("expected exit 1, got %d; report=%+v", code, report)
	}
	if !hasDiag(report.Diagnostics, RuleLayerViolation, "domain-isolation:services/demo/internal/domain->services/demo/internal/adapter") {
		t.Fatalf("expected domain-isolation layer violation, got %+v", report.Diagnostics)
	}
	if !hasDiag(report.Diagnostics, RuleLayerViolation, "grab-bag:pkg/util") {
		t.Fatalf("expected grab-bag layer violation for pkg/util, got %+v", report.Diagnostics)
	}
	if !hasDiag(report.Diagnostics, RuleWideDirectory, "pkg/wide/") {
		t.Fatalf("expected wide-directory for pkg/wide/, got %+v", report.Diagnostics)
	}
	if !hasDiag(report.Diagnostics, RuleLongFile, "pkg/longpkg/long.go") {
		t.Fatalf("expected long-file for pkg/longpkg/long.go, got %+v", report.Diagnostics)
	}
}

func TestAllowListMonotonicRatchet(t *testing.T) {
	al, err := parseAllowList(`
# comment
tangle a.X,a.Y,a.Z
field-leak pkg.Queue.items
`)
	if err != nil {
		t.Fatalf("parseAllowList: %v", err)
	}

	// 缩小环继续允许
	if !al.isAllowed(Diagnostic{Rule: RuleTangle, Key: "a.X,a.Z"}) {
		t.Fatalf("shrinking an allowed tangle must stay allowed")
	}
	// 扩大环立即阻断
	if al.isAllowed(Diagnostic{Rule: RuleTangle, Key: "a.W,a.X,a.Y,a.Z"}) {
		t.Fatalf("expanding an allowed tangle must NOT be allowed")
	}
	// 精准匹配允许
	if !al.isAllowed(Diagnostic{Rule: RuleFieldLeak, Key: "pkg.Queue.items"}) {
		t.Fatalf("exact match must be allowed")
	}
	// 消除一个条目计入 fixedCount
	if got := al.fixedCount([]Diagnostic{{Rule: RuleTangle, Key: "a.X,a.Z"}}); got != 1 {
		t.Fatalf("expected fixedCount=1, got %d", got)
	}
}

func TestSARIFAndUpdateAllowWorkflow(t *testing.T) {
	root := writeFixtureModule(t, map[string]string{
		"pkg/util/u.go": "package util\nfunc X() {}\n",
	})
	allowFile := filepath.Join(root, ".deslop-go.allow")

	// 1. 生成白名单
	var out, errOut bytes.Buffer
	if code := run([]string{"-root", root, "-rules", "layer-violation", "-update-allow", allowFile}, &out, &errOut); code != 0 {
		t.Fatalf("update-allow failed: code=%d stderr=%s", code, errOut.String())
	}

	// 2. 带白名单运行应退出 0（全部被豁免）
	out.Reset()
	errOut.Reset()
	if code := run([]string{"-root", root, "-rules", "layer-violation", "-allow", allowFile, "-format", "sarif"}, &out, &errOut); code != 0 {
		t.Fatalf("expected exit 0 with allowlist, got %d; out=%s err=%s", code, out.String(), errOut.String())
	}
	if !strings.Contains(out.String(), `"version": "2.1.0"`) {
		t.Fatalf("expected valid SARIF 2.1.0 output, got: %s", out.String())
	}
}
