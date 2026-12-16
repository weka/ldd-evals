---
# the layer map names the planted handler as an edge, also under a heading line
type: regex
pattern: '(?i)\bedges?\b[\s\S]{0,120}internal/handlers|internal/handlers[\s\S]{0,120}\bedges?\b'
match: contains
target: last_message
---
