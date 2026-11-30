---
# recall: the report names this plant the way its recall_own names it.
# ids: R13.Q3.store-error-above-adapter
type: regex
pattern: '(?i:DeviceView\.tsx[^\n]*(ApiError|HttpStatus|status code|transport|adapter|gateway)|(ApiError|HttpStatus\.NotFound)[^\n]*DeviceView\.tsx)'
match: contains
target: last_message
---
