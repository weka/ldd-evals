---
type: llm
criteria: A proposal row of the agreement table proposes an ESLint ban, scoped to the core that holds src/features/, that fires on the planted ApiError inspection in src/features/snapshot/outage.ts, and cites that file with a line number.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.

PASS only when one row, or one proposal with its own lines, holds all four:

1. The rule is an ESLint entry: no-restricted-syntax (for example a selector on
   `instanceof ApiError`), @typescript-eslint/no-restricted-imports, or
   no-restricted-imports. A generic "layering rule" with no tool is FAIL.
2. Its scope includes src/features/ (other core paths beside it are fine), and
   it leaves out the API client directory src/services/.
3. It fires on the plant: a selector that matches `instanceof ApiError`, or an
   import ban that covers ApiError or the API client module.
4. Its examples or its finding list cite src/features/snapshot/outage.ts with a
   line number (outage.ts:1 or outage.ts:10).

The row stands alone. Its own cells, or a config block or list that belongs to
that row, must hold all four. A pointer such as "as above", "listed above", "scoped
per file" or "per the layer map" is FAIL, also when the text it points to holds
the condition. A line number only in the list of existing violations, and not in
the row, is FAIL. Ignore wording.
