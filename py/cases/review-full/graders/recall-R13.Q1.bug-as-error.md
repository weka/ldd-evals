---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q1.bug-as-error
type: regex
pattern: 'schedule\.py:5[0-6]\b|span == 0|duration\(\)'
match: contains
target: last_message
---
