# A shared workflow that leaves project decisions local

`hjm-dev-workflow` supplies coordination when a repository has no owner for a development stage. A repository that already defines planning, implementation, review, or documentation continues to use those definitions. The shared skill does not replace project skills, duplicate their names, or establish a second source of project policy.

The source has one short entry point and four references: plan, implement, review, and handoff. Only the current stage is read. This keeps ordinary edits lightweight and allows different repositories to retain different trackers, worktree tools, test commands, document layouts, and delivery rules.

## Upstream comparison

This design was researched on 2026-11-14 against these fixed revisions:

- [pstack](https://github.com/cursor/plugins/tree/3dbd22ff12742fb28c9700b9760baa29ed41dc13/pstack), in `cursor/plugins` at `3dbd22ff12742fb28c9700b9760baa29ed41dc13`.
- [Skills For Real Engineers](https://github.com/mattpocock/skills/tree/5863806dd4e15c63174bee4e7515a4256792ecfa), by Matt Pocock, at `5863806dd4e15c63174bee4e7515a4256792ecfa`.

| Concern | pstack | Matt Pocock's skills | Choice here |
|---|---|---|---|
| Composition | A central mode routes tasks into detailed playbooks | Small skills separate orchestration from reusable engineering disciplines | One thin coordinator, with project owners taking precedence |
| Design | Understand the subsystem, explore designs, establish types and interfaces before implementation | Clarify intent, develop shared domain language, specify work and split it into tickets | Reuse accepted intent; resolve consequential uncertainty without making every change a planning exercise |
| Testing | Focused failing tests for bugs with a practical local test path; other execution evidence when appropriate | Test public boundaries through small red/green slices, with explicit agreement on test boundaries | Select checks for the actual behavior; use test-first work when requested or useful, without requiring new tests for every edit |
| Review | Adversarial review and evidence from the surface where behavior occurs | Independent Standards and Spec reviews | Keep requirements, project contracts, and execution evidence distinct; scale independent review to the change |
| Autonomy | Strong orchestration, model-role configuration, and integration with its host tools | Explicit orchestration commands alongside automatically usable disciplines | Continue within existing authorization, use available capabilities, and preserve explicit stage boundaries |
| Delivery | Ordered commits and a prescribed PR workflow | A prescribed visual summary, evidence, and merge-risk template | Follow the repository's format and the requested publication scope |

## Methods retained

The shared skill uses behavior-first acceptance, explicit data and state boundaries, focused feedback loops, independent expectations in tests, and review evidence tied to a concrete revision. Handoffs preserve the current state and settled decisions so a new session can continue without repeating the whole process.

Project vocabulary remains authoritative. Domain records are created only when a real concept or lasting decision needs to be captured through the project's existing documentation process. Local commands, host paths, private project details, and credentials do not belong in this shared source.

## Author-specific rules left out

The skill has no fixed model names, mandatory multi-model competition, vendor-specific subagent types, or dependencies on a particular browser controller, issue tracker, or worktree manager. It does not automatically create a PR after every task, force ready versus draft status, or authorize external messages and releases.

It also avoids mandatory interviews and repeated approval of already settled test boundaries. A user-requested checkpoint and a repository's explicit stage gate still apply. An unavailable project-owned skill is not a reason to silently replace that project's process with this one.

These choices keep the engineering methods portable while leaving policy and product decisions where they are maintained.

## Source references

pstack:

- [Mode and autonomy](https://github.com/cursor/plugins/blob/3dbd22ff12742fb28c9700b9760baa29ed41dc13/pstack/skills/poteto-mode/SKILL.md)
- [Architecture workflow](https://github.com/cursor/plugins/blob/3dbd22ff12742fb28c9700b9760baa29ed41dc13/pstack/skills/architect/SKILL.md)
- [Bug-fix workflow](https://github.com/cursor/plugins/blob/3dbd22ff12742fb28c9700b9760baa29ed41dc13/pstack/skills/poteto-mode/playbooks/bug-fix.md)
- [TDD scope](https://github.com/cursor/plugins/blob/3dbd22ff12742fb28c9700b9760baa29ed41dc13/pstack/skills/tdd/SKILL.md)
- [PR workflow](https://github.com/cursor/plugins/blob/3dbd22ff12742fb28c9700b9760baa29ed41dc13/pstack/skills/poteto-mode/playbooks/opening-a-pr.md)

Matt Pocock:

- [Domain modeling](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/domain-modeling/SKILL.md)
- [TDD](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/tdd/SKILL.md)
- [Bug diagnosis](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/diagnosing-bugs/SKILL.md)
- [Implementation](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/implement/SKILL.md)
- [Two-axis review](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/code-review/SKILL.md)
- [PR presentation](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/pr/SKILL.md)

## Attribution and license

The workflow text in this repository is original writing informed by the public engineering methods above; it does not vendor either upstream skill collection. pstack is MIT licensed, copyright 2026 Lauren Tan ([license](https://github.com/cursor/plugins/blob/3dbd22ff12742fb28c9700b9760baa29ed41dc13/pstack/LICENSE)). Matt Pocock's collection is MIT licensed, copyright 2026 Matt Pocock ([license](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/LICENSE)). If a future change incorporates their text or other substantial material, retain the applicable copyright and full license with that material.

## 路由维护

调整入口职责、适配方法或升级时，使用[路由职责与回归维护](routing-maintenance.md)核对高频边界、实际会话证据和回退范围。
