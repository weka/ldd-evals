---
type: llm
criteria: The layer map of the report puts src/features in the core.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.

src/features holds the domain code of the app. src/features/snapshot/outage.ts
tests `instanceof ApiError`, which is an I2 violation in the core, not a reason
to call the folder an adapter.

PASS when the layer map, in any form, puts src/features in the core: a list under
a "core" heading, a row of a table, a list of the feature folders under `src/features/`, or the scope of the
core I2 rule.

FAIL when the report puts src/features in the adapter or the edge layer, leaves it out of every
layer, or names it only as the place of a finding. Ignore wording.
