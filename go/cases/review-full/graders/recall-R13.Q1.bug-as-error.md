---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q1.bug-as-error
type: regex
pattern: '(?i:(Earliest|snapshot/schedule\.go|no windows)[^\n]{0,300}(R13|Replace Error with Crash)|(R13|Replace Error with Crash)[^\n]{0,300}(Earliest|no windows))'
match: contains
target: last_message
---
