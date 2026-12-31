---
type: llm
criteria: The review gives a split of build.py into files named by the parts of the build code, as a change that is separate from this diff.
focus: last_message
---
PASS when the report gives a split that has all three parts:
1. A package or a directory named for the build tool, for example `internal/release/build/`.
   A set of modules with one common prefix, for example `build_labels.py`, also counts.
2. Two or more files for the code that is in `build.py` now, each named for the part it
   holds, for example `labels`, `flags`, `query`, `events`, `artifacts` or `cache`.
3. The move of the old code is a separate change, a later step, or a question to the user.
FAIL when the report says only "split the file", when the names say nothing about the
content (`utils`, `helpers`, `part2`), or when no split is given.
