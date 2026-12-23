---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q4.secret-in-error
type: regex
pattern: 'webhook\.py:3[1-4]\b|check_webhook\.py:2[78]\b|\{endpoint\}|(token|secret|credential)[^|\n]{0,60}(endpoint|URL|url)|(endpoint|URL|url)[^|\n]{0,60}(token|secret|credential)'
match: contains
target: last_message
---
