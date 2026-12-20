# 个人 Go 编码规范总纲

这套规范沉淀自日常 Go 服务开发、代码评审与结构治理实践，面向人类阅读与 Agent 协作共同使用。它规定了跨项目可复用的默认标准，不绑定具体框架或私有基础设施。

## 适用范围与优先级

- **适用范围**：手写 Go 生产源码与对应测试代码。自动生成文件、`vendor/`、`third_party/` 以及独立嵌套仓库按各自来源规则管理，不纳入本规范改造。
- **规则优先级**：**目标项目自有合同（项目 `CODING_STANDARDS.md`、`AGENTS.md`、既有测试与接口契约） > 本个人规范 > 社区通用默认（如 `go-code-governance` 引用的 CC Go 子技能）**。进入已有仓库时先服从项目约定，本规范填补项目未明确规定的空白。
- **取舍顺序**：正确性与已确认的行为合同 > 并发与生命周期安全 > 有证据支撑的性能要求 > 局部风格偏好。冲突时说明具体取舍，不用假设性的性能担忧拒绝整理，也不为风格统一改变可观察语义。

## 十条核心红线

| 编号 | 规则 | 详述 |
| --- | --- | --- |
| 1 | 普通说明注释统一写中文；保留 Go doc 格式与工具语义指令 | [注释、文档与 ASCII 源码图](comments-and-docs.md) |
| 2 | 每个手写 `interface` 定义及其显式声明的每个方法都必须有紧邻注释 | [注释、文档与 ASCII 源码图](comments-and-docs.md) |
| 3 | 复杂对象关系、状态迁移、异步交接与布局变换配合简短 ASCII 图说明 | [注释、文档与 ASCII 源码图](comments-and-docs.md) |
| 4 | 错误永不静默丢弃；单次处理（记日志或返回）；重构不擅自改变 `%w`/`%v` 匹配合同 | [命名、风格、错误与边界](style-and-naming.md) |
| 5 | 区分受理、持久化、发送与业务完成；不得由 `err != nil` 推导“未执行，可重试” | [命名、风格、错误与边界](style-and-naming.md) |
| 6 | 严格分离纯 DTO 与守卫型 struct；不通过 getter 或导出字段外泄可变引用句柄 | [深模块、窄接口与反 Slop 架构](architecture.md) |
| 7 | 保持单向依赖 DAG；消费方定义 1–3 方法窄接口，接受接口、返回具体结构体 | [深模块、窄接口与反 Slop 架构](architecture.md) |
| 8 | 每个 goroutine 明确启动者、取消信号、等待退出点与队列背压策略；`ctx` 不存 struct | [并发、Context 与生命周期](concurrency-and-lifecycle.md) |
| 9 | 在导出边界测试可观察行为；禁止将父测试的 `assert.New(t)` 泄漏到 `t.Run` 闭包 | [测试、Lint 与增量验证](testing-and-tooling.md) |
| 10 | 禁止手改生成代码；结构整理与行为修复分开提交或分开评审 | [测试、Lint 与增量验证](testing-and-tooling.md) |

## 分册导航

| 文档 | 覆盖内容 |
| --- | --- |
| [注释、文档与 ASCII 源码图](comments-and-docs.md) | 中文注释约定、分级位置要求（`interface` 强制）、反模式清除、5 类 ASCII 源码图、工具语义注释保护 |
| [命名、风格、错误与边界](style-and-naming.md) | 可追踪流程、命名规则、控制流与变量声明、错误处理与成功语义、日志/配置/序列化/生成代码边界 |
| [深模块、窄接口与反 Slop 架构](architecture.md) | 设计准则 G1–G9、分层 DAG、接口与封装纪律、Miller 定律（`<= 7`）与 `godeslop` 七条规则 |
| [并发、Context 与生命周期](concurrency-and-lifecycle.md) | 结构化并发、同步原语选型、`context.Context` 传播、零可变全局状态、原子构造回滚与优雅关闭 |
| [测试、Lint 与增量验证](testing-and-tooling.md) | 边界行为测试、表驱动与 `synctest`/`goleak`、重构与修复分离、`.golangci.yml` v2 参考基线与验证范围 |

## 配套 Skill

- [go-code-governance](../../skills/go-code-governance/SKILL.md)：按变更主题按需加载 CC Go 规则，并与本规范和目标项目合同对齐。
- [go-deslop](../../skills/go-deslop/SKILL.md)：使用零依赖 `go/types` 静态分析器（`godeslop`）审计包依赖、环、字段外泄、浅包与过度导出，配合单调棘轮白名单渐进治理。

## 权威参考

- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)：命名、控制流、错误与 goroutine 生命周期。
- [Effective Go](https://go.dev/doc/effective_go)：Go 惯用表达与并发模型。
- [Google Go Style Guide](https://google.github.io/styleguide/go/guide) 及 [Best Practices](https://google.github.io/styleguide/go/best-practices)：阅读成本与接口/参数权衡。
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)：职责顺序、参数歧义与生命周期约束。
- [Go Doc Comments](https://go.dev/doc/comment)、[Compiler Directives](https://pkg.go.dev/cmd/compile#hdr-Compiler_Directives) 与 [cgo Directives](https://pkg.go.dev/cmd/cgo#hdr-Using_cgo_with_the_go_command)：文档注释渲染规则与工具语义注释边界。
- [Taking ASCII Drawings Seriously (CHI 2024)](https://hayatpur.dev/papers/ascii.pdf)：源码文本图的适用场景与维护问题。
- John Ousterhout, *A Philosophy of Software Design*：深模块与窄接口思想。
- [samber/cc-skills-golang](https://github.com/samber/cc-skills-golang)：社区 Go 主题规则参考。
