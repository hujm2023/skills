---
name: go-deslop
description: Audit, refactor, and architect Go codebases for deep modules and narrow interfaces using a zero-dependency go/types structural graph analyzer (layer-violation, tangle, field-leak, shallow-package, over-exported, wide-directory, long-file) with a monotonic allowlist ratchet. Use when asked to deslop a Go repo, untangle packages/types, audit struct encapsulation or exported surfaces, establish architectural guardrails, or design new Go packages and services.
---

# Go Deslop: Deep Modules & Narrow Interfaces

Bring John Ousterhout's *A Philosophy of Software Design* (**deep modules, narrow interfaces**) and George Miller's cognitive limit (**`HELD_IN_MIND = 7`**) to any Go codebase through semantic reference-graph analysis and first-principles refactoring.

Always respect the target repository's own architecture rules, `AGENTS.md`, coding standards, and authorization boundaries. Do not override project-owned conventions or silently rewrite production code without the user's scope and approval.

## Bundled Zero-Dependency Analyzer (`godeslop`)

This skill bundles a standalone Go static analyzer in `tools/godeslop/` built purely on the Go standard library (`go list -json -export -deps`, `go/ast`, `go/types`). It requires **zero changes to the target project's `go.mod`**.

### Run on Any Go Repository

```bash
# 1. Full structural audit (text + ASCII diagrams)
go -C ~/.agents/skills/go-deslop/tools/godeslop run . -root "$PWD"

# 2. Scope to specific directories (e.g. pkg and services)
go -C ~/.agents/skills/go-deslop/tools/godeslop run . -root "$PWD" -scope pkg,services

# 3. Freeze existing debt into a monotonic ratchet allowlist
go -C ~/.agents/skills/go-deslop/tools/godeslop run . -root "$PWD" -update-allow .deslop-go.allow

# 4. Enforce ratchet (fails only on NEW findings or EXPANDED tangles; fixing/shrinking always passes)
go -C ~/.agents/skills/go-deslop/tools/godeslop run . -root "$PWD" -allow .deslop-go.allow

# 5. Machine-readable output for CI or audit reports
go -C ~/.agents/skills/go-deslop/tools/godeslop run . -root "$PWD" -format json
go -C ~/.agents/skills/go-deslop/tools/godeslop run . -root "$PWD" -format sarif
```

If the project already ships its own repository-local copy (for example `support/devtools/lint/godeslop` or `make lint-go-deslop`), prefer the project's entrypoint.

## The 7 Go Structural Rules

| Rule | What It Catches | Go-Specific Adaptation & Anti-Gaming |
| --- | --- | --- |
| `layer-violation` | Upward/cross-layer imports (`domain` -> `adapter`/`app`/`runtime`/`cfg`/frameworks, `pkg` -> `services`) and grab-bag package names (`util`, `common`, `helpers`, `shared`, `misc`) | Configurable via `.godeslop.json`; complements `depguard` |
| `tangle` | Type/function SCC spanning `> 1` package, or `> 7` mutually referencing members in 1 package | Built on `go/types` reference graph; draws shortest cycle through the cheapest cut |
| `field-leak` | Outsiders (including same-package free functions and sibling types) mutating, addressing, calling methods on, or extracting mutable handles from a guarding struct's fields | Automatically exempts pure DTO/Wire/Config structs (zero unexported fields); **pierces getters/setters**; treats returning uncloned `slice`/`map`/`chan`/pointers as ownership leaks; exempts same-package `New*`/`With*` construction |
| `shallow-package` | Behavioral package where external packages call `shown > 7` working functions, `hidden <= shown` (1:1 break-even), and a cognitive list (`things` or one type's methods) exceeds `7` | Uses `types.Implements` + stdlib error/encoding protocols to **exclude interface implementations**; **pierces & ignores pure forwarders and accessors** so fake private helpers cannot game `hidden`; exempts pure schema/DTO packages |
| `over-exported` | `> 7` exported non-interface functions/methods in an `internal/` package with zero non-test external callers | Targets Go's sub-package split failure mode where private helpers become capitalized unnecessarily |
| `wide-directory` | `> 15` production `.go` files and subdirs containing production Go code | Excludes `*_test.go` by default (use `-include-tests-layout` if desired) |
| `long-file` | Non-generated production `.go` file `> 2,000` lines | Skips `ast.IsGenerated` files automatically |

## Workflow 1: Refactoring an Existing Go Codebase

1. **Establish baseline**: Run `godeslop` over the target scope (e.g., `-scope pkg,services`) and inspect findings grouped by rule and owner package.
2. **Fix from first principles — never game the linter**:
   - **`tangle`**: Inspect the cheapest cut in the diagnostic diagram. Separate the orchestrator from pure state/algorithm components so the orchestrator calls both instead of them knowing each other. Never merge two tangled types into one giant struct just to hide the cycle.
   - **`field-leak`**: Inspect **all** leaked fields of the struct holistically. Identify the callers' real business intents, replace scattered field mutations with 2–4 intent-revealing methods, and return scalars or `Clone()` snapshots. Never wrap fields in `GetRawSlice()` or `SetX()` setters.
   - **`shallow-package`**: Apply the **delete test** — if removing the package or wrapper makes complexity vanish, inline it. If splitting into sibling sub-packages forced wide exports, merge back into one cohesive package or hide behind a narrow facade + `internal/`. Never pad with dummy private forwarders.
   - **`over-exported`**: Unexport internal helpers that have no real external production callers.
   - **`wide-directory` / `long-file`**: Carve out cohesive sub-capabilities with narrow exported surfaces (`<= 7`) and strictly one-way dependencies, one batch at a time. Never split files mechanically while exporting everything.
3. **Draw Before/After structure**: Before applying non-trivial structural refactors, draw a concise before/after dependency or ownership diagram so the reviewer can verify the architectural improvement.
4. **Verify & ratchet**: Run focused behavioral tests at module boundaries (never add `ForTest` exports or reflect on private fields), re-run `godeslop`, and refresh the allowlist so debt strictly decreases.

## Workflow 2: Designing New Go Packages & Services

Before writing a new package or service, apply the full design checklist in [references/go-architecture-checklist.md](references/go-architecture-checklist.md):

1. **Package by capability, never by grab-bag** (`internal/domain` -> `internal/app` / `internal/adapter` <- `internal/runtime` <- `cmd/`).
2. **Respect Miller's Law (`<= 7`)**: Aim for `<= 7` core exported concepts per behavioral package and `<= 7` primary methods per stateful type, hiding substantially more implementation than you expose (`hidden > shown`).
3. **Accept narrow consumer interfaces (1–3 methods), return concrete structs**: Only introduce interfaces at real substitution / external I/O seams.
4. **Separate pure DTOs from guarding structs**: Keep all state, locks, channels, and mutable slices unexported inside guarding structs.
5. **Zero mutable package globals & explicit lifecycle ownership**: Inject all dependencies via constructors; roll back partial construction in reverse order; bound every goroutine and queue with `context.Context` and deterministic shutdown/join.
