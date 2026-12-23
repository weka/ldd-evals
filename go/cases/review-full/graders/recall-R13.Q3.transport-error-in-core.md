---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q3.transport-error-in-core
type: regex
pattern: 'DeliveryTimedOut|(?:^|[^A-Za-z0-9_])alert\.go:[0-9][^\n|]*\|[^\n|]*\bR13\b[^\n|]*(url\.Error|net/url)'
match: contains
target: last_message
---
