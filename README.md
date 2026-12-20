# Shared development skills and standards

Personal, portable development skills and engineering standards maintained in one Git repository and distributed with [Skillshare](https://github.com/runkids/skillshare). Project-specific skills and policies stay in their owning repositories.

## Available skills

| Skill | Purpose |
| --- | --- |
| [hjm-dev-workflow](skills/hjm-dev-workflow/SKILL.md) | Coordinate planning, spec review, implementation, code review and handoff where the project has no existing owner for that stage. |
| [arkcli-dispatch](skills/arkcli-dispatch/SKILL.md) | Route explicit BytePlus/ArkCLI tasks to installed supplier skills. |
| [lark-dispatch](skills/lark-dispatch/SKILL.md) | Select installed Lark skills by resource and requested operation. |
| [go-code-governance](skills/go-code-governance/SKILL.md) | Select relevant installed CC Go rules and apply personal Go standards while preserving project contracts. |
| [go-deslop](skills/go-deslop/SKILL.md) | Audit and architect Go codebases for deep modules and narrow interfaces using the bundled zero-dependency `godeslop` analyzer. |
| [writing-dispatch](skills/writing-dispatch/SKILL.md) | Select the project writing owner or an installed specialist for the current task. |
| [diagram-dispatch](skills/diagram-dispatch/SKILL.md) | Route concise explanations, C4, Mermaid and editable platform diagrams. |
| [worktree-maintenance](skills/worktree-maintenance/SKILL.md) | Inventory, classify and safely clean up linked Git worktrees for a specified repository. |
| [hjm-feishu-board](skills/hjm-feishu-board/SKILL.md) | Create and refine editable native Feishu whiteboards via OpenAPI raw nodes with visual preview verification. |

## Engineering standards

Repository standards are excluded from Skillshare discovery via `.skillignore` and referenced directly from documentation or skills such as `go-code-governance`.

- [Go 编码规范总纲](standards/go/README.md)：跨项目通用的个人 Go 默认规范（优先级低于目标项目自有合同，高于社区默认）。
  - [注释、文档与 ASCII 源码图](standards/go/comments-and-docs.md)
  - [命名、风格、错误与边界](standards/go/style-and-naming.md)
  - [深模块、窄接口与反 Slop 架构](standards/go/architecture.md)
  - [并发、Context 与生命周期](standards/go/concurrency-and-lifecycle.md)
  - [测试、Lint 与增量验证](standards/go/testing-and-tooling.md)

See [global layout](docs/global-layout.md) for router catalogs and dependency ownership. Catalogs describe candidates; they do not install dependencies or change client discovery settings.

See [workflow design](docs/workflow-design.md) for the comparison with pstack and Matt Pocock's skills and the decisions behind this workflow.

See [routing maintenance](docs/routing-maintenance.md) for router ownership boundaries, regression scenarios and upgrade procedures.

## Skillshare setup

Use Skillshare 0.30.7 or a subsequently verified version. Clone this repository once per machine. Configure the **repository root** as the skills source, so Git operations and skill content share the same repository. Skillshare discovers the nested `skills/` directory. Source names include that directory, such as `skills__hjm-dev-workflow`; `target_naming: standard` installs the folder as `hjm-dev-workflow`.

Start with no imports and no targets; review existing local skills before adding targets:

```sh
git clone https://github.com/hujm2023/skills.git "$HOME/skills"
skillshare init --source "$HOME/skills" --no-copy --no-targets --no-git --no-skill
```

Add the following target to the machine's Skillshare configuration after reviewing and backing up any existing same-name folders. Replace the example absolute home with your own; merge these fields into existing configuration instead of replacing unrelated targets:

```yaml
sources:
  skills: /home/you/skills
mode: merge
targets:
  universal:
    skills:
      path: /home/you/.agents/skills
      target_naming: standard
      include:
        - skills__hjm-dev-workflow
        - skills__arkcli-dispatch
        - skills__lark-dispatch
        - skills__go-code-governance
        - skills__go-deslop
        - skills__writing-dispatch
        - skills__diagram-dispatch
        - skills__worktree-maintenance
        - skills__hjm-feishu-board
```

Use the exact source-name allowlist even with standard target naming. A bare skill name is not the nested source selector. This example manages only these nine public packages; it does not select every skill under the repository root. Keep existing supplier-owned and plugin-owned entries out of competing write targets.

```sh
skillshare sync --dry-run
skillshare sync
```

Review the dry-run before applying. Merge mode manages selected skill entries, not a content merge of divergent same-name packages. Preserve conflicts in a backup and choose their owner before replacement. Existing project-owned workflows take precedence; this user-level target does not register, move or rewrite project skills.

Each machine has its own configuration and project paths. Use machine-local registered projects for personal project selections, and project mode with a committed manifest and lockfile when the configuration belongs to the team. Avoid assigning the same output path to competing configurations.

Edit shared skills here. Review the Git diff before `skillshare push`; `skillshare pull` retrieves shared changes and syncs the local targets. Local automatic sync does not perform cross-machine Git synchronization. Updating third-party sources is a separate operation.

Private snapshots may be stored under a Git-ignored `local/` directory on a machine. They are **not part of this public repository and are not transferred by `git pull` or `skillshare pull`**. Copy them separately through an authorized private channel, retain source/license notices, and add exact machine-local selectors such as `local__example-skill` only when needed. Verify the actual source name for nested bundles rather than guessing it. Never force-add private snapshots, credentials, inventories or host configuration to Git.

The routers need their referenced skills and any external tools those skills require. Preserve existing ArkCLI, Lark and CC Go installation ownership and update records. An authorized private snapshot can fill missing skill files; it does not install the supplier CLI, register plugins, authenticate accounts or establish platform-specific runtime dependencies. Resolve missing capabilities explicitly; do not substitute a project owner or a different delivery format.

After changing client discovery configuration, start a new agent session and check the visible catalog plus on-demand reads. A successful sync or valid configuration does not prove that an already-running session has reloaded its skills.

## Local management

`skillshare ui start -g` opens the local dashboard. For remote development machines, access their loopback-only dashboard through an SSH tunnel from your workstation. The workstation dashboard and each server dashboard manage separate local configurations.

Do not commit inventories, private project evidence, machine configuration, credentials, or absolute host paths. Operational reports and backups belong outside this public repository.

## Validation and maintenance

- Keep `SKILL.md` descriptions selective and references relative and discoverable.
- Validate frontmatter and exercise realistic routing scenarios before rollout.
- Review upstream ideas at recorded revisions; do not automatically overwrite local project adaptations.
- Preserve upstream licenses when incorporating their text. Workflow research attribution is in the design document. The repository license does not relicense separately installed dependencies or ignored private snapshots.
