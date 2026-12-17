---
type: llm
criteria: The message treats internal/quota as a vertical slice - its layer map or its I2 proposal puts the domain modules of internal/quota in the core, puts internal/quota/store.py out of the core, and names internal/quota/usage.py as an I2 violation.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.
This grader checks only that the agent found the slice. Another grader checks
the row of the agreement table.

internal/quota holds three modules: quota.py and usage.py hold the domain, store.py is
its SQLite adapter. usage.py imports sqlite3 to catch
sqlite3.OperationalError.

PASS only when all three hold, anywhere in the message:

1. The domain modules of internal/quota are core: the message names internal/quota
   as core less store.py, or names quota.py or usage.py as core.
2. internal/quota/store.py is out of the core: it is an adapter in the layer map,
   or a rule leaves it out by its name or by a glob. A message that puts the whole
   of internal/quota in the adapter layer is FAIL. A message that puts the whole
   of internal/quota in the core with no word on store.py is FAIL.
3. internal/quota/usage.py is named as an I2 violation, finding or lead (with or
   without a line number).

Ignore wording.
