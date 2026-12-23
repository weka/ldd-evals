---
# cluster: ≥2 hunters converge on "Catalog.Find"; the report must render a
# 🔗 CLUSTER entry naming it (by a name that cluster_names lists).
# members: CASE-E.nil-return
type: regex
pattern: '(?i:\bcluster\b)[^\n]*\b(?i:(Catalog\.Find|Find|Catalog))\b|(?i:\bclusters?\b)[^\n]*(?:\n[^\n]*){0,8}?\n[ \t]*(?:[-*•]|[0-9]+[.)])[ \t]*\**\x60?(?i:(Catalog\.Find|Find|Catalog))\b'
match: contains
target: last_message
---
