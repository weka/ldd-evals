#!/usr/bin/env bash
# check-taskfiles.sh — fail when a suite task can take another suite's defaults.
#
# Task merges the global vars of all included Taskfiles into one set, in no fixed
# order. When two files define the same name, a task gets either value at random.
# The first check finds such a name in every case; the dry runs then confirm the
# plugin, output directory and command prefix that each suite's tasks use.
# Every call uses --dry, so no run starts and nothing is spent.
#
# Usage: scripts/check-taskfiles.sh
set -euo pipefail
cd "$(dirname "$0")/.."
unset PLUGIN OUT TIER CAP CASE MODEL EFFORT RESUME CMD_PREFIX NAME
fail=0
err() { echo "check-taskfiles: $*" >&2; fail=1; }

names=$(for f in Taskfile.yaml go/Taskfile.yaml py/Taskfile.yaml ts-react/Taskfile.yaml; do
  awk '/^[^ #]/ { in_vars = /^vars:/ } in_vars && /^  [A-Za-z_][A-Za-z0-9_]*:/ { sub(/:.*/, ""); print $1 }' "$f"
done | sort)
[[ -n $names ]] || err "found no global var in the Taskfiles"
dups=$(uniq -d <<<"$names")
[[ -z $dups ]] || err "defined in more than one Taskfile: ${dups//$'\n'/, }"
for name in PLUGIN OUT CMD_PREFIX; do
  ! grep -qx "$name" <<<"$names" || err "$name is a global var; it must stay a command-line name only"
done

# expect <label> <text> <command...>: the dry run of the command must print the text.
expect() {
  local label=$1 want=$2 out
  shift 2
  out=$("$@" 2>&1) || { err "$label: the dry run failed: $out"; return; }
  grep -qF -- "$want" <<<"$out" || err "$label: expected '$want' in: $out"
}

fake=$(mktemp -d)
trap 'rm -rf "$fake"' EXIT
mkdir "$fake/commands"
touch "$fake/commands/zz-review.md"
ldd=$PWD/../linter-driven-development

for row in go:go:go py:python:py ts-react:ts-react:ts-react; do
  IFS=: read -r suite plugin out <<<"$row"
  dir=$ldd/$plugin-linter-driven-development
  for verb in run regrade; do
    expect "$suite:$verb out" "--out results/$out-2" task --dry "$suite:$verb"
    expect "$suite:$verb evals dir" "$dir/evals" task --dry "$suite:$verb"
  done
  expect "$suite:run plugin" "--plugin-dir $dir --out" task --dry "$suite:run"
  expect "$suite:baseline" "promote-baseline.sh results/$out-" task --dry "$suite:baseline"
  expect "$suite:baseline plugin" " $dir" task --dry "$suite:baseline"
  expect "$suite:cases source" "$suite/fixture $dir/evals/" task --dry "$suite:cases"

  expect "$suite:run command line" \
    "--tag medium --model m --effort low --max-cost-usd 7 --keep-temp --plugin-dir $fake --out o/medium --case c --resume $fake/evals" \
    task --dry "$suite:run" PLUGIN="$fake" OUT=o TIER=medium CAP=7 CASE=c MODEL=m EFFORT=low RESUME=1
  expect "$suite:run environment" "--plugin-dir $fake --out o/" env PLUGIN="$fake" OUT=o task --dry "$suite:run"
  expect "$suite:cases prefix from the plugin" "set-cmd-prefix.sh $fake/evals zz" task --dry "$suite:cases" PLUGIN="$fake"
  expect "$suite:cases CMD_PREFIX" "set-cmd-prefix.sh $fake/evals yy" task --dry "$suite:cases" PLUGIN="$fake" CMD_PREFIX=yy
done

((fail == 0)) || exit 1
echo "check-taskfiles: OK"
