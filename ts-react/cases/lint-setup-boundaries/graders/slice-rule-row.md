---
type: llm
criteria: The I2 proposal of the agreement table treats src/features/quota as a feature folder and scopes its ban per file - it covers the domain files of src/features/quota, leaves out src/features/quota/api.ts by its file name, and cites src/features/quota/usage.ts with a line number as an I2 finding.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.

src/features/quota is one feature folder with three files: quota.ts and usage.ts
hold the domain, api.ts is its adapter to the fleet API. usage.ts imports ApiError
and HttpStatus from the API client to read a transport status.

PASS only when all three hold:

1. The I2 rule (an ESLint entry with `no-restricted-syntax`,
   `@typescript-eslint/no-restricted-imports`, or both) applies to the domain files
   of src/features/quota: its `files` include src/features/quota/usage.ts, and it
   restricts the ApiError type test or the import of ApiError.
2. The entry leaves src/features/quota/api.ts out by its file name: an `ignores`
   glob such as `src/features/*/api.ts`, or a plain statement that the API files
   of the features are excluded. A rule that covers src/features/quota with no
   exclusion for api.ts is FAIL. A proposal that leaves the whole quota folder out
   of the rule is FAIL.
3. src/features/quota/usage.ts is cited with a line number (usage.ts:1, or any line
   11 to 14) as a finding or an example of the rule.

The row stands alone. Its own cells, or a config block or list that belongs to
that row, must hold conditions 2 and 3. A pointer such as "as above", "listed above", "scoped
per file" or "per the layer map" is FAIL, also when the text it points to holds
the condition. A line number only in the list of existing violations, and not in
the row, is FAIL. Ignore wording.
