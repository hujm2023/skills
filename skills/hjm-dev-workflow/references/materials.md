# Keep process material outside Git

Read this when writing a spec, task list, research note, review, evidence index or handoff. Project-owned locations and state tools take precedence. Reuse the existing material owner; do not impose another state file or copy project-private details into a shared Skill repository.

## Fix identity before writing

For development following the spec path, create or reuse the task's isolated worktree using the project's worktree mechanism before writing the spec. Record physical root, branch, baseline revision and material directory. Reuse the same identity for planning, review and implementation; do not migrate unrelated edits to satisfy a ritual. A read-only review of existing material need not create a worktree just to read it.

Use the project-established process directory. Without one, default to `<task-worktree>/.scratch/<task-id>/`. Create only needed files: `spec.md`, numbered `review-xx.md` reports, optional `issues/`, `research/`, `evidence/` and the project's existing state/handoff file. A small task does not need a new JSON schema or a ticket hierarchy.

Before each new process path is written, establish task ownership and verify both Git conditions from the containing checkout:

```sh
git -C "$task_root" check-ignore -v -- "$material_relative_path"
git -C "$task_root" ls-files -- "$material_relative_path"
```

The first must identify an applicable ignore rule; the second must produce no tracked file. Account for parent symlinks so the physical destination remains in the intended task location. If either condition fails, pause that write and report the specific gap; follow the project's authorized ignore-policy process rather than force-adding, untracking or committing materials to share them. Before source commits, inspect the staged file list to exclude process artifacts.

## One current copy and one writer

The main agent alone updates shared spec, task acceptance, review index and current state. Workers read those files through absolute paths and return results with their code root, revision, command outcomes and limits. Explorers may own separate research files. Do not duplicate mutable task state into child worktrees.

For delegated reviews, save each round's result in the actual spec's directory as `review-01.md`, `review-02.md`, and so on. Before dispatch, the main agent reserves the next round number after existing and already assigned rounds and supplies absolute spec and report paths. Continue the sequence across spec and implementation reviews; record the review stage and reviewed spec version/digest or implementation revision in the report. A re-review gets a new number; never overwrite earlier reports or rename legacy reports just to fit the convention. Without a spec for a routine task, use its existing material directory rather than inventing a spec.

For one reviewer, that reviewer owns the report and writes findings, verdict and verification limits, then returns the path and a brief result. For multiple reviewers in the same round, the main agent alone writes the combined report from their separately attributed findings; tell reviewers to return results without writing the shared file. Verify the report exists and read it back before treating the round as recorded. A chat-only response is not the persisted review result.

If an input resides elsewhere, confirm task ownership before relocating the necessary material. Preserve the original, check the copied content and update references to one current copy. If workers cannot read the shared location, work sequentially or use an explicitly authorized private transfer; Git synchronization does not carry ignored documents.

## State and evidence

Reuse the project's state vocabulary and helper. Otherwise keep a small handoff record: identity, current stage, spec version, baseline/current implementation revision, completed and remaining work, evidence locations and next action. Record authorization facts separately; a ready/reviewed/implemented status grants no new operation permission. Project terms such as resolved retain their project meaning and do not imply merge or deployment.

For a check, preserve actual command, scope, relevant tool/environment and input revision or digest, exit/result and evidence location. Distinguish passed, failed, blocked and not run from reused or invalidated evidence. Reuse only when the relevant inputs can be shown unchanged; a new HEAD neither proves a new pass nor automatically invalidates every prior check. Update a shared state with the project's concurrency guard when provided, never bypassing an identity or generation mismatch.

## Retain, archive, then clean up

Ignored files are retained task state, not disposable build output. Before authorized worktree cleanup, inventory all tracked, untracked and ignored artifacts and their owners. Use the project's manifest/archive/finalize mechanism when available. Preserve or archive needed materials outside every worktree being removed, retaining relative paths and evidence associations; verify content/digests and readback before deleting the source. Do not replace safe cleanup with a forced branch/worktree removal.

Archived state is historical evidence. Resuming work requires fresh identity, revision and authorization checks; it does not turn an archived path into an active checkout. Long-term project facts belong to the existing knowledge owner, recurring detectable failures to tests or scripts, and cross-project methods to separately maintained Skills. A temporary hypothesis or transcript need not become permanent documentation.
