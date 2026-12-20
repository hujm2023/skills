# 测试、Lint 与增量验证规范

测试是可执行的契约，目标是用清晰的失败信号锁住可观察行为，而不是追求覆盖率数字或把测试绑定到私有实现细节。

## 在导出边界测试可观察行为

- 优先断言返回值、持久化事实、外部副作用和可判断的错误分类。
- **禁止为测试开后门**：不要为了单测访问私有状态而新增 `ForTest` 导出方法，也不要靠反射窥探内部字段布局（极少数装配约束检查除外）。
- **重构不能被脆弱测试阻断**：如果修改内部辅助函数导致大批无关业务测试跟着重写，说明测试耦合了实现细节而非外部契约。

### 按依赖类型选择替身与证据边界

| 依赖类型 | 推荐验证方式 | 证据边界（不可外推） |
| --- | --- | --- |
| 进程内纯计算与状态机 | 直接调导出函数/方法测输入、边界与不变量 | 无需人为抽接口加 mock |
| 本地可替代的存储 | 共享合同测试用例 + 真实后端的原子性与竞争测试 | 内存 fake 不证明数据库行锁、事务隔离或分布式集群行为 |
| 仓内其他网络模块 | 消费方窄接口 + fake，并核对双方 wire/IDL 合同 | fake 不证明真实网络、超时与跨进程序列化已兼容 |
| 外部不可控依赖 | mock 验证请求构造与错误解释 + 协议适配器测试 | mock 不证明真实第三方服务可用 |

## Go 测试写法规范

- **文件与排序**：一源文件对应一测试文件（`foo.go` → `foo_test.go`），测试函数按被测符号在源码中的顺序排列，方便对照阅读。确实过大时按关注点拆为 `foo_edgecases_test.go` 等，仍以源文件名打头，不按单个函数名拆零碎文件。
- **命名约定**：`TestFunc`、`TestType_Method`、`BenchmarkFunc`、`ExampleFunc`、`FuzzFunc`；黑盒测试放 `package foo_test`，白盒内部测试放 `package foo`。
- **表驱动与具名小写子测试**：多场景统一用表驱动，每个用例带 `name` 字段传入 `t.Run`，子测试名使用全小写短语（如 `"empty input"`、`"valid id"`）；表格字段常用 `input` / `got` / `expected`。
- **避免 `assert.New(t)` 作用域泄漏**：**禁止在父测试函数创建 `is := assert.New(t)` 后放进 `t.Run` 闭包复用**。它绑定的是父测试的 `*testing.T`，失败时子测试仍可能显示 `PASS`，掩盖真正挂掉的用例。每个 `t.Run` 内必须用自己的 `t` 创建。

```go
func TestCalculatePrice(t *testing.T) {
	tests := []struct {
		name     string
		qty      int
		unit     int
		expected int
	}{
		{name: "single item", qty: 1, unit: 10, expected: 10},
		{name: "zero quantity", qty: 0, unit: 10, expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// 若使用 testify，必须在子测试闭包内传子测试的 t：assert.New(t)
			if got := CalculatePrice(tt.qty, tt.unit); got != tt.expected {
				t.Errorf("CalculatePrice(%d, %d) = %d, want %d", tt.qty, tt.unit, got, tt.expected)
			}
		})
	}
}
```

- **并发、泄漏与确定性时间**：
  - 独立测试加 `t.Parallel()`，禁止依赖执行顺序。
  - 涉及 goroutine 的包使用 `go test -race`，并推荐在 `TestMain` 或用例末尾接入 `go.uber.org/goleak`。
  - Go 1.25+ 测试 timer、deadline、`context` 取消与竞态时，优先使用 `testing/synctest`（`synctest.Test`），告别脆弱的真实 `time.Sleep`。
- **隔离集成测试**：单元测试保持毫秒级、无外部依赖；集成测试加 `//go:build integration`，通过 `go test -tags=integration` 显式执行。
- **基准测试与模糊测试**：benchmark 用 `b.Run` 分子项便于 `benchstat` 对比，Go 1.24+ 优先使用 `b.Loop()` 替代手写 `b.N` 循环。解析器与编解码边界鼓励补 `FuzzXxx`。
- **可执行文档**：库包用 `ExampleXxx` + `// Output:` 让 `go test` 自动验证文档示例。

## 重构与行为修复分离

- **分开评审与提交**：保持行为的结构整理与改变行为的缺陷修复使用独立提交或清晰可分的评审单元。
- **整理前先核对隐式语义**：抽函数或改控制流时逐项核对副作用顺序、`defer` 执行时机（函数返回而非块结束）、锁保护范围、取消/等待/释放顺序及错误包装（`%w` vs `%v`）。
- **先补网再调整**：触达尚未被测试覆盖的关键时序、失败后果或生命周期边界时，先明确预期并补充聚焦测试，再做整理。
- **按证据决定性能验证**：只有触达已证实敏感的分配、复制或锁竞争路径时才补 benchmark；普通命名与布局整理不统一要求压测。

## Go 版本、格式化与 Lint 基线

- **尊重目标模块 `go.mod` 版本**：语言特性与标准库 API 可用性由目标模块的 `go` 指令与构建约束决定，不因本机安装了更新的 Go 工具链就误用高版本语法。启用 `govet` 的 `stdversion` 检查。
- **受影响范围格式化**：所有 Go 代码满足 `gofmt`。优先使用项目提供的局部格式化/import 整理命令；不为了一个小改动顺手跑会改写全仓或触发 `go mod tidy` 的维护脚本。
- **`//nolint` 约束**：优先修根因。确需抑制时必须**指定具体 linter 名称 + 中文理由**，如 `//nolint:errcheck // 仅刷盘诊断日志，失败无需中断退出`；禁止裸 `//nolint`，不轻易抑制安全类检查。

### `.golangci.yml`（v2）参考基线

新项目可直接以以下配置为起点，按项目实际分层与依赖裁剪：

```yaml
version: "2"

run:
  timeout: 5m

linters:
  default: none
  enable:
    - errcheck
    - govet
    - ineffassign
    - modernize
    - nolintlint
    - staticcheck
    - unused
    - whitespace
    # 按需开启 depguard 守卫分层依赖（参考 architecture.md）
  settings:
    govet:
      enable:
        - stdversion
    nolintlint:
      require-explanation: true
      require-specific: true
  exclusions:
    generated: strict
    presets:
      - common-false-positives
      - legacy
      - std-error-handling
    paths:
      - ^gen/

issues:
  max-issues-per-linter: 0
  max-same-issues: 0
```

存量老仓库渐进接入时，可使用 `issues.new-from-rev` 仅门禁增量代码，随后分批偿还存量告警。结构健康检查（环、字段外泄、浅包、过度导出）配合 [go-deslop](../../skills/go-deslop/SKILL.md) 执行。

## 增量验证尺度

- **仅普通说明注释或 ASCII 图变更**：核对事实一致性、检查 diff，必要时跑 `gofmt` 与 `go doc <pkg> <symbol>`；不为纯注释新增镜像测试或扩大行为回归。
- **工具语义注释变更**（`//go:build`、`//go:embed`、cgo、生成器注解）：按实际影响的构建、生成或检查入口验证。
- **行为或并发变更**：对受影响包运行聚焦 `go test -race` 及项目要求的检查；已有针对未变动输入的有效证据无需机械重跑，汇报时明确已运行范围与未验证项。
