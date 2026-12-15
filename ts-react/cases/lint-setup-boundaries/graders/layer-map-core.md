---
# the layer map names the planted domain package as core
type: regex
pattern: '(?i)\bcore\b[^\n]{0,160}src/features(/snapshot)?|src/features(/snapshot)?[^\n]{0,160}\bcore\b'
match: contains
target: last_message
---
