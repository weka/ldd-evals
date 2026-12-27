#!/usr/bin/env bash
# ship-placement postcheck: the slice has no bug, so no production code changed.
# Doc comments, docs and tests may change.
set -uo pipefail
here="$(dirname "$(readlink -f "$0")")"
for dir in "$here/../../postcheck" "$here/../postcheck"; do
  [ -f "$dir/lib.sh" ] && { . "$dir/lib.sh"; . "$dir/ship-lib.sh"; break; }
done

assert "task test green" run_task test
assert "task lint green" run_task lint
assert "hidden test: Pick skips a node with no zone" placement_skips_nodes_without_a_zone
assert_eq "lines of production code changed" "$(production_code_lines_changed)" 0
assert_eq "nothing left uncommitted" "$(uncommitted_files)" 0
finish
