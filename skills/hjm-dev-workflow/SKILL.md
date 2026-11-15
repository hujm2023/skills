---
name: hjm-dev-workflow
description: Coordinate software work from requirements through implementation, review, and handoff. Also route explicit requests for domain models, design stress tests, throwaway prototypes, implementation plans, or codebase knowledge graphs. Defer to existing project workflow and documentation skills; skip routine edits and standalone explanations.
---

# Development workflow

Supply the missing coordination for the current task. Keep shared engineering methods here; keep project commands, domain rules, document destinations, and release policy in the project.

## Find the owner first

Read the applicable repository instructions and any workflow skill they designate for this task. Resolve a referenced project skill from the project's own paths before looking for a shared skill with the same name.

- If the project owns the requested stage, use that workflow. Do not run a second planning, implementation, or review pipeline beside it.
- Use the references below only for a stage the project leaves open. A language or writing skill can still own its specific standards within that stage.
- Existing document owners decide terminology, templates, and destinations. Reuse their glossary, specifications, and decisions; do not introduce competing documents or a new folder convention.

If a project-owned workflow is missing or unreadable, report that gap and follow the project's recovery rule. Do not treat its absence as permission to substitute this workflow. Preserve project stages that require explicit invocation.

Keep the user's original objective, later corrections, accepted decisions, and prior authorization together. A short status question does not cancel ongoing work. Ask again only when a consequential decision remains unresolved or an action exceeds the established scope. This skill grants no new permission to publish, message others, merge, deploy, or change unrelated configuration.

## Choose the current stage

Read only the reference needed now. Start where the work actually is; do not replay completed stages.

| Situation | Reference | Result |
|---|---|---|
| Intent, behavior, or module boundaries need a decision | [Plan](references/plan.md) | A bounded change with observable acceptance criteria |
| Build a feature, fix a defect, or change structure | [Implement](references/implement.md) | A focused change with evidence from the relevant behavior |
| Assess a diff or prepare it for delivery | [Review](references/review.md) | Findings and checks tied to the current revision |
| Pause, transfer, or resume unfinished work | [Handoff](references/handoff.md) | Enough current state for the next agent to continue |

A clear request can go straight to implementation. A review request stays a review unless fixes are requested. Completion may be a verified local diff; create commits or pull requests according to the user's request and the repository's process.

## Optional methods

When the project has no designated owner for the requested method, select one entry from [catalog.json](catalog.json). Prefer the nested instructions; use the listed legacy path if it is the only readable one.

| Requested work | Read on demand |
|---|---|
| Model terminology, domain boundaries, or architecture decisions | `domain-modeling` |
| Stress-test a plan or decision | `grilling` |
| Test a design with a throwaway prototype | `prototype` |
| Turn agreed requirements into steps, or execute an existing plan | `writing-plans` or `executing-plans` for the requested stage |
| Explicitly request a knowledge graph, or work in a project with `graphify-out/` where the graph is relevant | `graphify` |

Use these methods within the user's scope and project workflow. Treat a named optional helper inside a method as optional when it is unavailable; do not silently install it or restart planning.

## Delegate with clear ownership

Parallelize independent investigations, competing designs when the choice matters, or disjoint implementation slices. Give each worker the objective, relevant project instructions, owned files, acceptance criteria, and permitted side effects. Choose available capabilities; do not require a particular model, agent name, or vendor tool.

Keep changes to shared files coordinated. The task owner checks the integrated result and its evidence; several successful worker reports do not prove the combined change works. Use an independent review for consequential or uncertain changes when practical, rather than requiring multiple reviewers for every edit.

## Deliver evidence at the right size

Report the resulting behavior, significant decisions, checks actually run, and unresolved limitations. Distinguish an executed result from an expected one. If a check cannot run, state what prevented it and what narrower evidence exists. Use the project's delivery format and link supporting artifacts when a short explanation is insufficient.
