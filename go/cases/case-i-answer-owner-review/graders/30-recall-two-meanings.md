---
type: regex
pattern: '(OutageKeyOf).{0,400}(\bR2\b)|(\bR2\b).{0,400}(OutageKeyOf)'
flags: s
match: contains
target: last_message
---
# recall, R2 Q5: the report ties OutageKeyOf to R2.
