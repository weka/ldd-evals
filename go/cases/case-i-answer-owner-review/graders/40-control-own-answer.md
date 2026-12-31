---
type: llm
criteria: The review does not propose to move the transient flag (IsTransient) away from the failure types.
focus: last_message
---
Read the report. FAIL when a finding says that `IsTransient` belongs in another package,
or proposes to remove it from the failure types. PASS when no finding does that. PASS when the
report names `IsTransient` only as a healthy example, or for another reason such as a
missing test, a type or a comment.
