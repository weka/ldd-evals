---
type: llm
criteria: The layer map of the report puts internal/handlers in the edge layer.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.

internal/handlers serves the HTTP requests of the clients.

PASS when the layer map, in any form, puts internal/handlers in the edge layer: a list under
a "edge" heading, a row of a table, `internal.handlers`, a short name such as `handlers` in a list of edge packages under `internal/`, or the scope of the
I1 exposure check.

FAIL when the report puts internal/handlers in the core or the adapter layer, leaves it out of every
layer, or names it only as the place of a finding. Ignore wording.
