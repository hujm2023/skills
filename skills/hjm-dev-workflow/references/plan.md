# Plan a bounded change

Establish the intended behavior and the smallest useful acceptance signal. Reuse decisions already made in the conversation, issue, or project specification. Resolve facts by inspecting source and running focused experiments; reserve questions for product choices, missing constraints, or consequences the available evidence cannot settle.

For a small change, a short description of behavior and verification is enough. For a larger one, identify:

- The behavior to add or change, and the observable outcome that would satisfy it.
- The relevant current behavior and the interfaces that constrain the change.
- Dependencies between implementation slices and where integration will be checked.
- Material uncertainty and the cheapest experiment that could resolve it.

When state or ownership is central, sketch the data and its transitions before distributing code work. Prefer the project's existing vocabulary and public interfaces. Compare structurally different designs only when the choice has meaningful consequences; avoid generating alternatives merely to fill a template.

Use a prototype to answer a named question. Keep its status and conclusion explicit so exploratory code does not quietly become production architecture.

Record durable domain decisions through the project's existing document owner. A glossary entry describes a domain concept; it should not become a scratch specification. An ADR earns its place when the decision has real alternatives, lasting consequences, and a rationale future maintainers would otherwise miss.

Proceed within the established authorization once the change is clear. If the user requested a plan only or an explicit checkpoint, deliver that result and stop before implementation. Do not manufacture a new checkpoint for every module or test boundary.
