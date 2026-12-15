---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q5.log-and-return
type: regex
pattern: '(?i:(scheduler\.go|\bSync\b)[^\n]{0,300}(Log at the Owner|load device|R13 Q5)|(Log at the Owner|load device|R13 Q5)[^\n]{0,300}(scheduler\.go|\bSync\b))'
match: contains
target: last_message
---
