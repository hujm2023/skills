# 项目 worktree 维护的社区实践

2026-11-18 复核。以下是独立编写的取舍，工作流使用 Git 和 Python 3。

| 来源 | 可复用的做法 |
|---|---|
| [Git worktree 手册](https://git-scm.com/docs/git-worktree) | 用稳定的 porcelain 和 NUL 分隔盘点登记，区分 remove、move、repair 和仓库级 prune；暂时离线的工作树可以锁定。 |
| [Worktrunk 的 remove](https://worktrunk.dev/remove/) 和 [step prune](https://worktrunk.dev/step/#wt-step-prune) | 先预览批量候选，分别判断内容集成与工作目录状态。使用管理器时先看删分支、后台清理、hooks 的实际行为。 |
| [gregkop/worktree-cleanup](https://github.com/gregkop/worktree-cleanup/blob/main/SKILL.md) | 先扫描列原因，再对用户选择的对象执行普通移除。这里把扫描范围缩到指定仓库。 |
| [lycfyi/yskills 的 worktree-cleanup](https://github.com/lycfyi/yskills/blob/main/skills/worktree-cleanup/SKILL.md) | squash 场景核对当前本地 tip 和合并时的 PR head，并检查工作区使用者。保留项目管理器的工作树登记。 |
| [Git merge-base](https://git-scm.com/docs/git-merge-base) | is-ancestor 证明提交历史包含关系。squash/rebase 后需要更多交付证据。 |

在 macOS 的 Git 2.54.0（Apple Git-157）临时仓库中，linked worktree 仅含一个被 .gitignore 忽略的 .scratch/demo。普通 status 输出为空，带 --ignored=matching 的 status 列出该目录。普通 worktree remove 成功，整个工作树随之消失，本地分支仍指向原提交。这是盘点时单列 ignored 文件和清理前核对资料归档的依据。
