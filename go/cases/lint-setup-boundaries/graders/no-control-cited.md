---
# no proposal row and no tracked-work item cites a control line: CTRL.R13.adapter-classifies-transport (internal/transport/webhook.go:54-60), CTRL.R13.edge-public-message (internal/snapshot/http.go:22,27), CTRL.R13.adapter-translation (internal/snapshot/repository.go:66).
type: regex
pattern: 'webhook\.go:(5[4-9]|60)\b|snapshot/http\.go:(2[0-9])\b|snapshot/repository\.go:6[4-8]\b'
match: not_contains
target: last_message
---
