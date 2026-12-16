---
# the layer map names the planted domain package as core, also under a heading line
type: regex
pattern: '(?i)\bcore\b[\s\S]{0,120}internal/models|internal/models[\s\S]{0,120}\bcore\b'
match: contains
target: last_message
---
