# Review, accept and deliver the current change

This reference reviews implementation. Use [spec review](spec-review.md) for an unimplemented proposal. A review-only request returns findings; it does not authorize fixes, merging or publication.

## Fix the comparison and evidence

Identify the comparison base and actual material: committed changes, staged/unstaged work, relevant untracked files or a specified PR revision. Resolve refs before relying on them. An empty branch diff can miss unfinished local work. Use current spec/task and original requirement references, applicable project rules, and actual check results; disclose a missing requirements comparison instead of inferring requirements from code.

For non-trivial spec-driven or multi-phase changes (`>10` files or `>500` changed lines per phase), run an independent read-only review **before committing each phase**, covering **requirements/Spec** and **project standards** when available. Give reviewers the same base and implementation state; preserve their distinct findings. Shard large diffs by module boundary (`<=15–20` files per read-only reviewer) so deep reviews finish reliably without timeout. For parity migrations, require every claimed regression to cite both legacy and new `file:line` before accepting it as a defect. If invoking a local external review CLI (such as `omp`), verify the exact model/provider ID (e.g., `--list-models`) before dispatching shards. If independence is unavailable, perform separate passes and report the limit. Small routine edits do not need a review panel.

Before delegation, allocate the spec-adjacent `review-xx.md` for this round under [materials](materials.md). Persist findings, verdict, comparison base, reviewed implementation state and limits there, then return its path. For parallel reviewers in one round, the main agent writes the combined report with each reviewer's findings attributed separately; reviewers do not concurrently write that file.

- **Requirements:** Check accepted behavior, corrections, non-goals, omissions and unrequested scope against implementation and evidence.
- **Standards:** Check project contracts, interfaces and applicable rules. Separate documented violations from design preferences; do not duplicate mechanical checks already enforced by tools.
- **Behavior evidence:** For both axes, determine which claims have actual observation, which checks were reused and what remains unverified. Reproduce suspected defects when practical and label unverified risks.

Prioritize actionable findings with code/spec locations, consequence and necessary correction. Following fixes or rebase, refresh affected checks and findings for the new state; an old review cannot approve a different patch.

## Acceptance

For each acceptance item, identify the implementation, check/observation, actual result, evidence and remaining limits. An independent review does not substitute for running the relevant behavior; passing tests do not establish that the original task is complete. Do not mark acceptance complete while required checks fail or are not run, key evidence is missing, blocking findings remain, or implementation/validation is still ongoing.

The main agent records the final revision and acceptance in the current [materials](materials.md), not in a second task system. Keep the project's status semantics. Integrated and accepted work does not imply a merge to a long-lived branch, push, release or deployment.

## Authorized delivery and merge-back

A verified local diff may be the requested delivery. Use the repository's commit/PR format and current authorization; implementation alone does not mandate a commit or PR. Stage only task source, tests and necessary durable documents, never ignored process material.

When merge-back is authorized:

1. Resolve the recorded source and project integration/target branch; do not assume it is named main. Fix exact commits, verify worktree ownership and check for unrelated changes or existing merges. Use the project's merge preflight/manager when provided.
2. Compare target movement since the task baseline and affected overlaps. A stale plan is evidence to refresh, not permission to overwrite or reset either side. Handle conflicts within the authorized task; a changed design decision requires affected review before continuing.
3. Merge through the project's approved mechanism and inspect the resulting target. Verify the merged result there, reusing evidence only where relevant inputs remain demonstrably unchanged and rerunning affected checks for target movement or integration changes.
4. Preserve or archive process material using [materials](materials.md) before any authorized cleanup. Follow project manifest/archive/finalize handling; keep source and material when delivery or cleanup remains unauthorized or blocked.

Merge, push/PR, release and cleanup are distinct scopes; reuse existing authorization without asking again when it covers the precise action. Do not turn a project's dev-to-main release process into the default feature merge path.

Report resulting behavior, significant decisions, actual checks, current revision and material limitations. Link supporting artifacts where useful. Distinguish completed, verified, unverified and pending operations; a visual summary is optional, not another delivery workflow.
