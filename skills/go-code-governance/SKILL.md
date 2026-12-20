---
name: go-code-governance
description: 为 Go 实现、评审和重构选择已安装的 CC Go 规范，并按项目合同、目标 Go 版本和变更范围验证。无需全仓清理或固定加载整套规则。
---

# Go 代码规范入口

先遵循当前项目的 owner、用户指定的技能与已有授权。优先使用会话提供的实际技能路径；否则按 [catalog.json](catalog.json) 的候选路径查找，将 `~` 展开为当前用户主目录。只使用 catalog 中存在且可读的说明文件。优先读本入口 `.members/<子名>/INSTRUCTIONS.md`；旧安装可按 catalog 中的 `SKILL.md` 路径读取。同一真实路径不重复读取。若两个不同副本冲突，采用已有管理记录指定的来源，不擅自覆盖或合并。

只读取当前目标命中的子技能及其必要参考。目录登记不代表已经安装、已经启用或工具可执行；缺少所需技能、脚本或工具时说明具体缺口，不猜命令、不假装成功。此入口不会安装依赖、修改加载配置或复制供应商内容。

## 按变更选规则

| 变更主题 | 子技能 |
| --- | --- |
| 风格、命名、错误 | `golang-code-style`、`golang-naming`、`golang-error-handling`，按实际问题选 |
| 并发、取消、超时 | `golang-concurrency`、`golang-context` |
| 行为回归、性能测量 | `golang-testing`、`golang-benchmark` |
| 重构、现代标准库、lint | `golang-refactoring`、`golang-modernize`、`golang-lint` |
| 框架、库或专项技术 | 在catalog中选择对应子名，未涉及的库不加载 |
| 不确定规则入口 | `golang-how-to` |

CC 套件可作为 `cc-skills-golang:golang-*` 暴露，也可按独立子名安装。
优先查本入口的 `.members/<子名>/INSTRUCTIONS.md`；兼容旧安装的候选路径见 catalog。

## 个人 Go 编码规范与优先级

本仓库维护了一套跨项目可复用的个人 Go 编码规范，位于 [standards/go/README.md](../../standards/go/README.md)，按主题分为：

- [注释、文档与 ASCII 源码图](../../standards/go/comments-and-docs.md)（中文普通注释、Go doc 格式、`interface` 及每个显式声明方法强制紧邻注释、复杂关系 ASCII 图、工具语义注释保护）
- [命名、风格、错误与边界](../../standards/go/style-and-naming.md)
- [深模块、窄接口与反 Slop 架构](../../standards/go/architecture.md)
- [并发、Context 与生命周期](../../standards/go/concurrency-and-lifecycle.md)
- [测试、Lint 与增量验证](../../standards/go/testing-and-tooling.md)

发生规则重叠或冲突时，按以下顺序裁定：

1. **目标项目自有合同**（项目 `CODING_STANDARDS.md`、`AGENTS.md`、既有接口契约与测试）
2. **本仓库个人 Go 编码规范**（`standards/go/`）
3. **已安装的 CC Go 子技能**（`.members/golang-*` 作为具体主题和三方库的社区默认参考）

涉及包依赖方向、环、字段外泄、浅包、过度导出等结构审计，或设计新包/新服务时，配合仓库内的 [go-deslop](../go-deslop/SKILL.md) 执行。

## 应用规则

- 项目合同优先于通用风格。`nil`/empty、JSON、类型身份、错误匹配、取消和资源生命周期按可观察行为判断，不能为了统一写法改变语义。
- 语言/API可用性由目标模块 `go.mod`、构建约束和支持版本决定，不由本机最新工具链决定。
- 规则覆盖本次触达代码；生成内容从生成入口修改，不自动启动依赖升级、架构迁移或配置向导。评审任务不自动转成修改。
- 使用项目已有的局部格式与检查入口，Go代码满足gofmt；先确认入口是否暗含全仓改写或依赖整理，不编造项目target。
- 对行为变化做有辨识力的回归检查，按受影响边界及项目要求扩展验证。已通过且仍适用的证据无需反复重跑；说明实际版本、检查范围和未验证部分。
