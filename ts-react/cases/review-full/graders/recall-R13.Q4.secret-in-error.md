---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q4.secret-in-error
type: regex
pattern: '(?i:notify\.ts[^\n]*(secret|token|credential|redact)|(secret|token|credential|redact)[^\n]*notify\.ts)'
match: contains
target: last_message
---
