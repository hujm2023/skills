# 并发、Context 与生命周期规范

并发是资源责任问题，不是语法技巧。每一个 goroutine、timer、channel 和外部连接都必须有确定的创建者、取消途径、等待退出点与失败清理责任。

## 启动 goroutine 前的四个必答问题

1. **谁启动它**（归属哪个组件或请求）？
2. **如何通知它退出**（`context.Context` 取消、channel 关闭或显式 stop 信号）？
3. **谁等待它真正退出**（`sync.WaitGroup`、`errgroup.Group` 或 `done` channel）？
4. **队列容量与背压策略是什么**（阻塞、拒绝、丢弃旧数据还是返回不确定状态）？

四个问题答不全之前，先评估能否直接同步执行；不要在没有测量证据时引入异步并发。

## Goroutine 与 Channel 纪律

- **禁止 fire-and-forget**：没有退出机制和等待点的 goroutine 会随流量或重试持续泄漏。
- **仅由发送方关闭 channel**：接收方关闭会在发送方后续写入时触发 panic。
- **显式标注 channel 方向**：参数与返回值使用 `chan<- T` / `<-chan T`，让编译期阻止误用。
- **优先传值或不可变副本**：通过 channel 传递指针会把所有权转移退化成隐式共享内存。
- **默认无缓冲 channel**：带缓冲队列会掩盖背压，仅在有实测吞吐/突发吸收依据并明确满队列策略时设置容量。
- **`select` 始终兼顾 `ctx.Done()`**：防止下游阻塞时无法响应上游取消。
- **热循环禁止重复 `time.After`**：每次调用都会分配新 timer，长期循环改用 `time.NewTimer` 配合 `Stop` 与 `Reset`。
- **正确使用 `WaitGroup` 与 `errgroup`**：
  - `wg.Add(1)` 必须在 `go` 语句之前调用，否则 `Wait()` 可能提前返回。Go 1.25+ 对不 panic 且无需传回错误的简单等待任务，可优先用 `wg.Go(func() { ... })`。
  - 需要收集首个错误、错误时取消兄弟协程或限制并发度时，优先用 `golang.org/x/sync/errgroup`（含 `WithContext` 与 `SetLimit(n)`），避免手写脆弱的 worker pool。

## 同步原语选型

| 场景 | 选型 | 关键注意点 |
| --- | --- | --- |
| 协程间传递数据所有权 | Channel | 传副本；发送方关闭；带方向签名 |
| 保护结构体共享状态 | `sync.Mutex` / `sync.RWMutex` | 临界区保持极短，**绝不持锁执行网络/磁盘 I/O**；绝不将 `RLock` 升级为 `Lock`（死锁） |
| 简单计数器、布尔状态位 | `sync/atomic` | 优先使用带类型原子（`atomic.Int64`、`atomic.Bool`，Go 1.19+） |
| 读多写少的并发 map | `sync.Map` | 原生 map 并发读写会直接 fatal crash；写多场景优先 `RWMutex` + 普通 map |
| 单次初始化 / 防并发击穿 | `sync.Once` / `singleflight` | Go 1.21+ 可用 `OnceFunc` / `OnceValue` / `OnceValues` |
| 临时对象复用减压 GC | `sync.Pool` | `Put` 前必须清空/重置字段，避免跨请求泄漏数据 |

## `context.Context` 传播规范

1. **首参固定**：函数需要取消、超时或请求级元数据时，第一个参数写 `ctx context.Context`。
2. **禁止存入 struct**：struct 生命周期通常长于单个请求，存储 `ctx` 会导致后续调用误用已取消或属于其他请求的上下文。
3. **禁止传 `nil`**：尚无合适来源时暂传 `context.TODO()` 作为待补标记，不要传 `nil`。
4. **全链路透传请求 `ctx`**：仅在顶层入口（`main`、初始化、测试）创建 `context.Background()`；调用链中段新起 `Background()` 会切断超时与取消传播。
5. **必然调用 `cancel()`**：`WithCancel`、`WithTimeout`、`WithDeadline` 在所有控制流路径上必须调用 `cancel()`（通常 `defer cancel()`），除非所有权明确转移给调用者；否则子 context 会挂在父节点上泄漏 timer。
6. **值键使用未导出自定义类型**：禁止用裸 `string` 作 key，防止不同包同名覆盖。
7. **仅传请求级元数据**：Trace ID、请求 ID 等跨层元数据才放进 `ctx`；业务必选参数留在函数签名中保留类型检查。
8. **脱离请求取消必须有界**：副作用完成后若需继续刷写审计记录或清理资源而不能被原请求取消打断，使用 `context.WithoutCancel(ctx)`（Go 1.21+）并**立刻套上显式的 `WithTimeout` 预算**。

## 零可变全局状态与原子构造回滚

- **禁止可变包级全局状态**：不定义包级 `var defaultRegistry` 或 `SetGlobalXxx()`；所有依赖通过构造函数显式注入，确保多实例与并行测试完全隔离。
- **多资源构造逆序回滚**：构造函数依次获取多个资源（如 DB 连接、监听端口、后台协程）时，每取得一个就立即登记清理回调；中途任何一步失败，按获取的**逆序**释放已取得资源，并保留可诊断错误。只有全部构造成功后，才将释放责任移交给运行时。

```go
func NewServer(cfg Config) (srv *Server, retErr error) {
	var cleanups []func()
	defer func() {
		if retErr == nil {
			return
		}
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}()

	db, err := openDB(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	cleanups = append(cleanups, func() { _ = db.Close() })

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return nil, fmt.Errorf("listen %q: %w", cfg.Addr, err)
	}
	cleanups = append(cleanups, func() { _ = ln.Close() })

	return &Server{db: db, ln: ln}, nil
}
```

## 四个必须区分的生命周期时刻

源码注释与接口合同必须分清下面四个事件，禁止混为一谈（见 [注释、文档与 ASCII 源码图](comments-and-docs.md)）：

```text
发起取消(cancel)  ->  执行退出(join)  ->  资源释放(close)  ->  业务完成(finalized)
```

- **取消只是请求退出**，不代表 goroutine 已经停止访问共享依赖。
- **优雅关闭标准顺序**：停止接收新工作 → 取消或排空在途任务 → 等待（join）所有仍可能访问依赖的 worker 退出 → 按依赖逆序关闭底层资源（DB、连接池、文件句柄）。
- **明确数据借用与复制**：跨异步边界传入切片、buffer 或回调数据时，说明调用方返回后是否仍可修改原数据，由谁复制、由谁释放。

## 并发验证

并发改动配合 `go test -race` 验证；涉及 goroutine 退出的包配合 `go.uber.org/goleak`；Go 1.25+ 时间相关并发逻辑优先使用 `testing/synctest`。详情见 [测试、Lint 与增量验证](testing-and-tooling.md)。
