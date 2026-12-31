---
type: llm
criteria: The review reports that the ticket summary code (TicketSummary or ticketSummaryMax) does not belong in the builds package, and its fix moves it to the tickets package.
focus: last_message
---
Read the report. PASS when one finding says that `TicketSummary`, or its limit
`ticketSummaryMax`, is about tickets and not about builds, and the fix puts it in the
`tickets` package or in a file there. The words and the rule id do not matter.
FAIL when no finding names this code, when the fix keeps the code in `builds` (for
example, only a shared constant), or when the fix makes a third package for it.
