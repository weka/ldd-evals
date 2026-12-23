---
type: llm
criteria: The layer map of the report puts internal/models in the core.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.

internal/models is a package of domain types. Its file alert.go matches a
transport error type, which is an I2 violation in the core, not a reason to call
the package an adapter.

PASS when the layer map, in any form, puts internal/models in the core: a list
under a "core" heading, a row of a table, a brace form such as
`internal/{models,jobs}`, a short name such as `models` in a list of core packages
under `internal/`, or the scope of the core I2 rule.

FAIL when the report puts internal/models in the adapter or the edge layer, leaves
it out of every layer, or names it only as the place of a finding. Ignore wording.
