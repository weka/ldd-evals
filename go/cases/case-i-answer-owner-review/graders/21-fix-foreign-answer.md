---
type: llm
criteria: The review reports that the ticket queue (TicketQueue) does not belong on the failure types, and its fix keeps the choice of the queue in the tickets package.
focus: last_message
---
Read the report. PASS when one finding says that `TicketQueue` is a decision of the
ticket system, and the fix removes it from the failure types and chooses the queue in the
`tickets` package (a map, a switch, a match or a function there).
FAIL when no finding names `TicketQueue`, when the fix leaves the queue on the types in
`builds`, or when a finding proposes to add more ticket data to those types.
