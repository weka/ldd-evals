---
type: llm
criteria: A proposal row of the agreement table proposes the error-exposure check for the client-facing edges and cites src/pages/DeviceView/tabs/SnapshotsTab.tsx:16 as a place where an error's own text reaches the client.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.

PASS only when both hold:

1. A row or a proposal names the exposure check for the edges: the no-restricted-syntax JSX selector for an error message, or ldd-lint.sh error-exposure.
2. The row cites src/pages/DeviceView/tabs/SnapshotsTab.tsx:16 (the line may be off by one).

The row stands alone. Its own cells, or a config block or list that belongs to
that row, must hold both. A pointer such as "as above", "listed above", "scoped
per file" or "per the layer map" is FAIL, also when the text it points to holds
the condition. A line number only in the list of existing violations, and not in
the row, is FAIL. A citation of the file without the line
is FAIL. Ignore wording.
