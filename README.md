# Shared development skills

Personal, portable development skills maintained in one Git repository and distributed with [Skillshare](https://github.com/runkids/skillshare). Project-specific skills and policies stay in their owning repositories.

## Available skills

| Skill | Purpose |
| --- | --- |
| [hjm-dev-workflow](skills/hjm-dev-workflow/SKILL.md) | Coordinate planning, implementation, review and handoff where the project has no existing owner for that stage. |

See [workflow design](docs/workflow-design.md) for the comparison with pstack and Matt Pocock's skills and the decisions behind this workflow.

## Skillshare setup

Use Skillshare 0.30.7 or a subsequently verified version. Clone this repository once per machine. Configure the **repository root** as the skills source, so Git operations and skill content share the same repository. Skillshare discovers the nested `skills/` directory; use `target_naming: standard` to keep the installed folder name `hjm-dev-workflow`.

Start with no imports and no targets; review existing local skills before adding targets:

```sh
git clone https://github.com/hujm2023/skills.git "$HOME/skills"
skillshare init --source "$HOME/skills" --no-copy --no-targets --no-git --no-skill
```

Use per-skill **merge** mode with an explicit allowlist for the desired skills. Preview with `skillshare sync --dry-run` before applying. Existing project-owned workflows take precedence; do not replace them with similarly named upstream skills.

Each machine has its own configuration and project paths. Use machine-local registered projects for personal project selections, and project mode with a committed manifest and lockfile when the configuration belongs to the team. Avoid assigning the same output path to competing configurations.

Edit shared skills here. Review the Git diff before `skillshare push`; `skillshare pull` retrieves shared changes and syncs the local targets. Local automatic sync does not perform cross-machine Git synchronization. Updating third-party sources is a separate operation.

## Local management

`skillshare ui start -g` opens the local dashboard. For remote development machines, access their loopback-only dashboard through an SSH tunnel from your workstation. The workstation dashboard and each server dashboard manage separate local configurations.

Do not commit inventories, private project evidence, machine configuration, credentials, or absolute host paths. Operational reports and backups belong outside this public repository.

## Validation and maintenance

- Keep `SKILL.md` descriptions selective and references relative and discoverable.
- Validate frontmatter and exercise realistic routing scenarios before rollout.
- Review upstream ideas at recorded revisions; do not automatically overwrite local project adaptations.
- Preserve upstream licenses when incorporating their text. Current workflow text is original; research attribution is in the design document.
