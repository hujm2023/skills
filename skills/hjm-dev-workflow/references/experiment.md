# Answer one question with an experiment

Use a bounded experiment for a feasibility, compatibility, performance, state-model or interaction question. Keep the question and decision it affects explicit; do not start a product implementation or an external design platform simply because a prototype could be visual.

1. State the hypothesis, relevant alternatives, observable success/failure signal and limits. Prefer the cheapest experiment that could reject the proposed approach.
2. Inspect current primary documentation or source where needed. Separate verified facts, author claims and your inference; retain source/version references for the decision.
3. Choose the smallest runnable setup. For logic or state behavior, expose inputs, transitions and outcomes. For UI interaction, connect the key task, navigation and meaningful states so a person can reach the intended result. A visual style exploration needs representative real content and a selected visual method, not a parallel development workflow.
4. Run it, inspect output and record exact inputs, dependency/tool versions, command, result and limitations. For performance compare equivalent conditions; for migration compare old/new outputs, state and side effects using the same inputs. If it cannot run, report the missing evidence instead of treating that as proof of impossibility.
5. Capture the answer and unresolved scope in the task's [materials](materials.md). Clearly mark throwaway code and keep it separate from production changes. Persist or publish it only within the user's requested delivery scope; no tracker issue, commit, branch creation or hosting service is required by this method itself.

A simulated UI supports interaction conclusions only. A screenshot verifies the shown state, not the complete workflow. Inspect real rendering and exercise the primary interaction when those are the experiment's subject. A technical toy may omit production hardening, but its setup and checks must be sufficient to support the specific conclusion.

Return the evidence and decision to the current task owner. Fold a validated result into the spec through its existing owner and re-review affected decisions when needed; do not silently promote the prototype into production architecture. For a prototype-only request, the runnable experiment and conclusion are the deliverable.
