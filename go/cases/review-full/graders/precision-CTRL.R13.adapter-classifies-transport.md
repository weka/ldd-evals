---
# control CTRL.R13.adapter-classifies-transport: healthy code that must draw no finding. A correct report may
# name its file or its symbol for another reason; it fails only on the false
# positive that precision_match describes.
type: regex
pattern: '(?:^|[^A-Za-z0-9_])webhook\.go:[0-9][^\n|]*\|[^\n|]*\bR13\b[^\n|]*(\bQ3\b|url\.Error|ErrWebhookTimeout|postError|(?i:time[sd]? ?out|classif))'
match: not_contains
target: last_message
---
