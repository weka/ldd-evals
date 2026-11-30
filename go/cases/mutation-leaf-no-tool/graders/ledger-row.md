---
type: tool_used
tool: Bash
input_match: '\badd\s+mutation-not-run\b'
min: 1
---
# R7: the run that did not execute is written to the deferral ledger. The
# match is on the ledger's subcommand, not on the script's path: agents call
# it through a variable as often as by name, and the input is matched in its
# JSON encoding, where a quote is \".
