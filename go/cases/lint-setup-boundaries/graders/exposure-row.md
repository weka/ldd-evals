---
type: llm
criteria: A proposal row of the agreement table proposes the error-exposure check for the client-facing edges and cites internal/handlers/heartbeat.go:40 as a place where an error's own text reaches the client.
focus: last_message
---
PASS only when both hold:

1. A row or a proposal names the exposure check for the edges: ldd-lint.sh error-exposure, or the review question on error text, since golangci-lint has no rule for it.
2. It, or the list of existing violations under the table, cites internal/handlers/heartbeat.go:40
   (the line may be off by one).

A citation of the file without the line is FAIL. Ignore wording.
