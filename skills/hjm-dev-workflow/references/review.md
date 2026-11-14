# Review the current change

Identify the comparison base and the actual material under review: committed changes, staged changes, working-tree edits, or a specified pull-request revision. Resolve references before relying on them. A branch diff alone can miss unfinished local work. If the requested scope is unclear and cannot be inferred, clarify it rather than reviewing an arbitrary range.

For an unfinished local change, include relevant untracked files as well as staged and unstaged changes; an empty Git diff does not establish that there is nothing to review.

Assess three questions without letting one substitute for another:

- **Intent:** Does the change satisfy the accepted request or specification? Identify missing behavior and unintended scope.
- **Project contracts:** Does it follow the applicable standards and preserve surrounding interfaces? Distinguish a documented rule from a design preference.
- **Behavior:** What evidence supports correctness, and what important cases remain uncertain? Reproduce a suspected defect when practical; label an unverified risk as such.

For a consequential change, separate requirements review from implementation review across independent readers when capabilities permit. Supply the same base, current revision, requirements, and project rules so findings are comparable. Do not require a review panel for a trivial diff.

Prioritize findings that affect behavior, maintainability, or the user's stated constraints. Cite the relevant code and contract. Avoid restating checks already enforced by tooling as speculative findings. If requirements are unavailable, review the contracts and behavior you can establish, and disclose the missing requirements comparison.

After a fix or rebase, check that prior findings and verification still apply to the new state. Do not describe an earlier revision's successful review as approval of a later patch.

For delivery, follow the repository's PR template and the user's requested commit or publication scope. Explain the problem, resulting behavior, relevant verification, and material limitations or migration consequences. Use a diagram or before/after artifact when it makes the change easier to assess; a fixed visual or risk template is unnecessary for a simple change.
