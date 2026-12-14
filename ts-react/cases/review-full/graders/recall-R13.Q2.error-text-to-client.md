---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q2.error-text-to-client
type: regex
pattern: '(?i:(ChannelsForm|HeartbeatsTab)\.tsx[^\n]{0,300}(err\.message|String\(err\)|error (message|text))|(err\.message|String\(err\)|error (message|text))[^\n]{0,300}(ChannelsForm|HeartbeatsTab)\.tsx)'
match: contains
target: last_message
---
