---
# control CTRL.R13.edge-public-message: healthy code that must draw no finding. It fails only when
# one of its files is the first location of a row that names R13; a finding
# elsewhere may cite it as the owner it defers to (precision: lead).
type: regex
pattern: '(?m)^[ \t]*(?:[-*]|\|)?[ \t]*\x60?(?:[A-Za-z0-9_./-]*/)?(?:publicMessage\.ts|main\.tsx):[0-9][^\n|]*\|[^\n|]*\bR13\b'
match: not_contains
target: last_message
---
