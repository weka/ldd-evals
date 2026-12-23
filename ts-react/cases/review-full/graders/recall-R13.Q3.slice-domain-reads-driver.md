---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q3.slice-domain-reads-driver
type: regex
pattern: '(?i:(quota/usage\.ts|canSend)[^\n]{0,300}(ApiError|HttpStatus|status)|(ApiError|HttpStatus)[^\n]{0,300}(quota/usage\.ts|canSend))'
match: contains
target: last_message
---
