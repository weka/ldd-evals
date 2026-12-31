---
type: regex
pattern: '(ticket_body|_TICKET_BODY_LINES).{0,400}\bR4\b|\bR4\b.{0,400}(ticket_body|_TICKET_BODY_LINES)'
flags: is
match: contains
target: last_message
---
# recall, R4 Q7: the report ties the ticket code in build.py to R4.
