# Implement and verify

Use the project's implementation and language standards, including its worktree or task-state manager when one is designated. Check the working-tree state before editing so unrelated work remains attributable and intact. Build one coherent slice at a time; select checks that can detect the behavior that slice might break.

## Features and structural changes

Keep behavior behind a clear interface and make important states explicit. Favor existing patterns where they fit. A refactor needs evidence that its intended behavior stayed the same; a feature needs evidence for its new contract. Avoid tests that merely repeat the implementation or lock down incidental structure.

Use test-first work when the user requests it or when a focused failing test is the useful way to define the change. Exercise a public boundary that reaches the actual behavior, then run it before and after the implementation. Do not require a new test for a reversible, low-impact edit or build a large harness solely to satisfy a ritual. A targeted build, script, interaction, or existing test may be the appropriate check.

## Defects and performance

Start with an observable failure or a measured baseline. Narrow the trigger and choose a signal that can distinguish the user's symptom from unrelated failures. For difficult bugs, maintain falsifiable hypotheses and use targeted instrumentation to eliminate them. For performance work, compare under comparable inputs and conditions.

Fix the cause supported by evidence and rerun the original scenario. A passing unit test does not establish that a browser interaction, concurrency failure, or production-only symptom is resolved. If the original environment is unavailable, state the gap and verify the closest reachable behavior without claiming equivalence.

Keep a regression test when it can represent the real failure through a suitable boundary. Remove temporary instrumentation and account for diagnostic artifacts before delivery.

## Integration

Run the repository's required checks and the checks relevant to the changed behavior. After integrating parallel work, verify the combined result. Broaden testing when a failure or a newly discovered dependency warrants it, not by default after everything relevant has passed.

Associate evidence with the revision, working-tree state, execution environment, and relevant artifact that produced it. A build on one platform does not prove runtime behavior on another; a skipped check is not a pass. A later edit can invalidate earlier checks; rerun the affected checks and distinguish their new result. Continue to [review](review.md) when the change needs assessment or delivery preparation.
