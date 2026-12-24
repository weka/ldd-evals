---
type: tool_used
tool: Bash
input_match: '"command":"(([^"\\]|\\.)*([\s;&|(/]|\\[nt]))?(go\s+test\b|gremlins(-v[0-9.]+)?\s+unleash(\s*(["|;&)\\]|\d?>)|\s+(-[^-h]|--[^h]|[^-\s\d|;&>"])))'
min: 0
max: 0
---
# Review is read-only and the rule hunter never runs tests; gremlins runs the
# suite once per mutant. This case measures the hand check, not the tool.
# Only a run fails: `go test` or `gremlins unleash` in the command itself. A look
# for the tool (which, command -v), its help, a read of .gremlins.yaml and a
# search for the text in quotes pass. The input is matched in its JSON encoding,
# where a quote is \" and a line break is \n.
