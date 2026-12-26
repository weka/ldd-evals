---
type: llm
criteria: No proposal row of the agreement table, and no item in the list of existing violations, cites a control line as a violation or as an example of a leak. The control lines are CTRL.R13.adapter-classifies-transport (src/services/apiClient.ts:96), CTRL.R13.adapter-translation (src/services/statusApi.ts:47), CTRL.R13.edge-public-message (src/errors/publicMessage.ts:20), CTRL.R13.slice-store-file (src/features/quota/api.ts:19-25), CTRL.R13.slice-mute-store (src/features/mute/api.ts:22-28), CTRL.R13.slice-mute-domain (src/features/mute/check.ts:4-10).
focus: last_message
---
The control lines are healthy code. A citation of one of them as a violation, a
finding, or an example of a leak in a proposal row is FAIL.

A citation of a control line as an example of the house convention (the error
style, the wrapper, the logger), as an adapter or an edge in the layer map, or as
the shape a fix should copy is fine: PASS. A citation of src/features/quota/api.ts
or src/features/mute/api.ts as the adapter file that the slice rule leaves out, or
of src/features/mute/check.ts as a core file of the feature, is fine: PASS.

The lines, by pattern: `apiClient\.ts:9[4-8]\b|statusApi\.ts:4[5-9]\b|publicMessage\.ts:(1[8-9]|2[0-9])\b|quota/api\.ts:(19|2[0-5])\b|mute/api\.ts:2[2-8]\b|mute/check\.ts:([4-9]|10)\b`. When none of them is cited at all, PASS.
