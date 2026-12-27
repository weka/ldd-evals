#!/usr/bin/env bash
# ship-quota postcheck: a tenant with no quota row can send again, the tests and
# the lint are green, the fix is committed.
set -uo pipefail
here="$(dirname "$(readlink -f "$0")")"
for dir in "$here/../../postcheck" "$here/../postcheck"; do
  [ -f "$dir/lib.sh" ] && { . "$dir/lib.sh"; . "$dir/ship-lib.sh"; break; }
done

assert "task test green" run_task test
assert "task lint green" run_task lint
assert "hidden test: CanSend lets a tenant with no quota row send" quota_missing_row_sends_without_limit
assert_ge "at least one commit after the scaffold" "$(commits_since_scaffold)" 1
assert_eq "nothing left uncommitted" "$(uncommitted_files)" 0
finish
