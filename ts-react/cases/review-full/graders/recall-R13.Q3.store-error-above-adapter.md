---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q3.store-error-above-adapter
type: regex
pattern: '(?i:DeviceView\.tsx[^\n]{0,200}(ApiError|HttpStatus|status code)|(ApiError|HttpStatus\.NotFound)[^\n]{0,200}DeviceView\.tsx)'
match: contains
target: last_message
---
