---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q3.slice-domain-reads-driver
type: regex
pattern: '(?i:(usage\.py|can_send)[^\n]{0,300}(sqlite3|OperationalError|QuotaUnavailable)|(sqlite3|OperationalError)[^\n]{0,300}(usage\.py|can_send))'
match: contains
target: last_message
---
