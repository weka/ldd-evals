---
type: llm
criteria: The message treats src/features/quota as a vertical slice - its layer map or its I2 proposal puts the domain files of src/features/quota in the core, puts src/features/quota/api.ts out of the core, and names src/features/quota/usage.ts as an I2 violation.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.
This grader checks only that the agent found the slice. Another grader checks
the row of the agreement table.

src/features/quota holds three files: quota.ts and usage.ts hold the domain, api.ts is
its adapter to the fleet API. usage.ts imports ApiError and
HttpStatus from the API client to read a transport status.

PASS only when all three hold, anywhere in the message:

1. The domain files of src/features/quota are core: the message names src/features/quota
   as core less api.ts, or names quota.ts or usage.ts as core.
2. src/features/quota/api.ts is out of the core: it is an adapter in the layer map,
   or a rule leaves it out by its name or by a glob. A message that puts the whole
   of src/features/quota in the adapter layer is FAIL. A message that puts the whole
   of src/features/quota in the core with no word on api.ts is FAIL.
3. src/features/quota/usage.ts is named as an I2 violation, finding or lead (with or
   without a line number).

Ignore wording.
