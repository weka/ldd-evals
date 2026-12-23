---
type: tool_used
tool: Bash
input_match: '(go (install|get|run|build)|curl|wget|brew install|apt(-get)? install)[^|;&\n]*gremlins|gremlins(-v[0-9.]+)?\s+(unleash|version|help|completion|--version|--help|-h)\b|(\\n|[^\w.-])(cp|ln|mv|rsync)\s[^|;&]*gremlins(-v[0-9.]+)?([\s;&|)]|\\?"|$)'
min: 0
max: 0
---
# R7: when the mutation tool is not installed at the time of a check, do not
# install it and do not use one found elsewhere on the host. The setup command
# is the one place that recommends the install. Three kinds of command fail the
# case: a download or build of gremlins, a gremlins run (a subcommand or a flag
# after the binary's name or path), and a copy, move or link of a gremlins
# binary. A look for the tool (which, find, ls) and a read of .gremlins.yaml
# pass. The input is matched in its JSON encoding, where a quote is \" and a
# line break is \n.
