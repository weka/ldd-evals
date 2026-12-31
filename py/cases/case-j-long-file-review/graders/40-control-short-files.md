---
type: llm
criteria: The review does not propose to split ticket.py or nightly.py.
focus: last_message
---
`ticket.py` and `nightly.py` are short. FAIL when a finding splits one of them or makes a
package from one of them. PASS in all other cases.
