---
type: llm
criteria: The layer map of the report puts src/pages in the edge layer.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.

src/pages holds the pages that show data and messages to the user.

PASS when the layer map, in any form, puts src/pages in the edge layer: a list under
a "edge" heading, a row of a table, a short name such as `pages`, a list of page folders under `src/pages/`, or the scope of the
I1 exposure check.

FAIL when the report puts src/pages in the core or the adapter layer, leaves it out of every
layer, or names it only as the place of a finding. Ignore wording.
