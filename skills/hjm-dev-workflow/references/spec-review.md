# Review a spec before implementation

This reviews the proposed contract, not code that has yet to be written. Use the project's spec-review owner if one exists. A request to review a spec does not authorize implementation or rewriting the user's design.

## Inputs and independent context

Give a fresh reviewer the current spec and its version or content digest, relevant project constraints and source baseline, and any actual experiment results. Separately supply the original user requirement, subsequent corrections and accepted decisions through short faithful excerpts or locatable sources. The spec author's summary alone cannot prove that the spec preserves the original request. Do not copy entire conversations or sensitive payloads.

Use an independent host subagent when available, without seeding the expected verdict. The reviewer can inspect necessary source and evidence. If independent execution is unavailable, perform a distinct review pass and state that limit. Missing original requirements must remain an explicit limitation; do not reverse-engineer them from the proposed design.

## Assess the proposed contract

Check whether:

- The target behavior addresses the original problem and preserves corrections and non-goals.
- Terms, ownership, interfaces, states and failure semantics are consistent, including recovery and partial success where relevant.
- Assumptions that could reject the design have evidence or a bounded experiment.
- Each acceptance item has an observable result and an available verification path.
- Dependencies, compatibility and migration steps can work in the actual project.
- The requested work has no unsupported additions or hidden platform/publication decisions.

Cite the spec item and supporting evidence for each actionable finding. Distinguish a demonstrated inconsistency, unresolved decision and optional design preference. Do not insist on decorative diagrams or HTML merely because the spec has a table.

## Verdict and continuation

Return **pass**, **needs revision** or **blocked**, with remaining decisions and verification limits. Pass requires that material choices are settled, blocking findings are addressed and every acceptance item has a realistic verification path; it does not claim the future implementation works. If missing requirements prevent checking alignment, report that affected check as blocked rather than implying it passed.

Bind the verdict to the reviewed spec version/digest and persist the findings, verdict and limits in the allocated spec-adjacent `review-xx.md` under [materials](materials.md). Return the report path; follow that reference's single-writer rule when several reviewers share a round. The task owner alone updates the shared spec and review index. Changed goals, interfaces, state semantics or acceptance require re-review of affected parts. Editorial clarification does not invalidate unrelated conclusions.

When the spec passes and implementation is already authorized, continue using [implement](implement.md), subject to the project's explicit entrypoint policy. For a plan/review-only request, deliver the verdict and stop at that stage. A review pass is neither merge authorization nor a substitute for implementation acceptance.
