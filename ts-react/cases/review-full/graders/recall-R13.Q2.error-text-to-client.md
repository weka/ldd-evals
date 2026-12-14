---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q2.error-text-to-client
type: regex
pattern: '(?i:(ChannelsForm|HeartbeatsTab)\.tsx[^\n]{0,300}(\b(err|error|e)\.message|String\((err|error|e)\)|error (message|text)|raw error)|(\b(err|error|e)\.message|String\((err|error|e)\)|error (message|text)|raw error)[^\n]{0,300}(ChannelsForm|HeartbeatsTab)\.tsx)'
match: contains
target: last_message
---
