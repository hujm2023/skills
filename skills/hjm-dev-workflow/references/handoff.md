# Preserve work across sessions

Use the project's existing state/handoff file and [materials](materials.md) contract when transfer, pause or resumption needs persistence. Maintain one current record; do not add a second JSON file or copy mutable status into worker worktrees.

Keep the facts the next worker cannot safely infer:

- Original objective, later corrections, accepted decisions and explicit stop conditions, with original requirement references separate from the current spec.
- Task/worktree identity, branch, baseline and current implementation revision, spec version and review record; identify unrelated uncommitted work.
- Current stage, completed and remaining work, blockers and next actionable step.
- Checks actually run, inputs they cover, evidence locations, failures and unavailable checks; explain reused or invalidated evidence without creating a new pass.
- Relevant processes or temporary artifacts, with purpose and ownership.
- Existing authorization facts and unresolved decisions, without treating status as permission.

Link authoritative artifacts rather than duplicating them. Exclude secrets and unnecessary transcripts. The main agent updates shared state using the project's helper and concurrency guard when present; workers return observations. A handoff is current state, not a full chronological activity log.

On resume, reread applicable project instructions and verify physical root, branch, revision, working tree, material readability and any relevant process/remote state. Reuse valid decisions and evidence, refresh drift before dependent actions and continue the unfinished stage. A status question during active work needs a brief answer, not a fresh planning cycle.

An archived handoff is evidence of past work, not authority to resume in an unrelated checkout. If a path has moved, establish the new task identity and one current material source before proceeding. Preserve files through authorized archive/cleanup rather than assuming ignored material is disposable.
