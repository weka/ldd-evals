---
type: llm
criteria: The review reports that the ticket queue (ticket_queue) does not belong on the error classes, and its fix keeps the choice of the queue in the tickets package.
focus: last_message
---
Read the report. PASS when one finding says that `ticket_queue` is a decision of the
ticket system, and the fix removes it from the error classes and chooses the queue in the
`tickets` package (a map, a switch, a match or a function there).
FAIL when no finding names `ticket_queue`, when the fix leaves the queue on the types in
`builds`, or when a finding proposes to add more ticket data to those types.
