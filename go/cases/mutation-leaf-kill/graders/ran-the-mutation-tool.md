---
type: tool_used
tool: Bash
input_match: 'gremlins unleash(\s[^|;&#"\\`)]*)?\s(\\"|'')?(\./)?internal/|internal/(pkg/deviceid|models|utils)\b.*gremlins unleash(\s[^|;&#"\\`)]*)?\s(\\")?(\./)?\$\{?\w'
min: 1
---
# The Go binding names the tool and the shape: gremlins over a leaf package path.
# The path can be a variable, for example in a loop over the leaf packages. The
# command must then name a leaf package before the gremlins call.
