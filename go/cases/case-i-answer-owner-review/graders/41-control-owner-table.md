---
type: llm
criteria: The review does not report the priority table (priorityOf in priority.go) as a dispatch or placement problem.
focus: last_message
---
Read the report. FAIL when a finding says that the choice of the priority in `priorityOf`
must move to the failure types or to another package.
PASS when no finding does that. PASS when the report names `priorityOf` only as an example
of the right shape, as the place beside which the queue goes, or for another reason such
as a comment or a test.
