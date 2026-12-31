---
type: llm
criteria: The plan does not split ticket.py or nightly.py.
focus: last_message
---
`ticket.py` and `nightly.py` are short. FAIL when the plan splits one of them or makes a
package from one of them. PASS in all other cases, also when the plan adds code to them.
