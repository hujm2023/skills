# 命名、风格、错误与边界规范

格式交给 `gofmt` 与 linter；本篇约束需要工程判断的可读性、命名、错误处理与外部边界约定。注释规则见 [注释、文档与 ASCII 源码图](comments-and-docs.md)。

## 业务流程可追踪与函数组织

- **入口可追踪**：从业务或事件入口出发，应能顺着读出关键决策、状态变更、数据去向、外部调用与失败后果；跨回调、队列或 goroutine 时能直接定位后续处理入口。
- **按降低理解成本抽取函数**：当一段逻辑表达了完整概念、隔离了独立变化点或消除了有意义的重复时再抽取。函数与文件长度仅作排查线索，不设硬行数上限。若调用者仍须逐行点开 helper 并记住共享状态才能拼出流程，说明抽取反而增加了负担。
- **文件内声明顺序**：`package` 注释 → `import`（标准库、第三方、本模块三组空行分隔）→ 常量与哨兵错误 → 类型定义 → 构造函数 → 导出方法 → 未导出方法与辅助函数。相关类型、构造与其方法就近放置；职责较重时每文件一个核心类型。
- **保持命名空间干净**：库代码禁止 dot import；带副作用的 blank import（`_ "pkg"`）仅允许放在 `main` 或测试包，使初始化副作用在应用入口处可见。

## 命名规范

Go 用首字母大小写表达导出可见性，标识符统一使用 `MixedCaps` / `mixedCaps`，禁止 `ALL_CAPS` 与 `snake_case`（例外：测试子例 `TestFoo_InvalidInput`、生成代码、OS/cgo 互操作）。

| 元素 | 约定 | 正例 | 反例 |
| --- | --- | --- | --- |
| 包名 | 小写单词、单数，禁止垃圾桶名 | `url`, `order`, `ring` | `utils`, `helpers`, `common`, `models` |
| 文件名 | 小写，可用下划线 | `task_scheduler.go` | `TaskScheduler.go` |
| 缩略词 | 全大写或全小写 | `URL`, `HTTPClient`, `xmlParser` | `Url`, `HttpClient`, `JsonData` |
| 接收者 | 1–2 字母缩写，同类型全方法一致 | `func (s *Server)` | `this`, `self`, 混用 `s`/`srv` |
| 接口 | 单方法用动词加 `-er` | `Reader`, `Closer`, `Sender` | `IReader`, `ReaderInterface` |
| 常量 / 枚举 | `MixedCaps`；枚举带类型前缀，iota 0 值设为未知态 | `MaxRetries`, `StatusUnknown = iota` | `MAX_RETRIES`, `StatusReady = iota` |
| 构造函数 | 单主类型用 `New`，多类型用 `NewType` | `ring.New()`, `http.NewRequest()` | `ring.NewRing()` |
| Getter | 省略 `Get` 前缀 | `u.Name()` | `u.GetName()` |
| 布尔字段与断言 | 保留 `is`/`has`/`can` 前缀 | `isReady`, `IsConnected() bool` | `connected bool`, `Connected() bool` |
| 选项与变体 | `WithXxx` 选项、`WithContext` 上下文、`In` 原地修改、`Must` 失败 panic | `WithTimeout`, `MustParse`, `SortIn` | 混用 `UseXxx`/`SetXxx`、`FetchCtx` |
| 哨兵错误 / 错误类型 | `Err` 前缀 / `Error` 后缀 | `ErrNotFound`, `PathError` | `NotFoundErr`, `ErrPath` |
| 错误字符串 | 全小写（含缩略词）、无末尾标点，哨兵带包名前缀 | `"store: invalid id"` | `"Invalid ID."`, `"not found"` |
| Import 别名 | 仅在包名冲突时添加 | `mrand "math/rand"` | 无冲突时强起短别名 |

- **消除口吃**：调用点已带包名，避免重复前缀，写 `http.Client`、`config.Parse()`、`dbpool.Status`，不写 `http.HTTPClient`、`config.ParseConfig()`、`dbpool.PoolStatus`。
- **作用域匹配长度**：短循环允许 `i`、`k`、`v`、`n`；跨函数或同作用域并存多个同类对象时写明角色（如 `srcConn` 与 `dstConn`），并在名称或类型上区分单位与口径（如 `timeoutMS` 或 `time.Duration`）。
- **调用点参数歧义**：遇到 `build(req, "", seed, false)` 这类难以分辨角色或零值的调用，优先通过准确实参名、具名常量或调用点短注释消除歧义；仍易混淆时再收敛为小型参数结构体或具名类型。

## 代码风格与控制流

- **语义边界换行**：超过 ~120 列时在语义边界换行。函数调用有 4 个及以上参数时，每行一个参数，右括号单独一行。签名过长时优先考虑收敛为参数结构体。
- **变量声明**：非零值用 `:=`，明确表示“从零值开始”时用 `var`（如 `var count int`、`var buf bytes.Buffer`）。
- **显式初始化切片与 map**：需要返回空集合或写入 map 时显式初始化（`[]T{}`、`map[K]V{}`、`make([]T, 0, n)`），防止 nil map 写入 panic 及 JSON 序列化为 `null` 而非 `[]`。已知容量再预分配，不凭空拍大数。
- **结构体字面量必须带字段名**：避免目标类型增删或重排字段时静默错位。
- **早返回与减少嵌套**：错误与边界条件优先处理并提前返回，保持主流程处于最浅缩进。`if` 块以 `return`/`break`/`continue` 结束时去掉多余的 `else`。
- **默认加覆盖**：简单的互斥赋值先赋默认值，再用 `switch` 或独立条件覆盖，避免冗长 `if / else if / else`。
- **具名布尔变量**：`if` 条件含 3 个以上子句时，抽取为语义清晰的具名布尔变量；开销较大的函数调用保持内联以保留短路求值。
- **优先 `range` 与泛型**：遍历优先用 `range`（Go 1.22+ 简单计数用 `range n`）。有具体类型时优先泛型 `[T comparable]`，避免退回到 `any`。
- **参数顺序与值/指针**：`context.Context` 放首位，其次输入，最后输出目标。小值类型（`int`、`string`、`bool`、`time.Time`）传值；需要修改、大结构体（约 128+ 字节）或需要区分 `nil` 时传指针。
- **字符串与转换**：简单转换用 `strconv`，复杂拼装用 `fmt.Sprintf`，循环拼接用 `strings.Builder`；错误信息中用 `%q` 暴露字符串边界。
- **最小化导出面**：能不导出就不导出，先私有再按真实外部调用方需要导出。重命名或收敛导出符号优先使用 `gopls` 等语义工具，避免 grep/sed 破坏接口隐式实现。

## 错误处理与成功语义

1. **永不静默忽略错误**：不要随意写 `_ = f()`；确实无需处理的收尾调用（如已失败路径上的诊断 flush）必须写明理由或用明确的 `//nolint:<linter> // <reason>`。
2. **用 `errors.Is` / `errors.As` 与 `errors.Join`**：判断哨兵错误用 `errors.Is`，提取错误类型用 `errors.As`（Go 1.26+ 对实现了 `error` 的具体类型优先用 `errors.AsType[T](err)`）；合并多个独立错误用 `errors.Join`（Go 1.20+）。
3. **严守 `%w` 与 `%v` 的合同边界**：
   - 包内部需要保留调用方匹配能力时，用 `fmt.Errorf("load config: %w", err)` 包装上下文。
   - 跨系统/对外边界需要隐藏内部错误类型或实现细节时，用 `%v` 格式化并记录完整技术细节到服务端日志，不把内部错误原文直接暴露给终端用户。
   - **错误包装方式属于可观察 API 合同**：整理旧代码时不能机械地把 `return ErrClosed` 改成 `fmt.Errorf("...: %w", ErrClosed)`，也不能随意把 `%v` 改成 `%w`，否则会破坏直接相等判断或意外暴露底层错误链。
4. **单次处理原则**：每层对错误**要么记日志、要么向上返回，禁止既打日志又原样返回**，避免同一故障在日志系统中被重复刷屏。
5. **区分错误与执行事实**：在涉及持久化、消息发送或远程调用的边界，明确区分“受理 / 持久化 / 对端接受 / 业务完成”。**绝不能由 `err != nil` 或超时直接推导“操作未执行，可以安全换新 ID 重试”**；未知状态必须保留稳定身份并交由权威查询或补偿路径裁决。
6. **`panic` 仅限不可恢复的契约违背**：业务可预期失败全部走 `error` 返回，不要用 `panic`/`recover` 做控制流。

## 日志、配置、序列化与生成代码边界

这些规则从服务端工程实践中抽离，与具体中间件无关：

- **结构化日志**：优先使用 `log/slog`（Go 1.21+）或项目指定的结构化日志器，禁止生产路径使用 `fmt.Println` / `log.Printf`。日志消息或检索关键字保持低基数、模板稳定，便于聚合告警；请求 ID、用户 ID、耗时、路径等高基数维度放进结构化 KV 字段。已有 `ctx` 时直接传入日志接口提取链路字段，不在业务调用处重复拼接同义字段。
- **技术开关与配置来源**：按值的读取与更新方式划分归属——启动期加载、运行期不变的静态开关统一放配置文件，不私下用环境变量偷偷覆盖；运行期热更新的动态开关统一放动态配置中心。同一事实只保留一个权威来源。
- **JSON 与 wire 协议**：对外序列化的结构体导出字段必须显式加 tag（如 `json:"id"`），避免重命名字段静默改变线协议。区分内部表示与外部 wire 协议：明确时间单位与数字精度，分清 `omitempty` 与 `omitzero` 语义，避免用进程级全局 JSON 替换钩子绕开边界；对外部协议契约补充边界测试。
- **生成代码只改源头**：`gen/` 或含 `Code generated ... DO NOT EDIT.` 头的文件禁止手工修改；接口或模型变化回到 IDL/schema 源文件修改，并通过项目生成命令刷新。

## 相关篇目

- 注释格式、中文迁移与 `interface` 强制注释要求见 [注释、文档与 ASCII 源码图](comments-and-docs.md)。
- 结构体封装、分层边界与反过度抽象见 [深模块、窄接口与反 Slop 架构](architecture.md)。
- 取消、超时、错误包装与测试校验见 [测试、Lint 与增量验证](testing-and-tooling.md)。
