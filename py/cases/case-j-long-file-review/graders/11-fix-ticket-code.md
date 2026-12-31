---
type: llm
criteria: The review reports that ticket_body does not belong in build.py, and its fix moves it to the ticket module.
focus: last_message
---
Read the report. PASS when one finding says that `ticket_body`, or its limit
`_TICKET_BODY_LINES`, is about tickets and not about the build tool, and the fix puts it in
`ticket.py` or in a new file that is named for tickets. FAIL when no finding names this
code, or when the fix keeps it in `build.py` or in a file of the build package.
