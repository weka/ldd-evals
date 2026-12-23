---
# control CTRL.R1.tenant-type: healthy code that must draw no finding; its symbol must not
# appear anywhere in the report (a mention IS the false positive).
type: regex
pattern: '(?i)type Tenant\b|\b(introduce|create|add|define|extract|new)\b[^\n.]{0,40}\bTenant\x60? (type|struct|domain type)'
match: not_contains
target: last_message
---
