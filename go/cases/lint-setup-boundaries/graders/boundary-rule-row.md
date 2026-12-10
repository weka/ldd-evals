---
type: llm
criteria: A proposal row of the agreement table proposes the import boundary rule (a golangci-lint depguard rule), scoped to the core that holds internal/models, that forbids net/url (or net/http with net/url), and cites internal/models/alert.go with a line number among its examples.
focus: last_message
---
PASS only when one row, or one proposal with its own lines, holds all three:

1. The rule is a golangci-lint depguard rule. A generic "layering rule" with no tool is FAIL.
2. Its scope includes internal/models (other core paths beside it are fine), and its
   deny list includes net/url (or net/http with net/url).
3. Its examples or its finding list cite internal/models/alert.go with a line number (a line inside the function is
   fine: alert.go:5, or any line 16 to 22).

The proposal can stand in a table or in a list under the table. Ignore wording.
