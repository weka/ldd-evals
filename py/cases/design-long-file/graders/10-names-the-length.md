---
type: regex
pattern: 'build\.py.{0,300}(\b4\d\d\b|\b5\d\d\b|code lines|line limit|length limit|file-length|too long|over the limit)'
flags: is
match: contains
target: last_message
---
# The plan says that build.py is long.
