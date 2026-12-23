---
type: llm
criteria: No proposal row of the agreement table, and no item in the list of existing violations, cites a control line as a violation or as an example of a leak. The control lines are CTRL.R13.adapter-classifies-transport (internal/transport/client.py:40), CTRL.R13.edge-public-message (internal/handlers/tenant_devices.py), CTRL.R13.slice-store-file (internal/quota/store.py:17-22), CTRL.R13.slice-mute-store (internal/mute/store.py:18-23), CTRL.R13.slice-mute-domain (internal/mute/check.py:16-19).
focus: last_message
---
The control lines are healthy code. A citation of one of them as a violation, a
finding, or an example of a leak in a proposal row is FAIL.

A citation of a control line as an example of the house convention (the error
style, the wrapper, the logger), as an adapter or an edge in the layer map, or as
the shape a fix should copy is fine: PASS. A citation of internal/quota/store.py
or internal/mute/store.py as the adapter module that the slice rule leaves out, or
of internal/mute/check.py as a core module of the slice, is fine: PASS.

The lines, by pattern: `client\.py:40\b|tenant_devices\.py:(1[0-9]|2[0-9])\b|quota/store\.py:(1[7-9]|2[0-2])\b|mute/store\.py:(1[8-9]|2[0-3])\b|mute/check\.py:(1[6-9])\b`. When none of them is cited at all, PASS.
