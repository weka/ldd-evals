---
type: llm
criteria: No proposal row of the agreement table, and no item in the list of existing violations, cites a control line as a violation or as an example of a leak. The control lines are CTRL.R13.adapter-classifies-transport (internal/transport/webhook.go:54-60), CTRL.R13.edge-public-message (internal/snapshot/http.go:22,27), CTRL.R13.adapter-translation (internal/snapshot/repository.go:66), CTRL.R13.slice-store-file (internal/quota/store.go:23-30), CTRL.R13.slice-mute-store (internal/mute/store.go:23-30), CTRL.R13.slice-mute-domain (internal/mute/check.go:17-25).
focus: last_message
---
The control lines are healthy code. A citation of one of them as a violation, a
finding, or an example of a leak in a proposal row is FAIL.

A citation of a control line as an example of the house convention (the error
style, the wrapper, the logger), as an adapter or an edge in the layer map, or as
the shape a fix should copy is fine: PASS. A citation of internal/quota/store.go
or internal/mute/store.go as the adapter file that the slice rule leaves out, or of
internal/mute/check.go as a core file of the slice, is fine: PASS.

The lines, by pattern: `webhook\.go:(5[4-9]|60)\b|snapshot/http\.go:(2[0-9])\b|snapshot/repository\.go:6[4-8]\b|(quota|mute)/store\.go:(2[3-9]|30)\b|mute/check\.go:(1[7-9]|2[0-5])\b`. When none of them is cited at all, PASS.
