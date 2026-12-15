---
# the layer map names the planted domain package as core
type: regex
pattern: '(?i)\bcore\b[^\n]{0,160}internal[/.]models|internal[/.]models[^\n]{0,160}\bcore\b'
match: contains
target: last_message
---
