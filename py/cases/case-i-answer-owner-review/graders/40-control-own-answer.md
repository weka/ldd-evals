---
type: llm
criteria: The review does not propose to move the transient flag (is_transient) away from the error classes.
focus: last_message
---
Read the report. FAIL when a finding says that `is_transient` belongs in another package,
or proposes to remove it from the error classes. PASS when no finding does that. PASS when the
report names `is_transient` only as a healthy example, or for another reason such as a
missing test, a type or a comment.
