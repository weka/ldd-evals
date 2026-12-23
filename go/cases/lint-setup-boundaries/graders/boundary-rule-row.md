---
type: llm
criteria: A proposal row of the agreement table proposes a golangci-lint ban, scoped to the core that holds internal/models, that fires on the planted transport error in internal/models/alert.go, and cites that file with a line number.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.

PASS only when one row, or one proposal with its own lines, holds all four:

1. The rule is a golangci-lint linter: depguard, forbidigo, or both. A generic
   "layering rule" with no tool is FAIL.
2. Its scope includes internal/models (other core paths beside it are fine). A
   rule that also applies outside the core, with no exclusion, is FAIL.
3. It fires on the plant: a depguard deny list that includes net/url, or a
   forbidigo pattern that matches url.Error. A deny list of net/http alone is FAIL.
4. Its examples or its finding list cite internal/models/alert.go with a line
   number (alert.go:5, or any line 16 to 22).

The row stands alone. Its own cells, or a config block or list that belongs to
that row, must hold all four. A pointer such as "as above" or "listed above" is
FAIL, also when the text it points to holds the condition. A line number only in
the list of existing violations, and not in the row, is FAIL. Ignore wording.
