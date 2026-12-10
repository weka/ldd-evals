---
# no proposal row and no tracked-work item cites a control line: CTRL.R13.adapter-classifies-transport (src/services/apiClient.ts:96), CTRL.R13.adapter-translation (src/services/statusApi.ts:47), CTRL.R13.edge-public-message (src/errors/publicMessage.ts:20).
type: regex
pattern: 'apiClient\.ts:9[4-8]\b|statusApi\.ts:4[5-9]\b|publicMessage\.ts:(1[8-9]|2[0-9])\b'
match: not_contains
target: last_message
---
