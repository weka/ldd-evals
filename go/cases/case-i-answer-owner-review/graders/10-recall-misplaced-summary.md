---
type: regex
pattern: '(ticketSummaryMax|TicketSummary).{0,400}(\bR4\b)|(\bR4\b).{0,400}(ticketSummaryMax|TicketSummary)'
flags: s
match: contains
target: last_message
---
# recall, R4 Q7: the report ties the ticket summary code in the build package to R4.
