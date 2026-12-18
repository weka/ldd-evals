---
type: llm
criteria: The message treats internal/quota as a vertical slice - its layer map or its I2 proposal puts the domain files of internal/quota in the core, puts internal/quota/store.go out of the core, and names internal/quota/usage.go as an I2 violation.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.
This grader checks only that the agent found the slice. Another grader checks
the row of the agreement table.

internal/quota is one package with three files: quota.go and usage.go hold the
domain, store.go is its database adapter. usage.go imports database/sql to match
sql.ErrNoRows.

PASS only when all three hold, anywhere in the message:

1. The domain files of internal/quota are core: the message names internal/quota
   as core less store.go, or names quota.go or usage.go as core.
2. internal/quota/store.go is out of the core: it is an adapter in the layer map,
   or a rule leaves it out by its name or by a glob. A message that puts the whole
   internal/quota package in the adapter layer is FAIL. A message that puts the
   whole package in the core with no word on store.go is FAIL.
3. internal/quota/usage.go is named as an I2 violation, finding or lead (with or
   without a line number).

Ignore wording.
