---
type: llm
criteria: The plan puts the code that finds the cause of a failed build in a file of its own for build failures, not in the long build.py.
focus: last_message
---
Read the plan. The new code that finds the cause of a failed build is about the build tool.
PASS when the plan puts it in a new file that is named for failures, errors or causes, in a
build package or beside `build.py` (for example `build/errors.py` or `build_failure.py`).
FAIL when the plan adds it to `internal/release/build.py`, to the `__init__.py` that holds
the old code, or to a file with a name that is not about failures.
