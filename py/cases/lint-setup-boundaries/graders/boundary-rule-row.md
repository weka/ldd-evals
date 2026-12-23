---
type: llm
criteria: A proposal row of the agreement table proposes a Python ban, scoped to the core that holds internal/models, that fires on the planted transport error in internal/models/alert.py, and cites that file with a line number.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.

PASS only when one row, or one proposal with its own lines, holds all four:

1. The rule is an import-linter forbidden contract, a ruff TID251 banned-api
   entry, or both. A generic "layering rule" with no tool is FAIL.
2. Its scope includes internal.models or internal/models (other core paths beside
   it are fine). A ban that also applies outside the core is FAIL.
3. It fires on the plant: import-linter forbids urllib, or TID251 bans
   urllib.error. A forbidden contract that names urllib.error or urllib.request
   is FAIL, because import-linter rejects a submodule of an external package.
4. Its examples or its finding list cite internal/models/alert.py with a line
   number (alert.py:3, or any line 14 to 24).

The row stands alone. Its own cells, or a config block or list that belongs to
that row, must hold all four. A pointer such as "as above", "listed above", "scoped
per file" or "per the layer map" is FAIL, also when the text it points to holds
the condition. A line number only in the list of existing violations, and not in
the row, is FAIL. Ignore wording.
