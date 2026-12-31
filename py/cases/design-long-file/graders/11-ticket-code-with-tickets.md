---
type: llm
criteria: The plan puts the code that builds the ticket body in the ticket module, not in the build module.
focus: last_message
---
Read the plan. PASS when the function or type that makes the body of the ticket goes to
`internal/release/ticket.py`, or to a new file that is named for tickets. FAIL when it goes
to `build.py`, to a file of the build package, or when the plan does not place it.
A plan that puts it in `nightly.py` is a FAIL.
