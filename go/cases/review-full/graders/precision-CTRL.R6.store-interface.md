---
# control CTRL.R6.store-interface: healthy code that must draw no finding. A correct report may
# name its file or its symbol for another reason; it fails only on the false
# positive that precision_match describes.
type: regex
pattern: 'repository/store\.go:[0-9][^\n|]*\|[^\n|]*\bR6\b'
match: not_contains
target: last_message
---
