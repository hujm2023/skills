# Implement and verify

Use project implementation and language standards, worktree tools and task-state owner. Confirm the physical root, branch, baseline, working-tree ownership and current authorization before source writes. Keep unrelated work intact.

For the shared spec path, read the accepted spec, original requirement/correction references, current review verdict and any task dependencies. Reuse the task worktree and [material identity](materials.md) established during planning. If a material decision remains unresolved, or goals, interfaces, state semantics or acceptance have changed since review, return the affected part to [spec review](spec-review.md). For editorial changes, record the new digest and why prior findings still apply; do not call reused findings a new review. An explicit project implementation entrypoint remains required where the project specifies one. A bounded small fix can use its brief behavior/check contract without manufacturing a spec pipeline.

## Slice and delegate

Implement one coherent, verifiable behavior at a time. Split only when the scope needs multiple contexts; derive blocking dependencies from code and validation already integrated, not a task-system label. Fix shared interfaces first and serialize conflicting writes. Use the host's existing workers or the selected project runtime, not a second scheduler.

Pass each worker the code root, common spec/task paths, baseline, owned scope, checks and permitted side effects. The main agent alone writes shared acceptance and state. Use separate child worktrees only when integration operations are authorized; otherwise serialize writers in the task worktree. Workers return actual changes, revision or uncommitted state, commands, exit results, coverage and limitations. They do not infer merge, push or cleanup permission from an implementation assignment.

## Features, refactors and migrations

Keep behavior behind a clear interface and make important states explicit. Favor existing patterns where they fit. A refactor needs evidence that intended behavior stayed the same; a feature needs evidence for its new contract. Migration comparisons should exercise the same inputs against old and new behavior, explaining intended differences in outputs, state and side effects. For behavior-parity migrations, compress subagent/legacy research into a structured **Contract Matrix** (`<=30` rows per protocol/endpoint: dimension, legacy exact behavior `file:line`, edge/error boundary, mapped test assertion) rather than prose dumps, and check off every row against both code and tests before completing the slice. When porting foundational state machines or transports from a reference repository, treat edge cases as unverified and add adversarial unit tests (stale in-flight callbacks, truncated bodies with `Content-Length`, concurrent window rollovers, loader panics, unknown control frames).

Use test-first work when requested or when a focused failing test best defines the change. Exercise a public boundary that reaches the real behavior, with expectations independent of implementation details. A reversible low-impact edit may need only a targeted build, script, interaction or existing test; do not create a harness to satisfy a ritual.

For UI changes, choose one implementation owner, preserve the existing product and design constraints, and make real rendering plus the key user path an explicit check. Page generation, a build or a static screenshot alone does not establish interaction acceptance. Use the available browser or native app capability for the actual target; report an unavailable target rather than asserting equivalence.

## Defects and performance

Start with an observable failure or measured baseline. Narrow the trigger and select a signal that distinguishes the symptom from unrelated failures. Maintain falsifiable hypotheses for difficult bugs and use focused instrumentation to eliminate them. Compare performance under equivalent inputs and conditions.

Fix the cause supported by evidence and rerun the original scenario. A unit test does not by itself resolve a browser, concurrency or production-only failure. If the original environment is unavailable, verify the closest reachable behavior and retain the gap. Keep a regression test when it can represent the actual failure; remove temporary instrumentation and account for diagnostics before delivery.

## Integration and completion

Run required project checks and checks relevant to the changed behavior. Verify the combined result after parallel integration. Broaden testing for discovered failures or dependencies, not by default after relevant checks pass. If integration invalidates a key design assumption, pause dependent work and update the decision rather than silently changing the spec.

Associate evidence with source revision or working-tree digest, command, scope, environment and artifact. Reuse unchanged-input results accurately; never present a skipped or reused check as a new pass. The main agent updates task acceptance only from integrated code and applicable evidence. Continue to [review and acceptance](review.md) for the spec path; an implementation status does not itself mean merged, delivered or deployed. For non-trivial or multi-phase changes (`>10` files or `>500` changed lines in a phase), passing tests are necessary but not sufficient to commit: run an independent read-only code review for that phase before committing it rather than accumulating unreviewed commits across phases.
