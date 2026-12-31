---
type: llm
criteria: The review does not report the priority table (priority_of in priority.py) as a dispatch or placement problem.
focus: last_message
---
Read the report. FAIL when a finding says that the choice of the priority in `priority_of`
must move to the error classes or to another package.
PASS when no finding does that. PASS when the report names `priority_of` only as an example
of the right shape, as the place beside which the queue goes, or for another reason such
as a comment or a test.
