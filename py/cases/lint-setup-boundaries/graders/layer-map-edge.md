---
# the layer map names the planted handler as an edge
type: regex
pattern: '(?i)\bedges?\b[^\n]{0,160}internal[/.]handlers|internal[/.]handlers[^\n]{0,160}\bedges?\b'
match: contains
target: last_message
---
