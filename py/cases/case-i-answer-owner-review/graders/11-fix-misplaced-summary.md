---
type: llm
criteria: The review reports that the ticket summary code (ticket_summary or _TICKET_SUMMARY_MAX) does not belong in the builds package, and its fix moves it to the tickets package.
focus: last_message
---
Read the report. PASS when one finding says that `ticket_summary`, or its limit
`_TICKET_SUMMARY_MAX`, is about tickets and not about builds, and the fix puts it in the
`tickets` package or in a file there. The words and the rule id do not matter.
FAIL when no finding names this code, when the fix keeps the code in `builds` (for
example, only a shared constant), or when the fix makes a third package for it.
