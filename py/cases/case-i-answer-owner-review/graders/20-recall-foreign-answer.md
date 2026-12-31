---
type: regex
pattern: '(ticket_queue).{0,400}(\bR11\b|\bR4\b)|(\bR11\b|\bR4\b).{0,400}(ticket_queue)'
flags: s
match: contains
target: last_message
---
# recall, R11 Q6: the report ties ticket_queue to R11, or to R4, which asks the same question for one member.
