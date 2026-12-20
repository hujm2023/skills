# Plan a bounded change and write its spec

Use this reference only for a stage not owned by the project. Investigate the current implementation and relevant prior decisions before asking questions. Separate verified facts, assumptions and user choices; a discoverable path, API or constraint is an investigation task, not a question for the user.

For a small unambiguous change, a short statement of behavior and its check is enough. For non-trivial development, or whenever the user requests a spec, prepare a reviewable specification. An existing project plan can serve as that spec if it contains the required behavior and acceptance; do not create a parallel document just to rename it.

Before writing process material, follow [materials](materials.md): establish or reuse the task worktree, physical root, branch, baseline and one ignored material directory. Keep unrelated local edits intact. Investigation and independent explanation do not need a development worktree merely to proceed.

## Define the contract

Scale the length to the task, covering:

- The original problem, affected user or caller, current behavior and explicit non-goals.
- Numbered desired behaviors and observable acceptance criteria, including meaningful failure and boundary cases.
- Module and interface ownership, important states and transitions, failure semantics, compatibility and alternatives that matter.
- Test or observation boundaries, relevant existing checks, required environment and evidence still needed.
- Unknowns that could invalidate the design, and the cheapest experiment that could resolve each.
- Accepted decisions, original requirement references, source revision and existing authorization facts.

Describe stable behavior rather than prescribing every implementation line. Use current source paths and symbols as revision-bound evidence. Keep terms in the project's existing glossary; proposed behavior does not become a canonical fact merely because it appears in the spec.

## Resolve consequential decisions

Pressure-test only choices that could change the design, safety boundary or acceptance. Trace their prerequisites; ask together the independent decisions that can be answered now, giving a recommended choice and its tradeoff. Investigate facts yourself and continue independent work while awaiting a decision. Do not interview again about accepted, unchanged choices or prolong a small task to exhaust a checklist.

Use [experiment](experiment.md) when a compatibility, state or UI question needs observation. Compare genuinely different designs only when that comparison could change the decision. Record rejected alternatives when their rationale will matter later.

## Review and optional task slicing

Mark unresolved material decisions as draft. A ready spec has clear behavior and feasible acceptance, but readiness grants no implementation permission. Send its current version and separate original requirement/correction evidence to [spec review](spec-review.md) before source implementation in this shared workflow.

After review, split only work that needs multiple coherent slices. Each slice has a complete observable behavior, acceptance, owned boundaries and real blocking dependencies. Fix shared contracts first; serialize overlapping writes. Check that slices cover the accepted spec without adding scope and that dependencies are acyclic. A single-context task can use the spec directly without a tickets directory.

For a spec-only request, deliver the material path, baseline, maturity, open decisions and next step, then stop. Otherwise continue within existing authorization and applicable project stage gates; a new test boundary alone does not require a new approval round.
