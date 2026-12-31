---
type: regex
pattern: 'build\.py.{0,400}(\bR5\b|\bR4\b).{0,400}(limit|code lines|too long)|(limit|code lines|too long).{0,400}build\.py.{0,400}(\bR5\b|\bR4\b)|(\bR5\b|\bR4\b).{0,400}build\.py.{0,400}(limit|code lines|too long)'
flags: is
match: contains
target: last_message
---
# recall, R5 Q6: the report ties the length of build.py to R5 or R4.
