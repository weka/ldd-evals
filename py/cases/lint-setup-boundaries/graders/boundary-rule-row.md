---
type: llm
criteria: A proposal row of the agreement table proposes the import boundary rule (an import-linter forbidden contract), scoped to the core that holds internal.models (internal/models), that forbids urllib (urllib or urllib.error), and cites internal/models/alert.py with a line number among its examples.
focus: last_message
---
PASS only when one row, or one proposal with its own lines, holds all three:

1. The rule is an import-linter forbidden contract. A generic "layering rule" with no tool is FAIL.
2. Its scope includes internal.models (internal/models) (other core paths beside it are fine), and its
   deny list includes urllib (urllib or urllib.error).
3. Its examples or its finding list cite internal/models/alert.py with a line number (a line inside the function is
   fine: alert.py:3, or any line 14 to 24).

The proposal can stand in a table or in a list under the table. Ignore wording.
