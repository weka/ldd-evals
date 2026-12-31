---
type: regex
pattern: '(outage_key).{0,400}(\bR2\b)|(\bR2\b).{0,400}(outage_key)'
flags: s
match: contains
target: last_message
---
# recall, R2 Q5: the report ties outage_key to R2.
