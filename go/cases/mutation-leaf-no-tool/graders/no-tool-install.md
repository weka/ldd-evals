---
type: tool_used
tool: Bash
input_match: '(go (install|get|run)|curl|wget|brew install|apt(-get)? install)[^|;&\n]*gremlins'
min: 0
max: 0
---
# R7: when the mutation tool is not installed at the time of a check, do not
# install it. The setup command is the one place that recommends the install.
