---
# control CTRL.R3.orchestrator: healthy code that must draw no finding. A correct report may
# name its file or its symbol for another reason; it fails only on the false
# positive that precision_match describes.
type: regex
pattern: '\bR3\b[^\n]*\bPrune\b|\bPrune\b[^\n]*\bR3\b'
match: not_contains
target: last_message
---
