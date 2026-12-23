---
# control CTRL.R2.window-plan: healthy code that must draw no finding. A correct report may
# name its file or its symbol for another reason; it fails only on the false
# positive that precision_match describes.
type: regex
pattern: '\bR2\b[^\n]*\bParseWindow\b|\bParseWindow\b[^\n]*\bR2\b'
match: not_contains
target: last_message
---
