# Go Architecture & Anti-Slop Design Checklist

Reference guide for designing new Go modules and refactoring existing Go packages toward deep modules, narrow interfaces, and explicit ownership.

## 1. Dependency & Package Granularity

- **One-way DAG**:
  - `cmd/` -> `internal/runtime` -> (`internal/adapter`, `internal/app`) -> `internal/domain`
  - Shared cross-service capabilities live in `pkg/`; single-service code stays inside that service's `internal/`.
  - `internal/domain` imports zero web/RPC/DB/MQ/config frameworks.
- **Avoid premature sub-package explosion**:
  - Go's visibility boundary is the **package**. Splitting one cohesive package into 8 sibling sub-packages forces internal helpers to become exported (`UpperCase`), turning one deep module into 8 shallow ones.
  - Split files by concern inside one package first; create a new sub-package only when you can name the complexity it hides behind a narrow (`<= 7`) exported API.
- **Ban grab-bag packages**: Never create `util/`, `utils/`, `common/`, `helpers/`, `shared/`, `misc/`, or `types/`.

## 2. Interface & Abstraction Discipline

- **Consumer-side narrow interfaces**: Define interfaces in the package that *uses* them, keeping them to **1–3 methods** (hard ceiling ~7).
- **Return concrete structs**: Constructors return `*ConcreteType`, not `Interface`, unless multiple production implementations must be selected dynamically at runtime.
- **The Delete Test**: Imagine deleting a wrapper, manager, or port layer.
  - If protocol translation, concurrency safety, error classification, or recovery invariants would scatter across callers, keep it.
  - If complexity simply disappears and only 1:1 argument forwarding remains, delete/inline it.
- **Watch composition-root glue**: If `runtime` needs dozens of thin `fooPorts` bridge structs just to wire sub-packages together, your sub-package ports are over-fragmented.

## 3. Struct Encapsulation & State Integrity

- **Separate two struct roles strictly**:
  - **Data / Contract struct (DTO, Wire, Config, Event, Snapshot)**: Exported fields, no mutexes, no hidden lifecycle.
  - **Guarding struct (Engine, Service, Session, Queue, Store)**: All internal state fields, locks, channels, slices, and maps are **unexported**. Callers invoke intent-revealing methods.
- **Never leak mutable Go reference types**:
  - Returning a `slice`, `map`, `chan`, or `*InternalSubStruct` from a getter leaks mutable and concurrency ownership.
  - Return immutable values, scalars, or explicit `Clone()` snapshots.
- **Parse, don't validate**:
  - Represent mutually exclusive outcomes with cohesive domain types rather than parallel `(ok bool, reason string, err error)` combinations.
  - Ensure each fact (e.g. instance identity, epoch, mode) has a single source in constructor options so later options cannot silently overwrite earlier ones.

## 4. Lifecycle, Concurrency & Globals

- **Zero mutable package-level globals**: No package-level `var defaultRegistry` or `SetGlobalXxx()`. Inject dependencies explicitly via constructors so instances and parallel tests are fully isolated.
- **Atomic construction rollback**: When a constructor acquires multiple resources (DB, sockets, timers, workers), register cleanup immediately upon acquisition and release in reverse order on any subsequent error; transfer ownership to the runtime only on success.
- **Bounded asynchronous work**: For every goroutine you spawn, explicitly document and enforce:
  1. Owner (who starts it)
  2. Cancellation & join point (who waits for exit after `ctx.Done()`)
  3. Queue/channel capacity and backpressure policy (drop, reject, block)
  4. Channel closer (single writer closes; never leave orphaned senders)

## 5. Customizing `.godeslop.json`

Place `.godeslop.json` in any Go repository root to tailor `godeslop` to that repo's layout:

```json
{
  "packages": ["./pkg/...", "./internal/...", "./cmd/..."],
  "scope_prefixes": ["pkg", "internal"],
  "exclude_patterns": ["gen/", "third_party/", "vendor/", "mocks/"],
  "max_file_lines": 2000,
  "max_dir_members": 15,
  "contract_packages": ["pkg/api/schema"],
  "banned_pkg_names": ["util", "utils", "common", "helpers", "shared", "misc"],
  "layer_rules": [
    {
      "name": "domain-isolation",
      "from_match": ["/internal/domain", "internal/domain"],
      "deny_imports": ["/internal/app", "/internal/adapter", "/internal/runtime", "database/sql"],
      "description": "domain layer must remain free of outer layers and infrastructure clients"
    }
  ]
}
```
