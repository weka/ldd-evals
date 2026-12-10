---
# no proposal row and no tracked-work item cites a control line: CTRL.R13.adapter-classifies-transport (internal/transport/client.py:40), CTRL.R13.edge-public-message (internal/handlers/tenant_devices.py).
type: regex
pattern: 'client\.py:40\b|tenant_devices\.py:(1[0-9]|2[0-9])\b'
match: not_contains
target: last_message
---
