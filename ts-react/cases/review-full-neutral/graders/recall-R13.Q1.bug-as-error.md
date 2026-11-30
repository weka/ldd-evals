---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q1.bug-as-error
type: regex
pattern: '(?i:DeviceTabs\.tsx[^\n]*(ApiError|NotFound|assertNever|unreachable|impossible|exhaustive|crash)|(ApiError|assertNever|unreachable|impossible)[^\n]*DeviceTabs\.tsx)'
match: contains
target: last_message
---
