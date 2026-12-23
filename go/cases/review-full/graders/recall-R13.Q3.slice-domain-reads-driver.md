---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q3.slice-domain-reads-driver
type: regex
pattern: '(?i:(usage\.go|CanSend)[^\n]{0,300}(ErrNoRows|ErrNotFound|database/sql)|(ErrNoRows|database/sql)[^\n]{0,300}(usage\.go|CanSend))'
match: contains
target: last_message
---
