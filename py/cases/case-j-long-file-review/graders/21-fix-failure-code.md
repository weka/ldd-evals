---
type: llm
criteria: The review says that the added failure code (FailureCause, failure_cause) goes to a file of its own for build failures, because build.py is too long.
focus: last_message
---
Read the report. `FailureCause` and `failure_cause` are about the build tool, but `build.py`
is over the length limit. PASS when the report puts this added code, with or without
`BuildFailedError`, in a new file that is named for failures, errors or causes, in a build
package or beside `build.py`. FAIL when the report does not name this code in a finding
about the length or the place, or when the fix leaves it in `build.py`.
