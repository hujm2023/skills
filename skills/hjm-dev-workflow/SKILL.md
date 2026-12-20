---
name: hjm-dev-workflow
description: Coordinate non-trivial software changes, turn agreed requirements into a local spec, review a spec before implementation, resume and deliver a scoped change, or handle explicit requests to delegate parallel investigations using the current host's agents. Use for missing project workflow stages; defer to project owners and explicit stage entrypoints. Skip standalone explanations, visual design, and routine edits that need no coordination.
---

# Development workflow

Supply the missing coordination for the current stage. Project rules own commands, domain language, document destinations, worktree tools and delivery policy. Keep one task owner; specialists contribute a bounded method or check.

## Resolve ownership and current scope

Read applicable repository instructions and resolve project-owned skills from their project paths first. If the project owns this stage, use that owner instead of running a shared pipeline beside it. A missing project skill is a recovery gap, not permission to replace it with a same-name global package. Preserve explicit project entrypoints; recognizing a development request does not invoke every stage.

Determine ownership for the actual artifact: reviewing an unimplemented spec is different from checking source code against a spec. A project `code-review` owner for the latter does not by name alone own the former. Follow an explicit project spec-review policy when present; otherwise this skill can supply that missing stage without invoking the project's implementation pipeline.

Keep the original objective, later corrections, accepted decisions and authorization together. A status question does not cancel the task. Follow explicit user changes to the workflow; do not ask again for unchanged decisions. This skill grants no permission to publish, message others, merge, deploy or modify unrelated configuration.

## Select only the current reference

| Current task | Read | Result |
| --- | --- | --- |
| Clarify behavior or turn discussion into a spec | [Plan/spec](references/plan.md) | Bounded behavior, decisions and observable acceptance |
| Assess a spec before source implementation | [Spec review](references/spec-review.md) | Findings and a verdict tied to that spec and original requirements |
| Build, fix, migrate or execute an accepted plan | [Implement](references/implement.md) | Focused changes and actual behavior evidence |
| Review code, check acceptance or deliver an authorized change | [Review/delivery](references/review.md) | Requirements and standards findings, acceptance evidence, scoped delivery |
| Answer a feasibility or prototype question | [Experiment](references/experiment.md) | A reproducible result with explicit limits |
| Pause, transfer or resume work | [Handoff](references/handoff.md) | Current state and the next action |

For non-trivial development without a project owner, use spec → independent spec review → implementation → code review and acceptance. Fix the task worktree when producing the spec, using [materials](references/materials.md) before writing process files. A short, unambiguous change can go directly to focused implementation and checks; a user-requested spec always takes the spec path. Read only the needed reference, not the full sequence up front. Reuse an existing accepted spec and valid review instead of replaying them.

A spec-only or review-only request ends at that artifact. Otherwise continue through authorized stages after their checks; phase labels and review verdicts do not expand authorization. Projects may have different gates and explicit entrypoints; do not retrofit this shared sequence into them.

## Methods without competing workflows

Use [plan](references/plan.md) for bounded decision pressure-testing and [experiment](references/experiment.md) for throwaway prototypes. These local methods do not require an upstream interview, tracker, model or branch-finishing workflow.

[catalog.json](catalog.json) retains installed methods for explicit requests or a needed specialist reference. `writing-plans` and `executing-plans` are explicit/reference options, not the default route for planning or implementation. Likewise do not automatically load the original `grilling` or `prototype` package merely because the task involves uncertainty or a prototype. Domain modeling is useful when terminology or state ownership actually needs work; graphify requires an explicit graph request or a relevant existing graph.

For a selected catalog member, prefer a readable `.members/<name>/INSTRUCTIONS.md`, then its listed legacy candidates. Resolve aliases and deduplicate by realpath. Registration does not prove installation or tool availability. Before adopting a named method, check its dependencies, artifact location, side effects and return point; preserve the user's task and project policies if its author assumes a different workflow. Report a missing required capability without silently installing it or inventing success.

## Delegate within one runtime

Use the host's available subagent capability for ordinary independent investigations, reviews or disjoint implementation slices. Give each worker the objective, project rules, code root, common spec path, baseline, owned files, acceptance and permitted side effects. The main agent owns integration and shared state; successful worker reports do not prove the combined result.

For delegated spec or implementation reviews, assign a `review-xx.md` report beside the spec before dispatch, following the round numbering and writer ownership in [materials](references/materials.md). The review result must be written there, with the report path returned to the task owner; a chat-only answer does not complete the review artifact.

Claim parallel worker completion only when distinct workers were successfully created or assigned, their identities are known, and each returned an actual result. A plan to delegate, concurrent shell reads or a wait with no worker identities is not evidence of agent work. If delegation is unavailable or cannot be verified, perform the permitted work sequentially and explicitly report that limit rather than claiming parallel completion.

Keep delegation within the current host runtime; do not dispatch the same task through competing runtimes. No fixed model or vendor role is required. If independent execution is unavailable, use sequential passes and report the independence limit.

Report resulting behavior, decisions, checks actually run and material gaps. Reused evidence is not a new run. Choose diagrams or platform tools only when the requested artifact needs them; a spec review containing tables remains a spec review.
