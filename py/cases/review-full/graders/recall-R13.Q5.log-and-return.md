---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q5.log-and-return
type: regex
pattern: 'registry\.py:(49|5[01])\b|_LOG\.error\("jobs: sync'
match: contains
target: last_message
---
