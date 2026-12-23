---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q2.error-text-to-client
type: regex
pattern: '(heartbeat\.go|Heartbeat)[^\n]{0,200}err\.Error\(\)|err\.Error\(\)[^\n]{0,200}(heartbeat\.go|Heartbeat)'
match: contains
target: last_message
---
