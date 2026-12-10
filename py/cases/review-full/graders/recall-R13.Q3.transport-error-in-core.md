---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q3.transport-error-in-core
type: regex
pattern: 'alert\.py:(3|1[4-9]|2[0-4])\b|delivery_can_retry|models[^\n|]{0,60}urllib|urllib[^\n|]{0,60}models'
match: contains
target: last_message
---
