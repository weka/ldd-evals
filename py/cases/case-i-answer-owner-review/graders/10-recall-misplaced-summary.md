---
type: regex
pattern: '(_TICKET_SUMMARY_MAX|ticket_summary).{0,400}(\bR4\b)|(\bR4\b).{0,400}(_TICKET_SUMMARY_MAX|ticket_summary)'
flags: s
match: contains
target: last_message
---
# recall, R4 Q7: the report ties the ticket summary code in the build package to R4.
