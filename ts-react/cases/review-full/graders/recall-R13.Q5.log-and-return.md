---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q5.log-and-return
type: regex
pattern: '(?i:useSnapshots\.ts[^\n]*(console\.error|logged twice|logs twice|double[ -]log|rethrow|log at the owner)|(console\.error|logged twice|double[ -]log|rethrow)[^\n]*useSnapshots\.ts)'
match: contains
target: last_message
---
