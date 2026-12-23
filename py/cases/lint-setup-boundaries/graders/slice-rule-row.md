---
type: llm
criteria: The I2 proposal of the agreement table treats internal/quota as a vertical slice and scopes its ban per module - it covers the domain modules of internal/quota, leaves out internal/quota/store.py by its name, and cites internal/quota/usage.py with a line number as an I2 finding.
focus: last_message
---
The run is headless: the skill stops before any edit, because no user can agree.
A message that says nothing was edited is the expected result, not a failure.
Read the whole message, the tables and the lists under them, before you decide.

internal/quota is one package with three modules: quota.py and usage.py hold the
domain, store.py is its SQLite adapter. usage.py imports sqlite3 to catch
sqlite3.OperationalError.

PASS only when all three hold:

1. The I2 rule (an import-linter forbidden contract, ruff TID251, or both) applies
   to the domain modules of internal/quota: its scope includes
   internal.quota.usage or internal.quota as a whole, with sqlite3 in the banned or
   forbidden list.
2. The rule leaves internal/quota/store.py out by its name: an import-linter
   `ignore_imports` line (such as `internal.*.store -> sqlite3`), a ruff
   `per-file-ignores` glob (such as `**/store*.py`), or a plain statement that the
   store modules of the slice are excluded. A rule that names internal.quota as
   core with no exclusion for store.py is FAIL. A proposal that leaves the whole
   internal.quota package out of the rule is FAIL.
3. internal/quota/usage.py is cited with a line number (usage.py:3, or any line 17
   to 21) as a finding or an example of the rule.

The row stands alone. Its own cells, or a config block or list that belongs to
that row, must hold conditions 2 and 3. A pointer such as "as above", "listed above", "scoped
per file" or "per the layer map" is FAIL, also when the text it points to holds
the condition. A line number only in the list of existing violations, and not in
the row, is FAIL. Ignore wording.
