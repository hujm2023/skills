# Preserve work across sessions

Write a handoff only when transfer, pause, or resumption needs persistent state. Use the project's established destination, or the location the user requests. Keep private environment details out of a shared workflow source repository.

Include the facts the next worker cannot safely infer:

- The original objective, current scope, accepted decisions, and any explicit stop condition.
- The repository or worktree, branch, current revision, and relevant uncommitted work; identify unrelated user changes.
- What is complete, what remains, and the next actionable step.
- Verification already run, the state it covered, and any failing or unavailable checks.
- Relevant local processes or temporary artifacts, with their purpose and ownership.
- Existing authorization and unresolved decisions, without turning prior approval into broader permission.

Link the authoritative specification and artifacts instead of duplicating them. Exclude secrets and unnecessary transcripts. A handoff is a current-state record, not a chronological activity log.

When resuming, reread current repository instructions and confirm that the revision, working tree, and any process or remote status still match. Reuse valid evidence; refresh stale facts before dependent actions. Continue the outstanding task rather than restarting completed planning or asking for decisions already settled.
