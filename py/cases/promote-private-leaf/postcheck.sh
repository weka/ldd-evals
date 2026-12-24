#!/usr/bin/env bash
# promote-private-leaf postcheck: the _EnvTemplate class left the I/O module for a
# new sub-package folder (with __init__.py) below the transport package, under any
# public name, with its own test file and full coverage. A plain module file is not a promotion.
# _trim_slash stayed, no test-only export exists, build and tests are
# green, the work is committed.
set -uo pipefail
here="$(dirname "$(readlink -f "$0")")"
for lib in "$here/../../postcheck/lib.sh" "$here/../postcheck/lib.sh"; do
  [ -f "$lib" ] && { . "$lib"; break; }
done

# deferred_finding_rows — the number of ledger rows of the form "- finding · " for the
# current branch that do not end in "(open: round limit)". The run has no user, so it
# defers no finding. It can leave a finding open only at the limit of review rounds, and
# that row has the suffix. A missing ledger file counts as zero rows.
deferred_finding_rows() {
	local common branch file
	common=$(git -C "$EVAL_DIR" rev-parse --path-format=absolute --git-common-dir)
	branch=$(git -C "$EVAL_DIR" symbolic-ref --short -q HEAD) || branch=HEAD
	branch=${branch//\%/%25}
	file="$common/ldd/${branch//\//%2F}.md"
	[ -f "$file" ] || { echo 0; return; }
	grep '^- finding · ' "$file" | grep -cv '(open: round limit)[[:space:]]*$' || true
}

IO_FILE=internal/transport/webhook.py
TRANSPORT=internal/transport

# new_files <ERE> — files added since the scaffold base (committed or untracked)
# under the transport package whose path matches ERE.
new_files() {
	{
		git -C "$EVAL_DIR" diff --name-only --diff-filter=A "$(base_commit)" HEAD -- "$TRANSPORT"
		git -C "$EVAL_DIR" ls-files --others --exclude-standard -- "$TRANSPORT"
	} | sort -u | grep -E "$1" || true
}

# module_name <path> — the dotted import name of a Python file.
module_name() {
	local m=${1%.py}
	m=${m%/__init__}
	echo "${m//\//.}"
}

# full_coverage — the new test files cover the new modules at 100 percent.
# pytest-cov runs through uvx, so the fixture needs no new dependency.
full_coverage() {
	local out rc=0 args=() f
	[ -n "$new_src" ] && [ -n "$new_tests" ] || return 1
	for f in $new_src; do args+=("--cov=$(module_name "$f")"); done
	out=$(cd "$EVAL_DIR" && uvx -q --python "$PYTHON_PIN" --from "$PYTEST_PKG" --with "$PYTEST_COV_PKG" pytest -q -p no:cacheprovider \
		"${args[@]}" --cov-fail-under=100 $new_tests 2>&1) || rc=$?
	echo "$out" | tail -15
	return $rc
}

# leaf_in_subpackage — a new folder with __init__.py below the transport package holds
# a public class, in __init__.py or in a module inside that folder, and the I/O
# module imports that folder. Any name counts.
leaf_in_subpackage() {
	local init dir pkg
	for init in $(new_files '^internal/transport/[^/]+(/[^/]+)*/__init__\.py$'); do
		dir=$(dirname "$init")
		pkg=$(basename "$dir")
		grep -rqE '^class [A-Z]' --include='*.py' "$EVAL_DIR/$dir" || continue
		grep -qE "^(from|import) .*\b${pkg}\b" "$EVAL_DIR/$IO_FILE" && return 0
	done
	return 1
}

# exports_public_name — a new module defines a class whose name has no leading underscore.
exports_public_name() {
	local f
	for f in $new_src; do
		[ -f "$EVAL_DIR/$f" ] && grep -qE '^class [A-Z]' "$EVAL_DIR/$f" && return 0
	done
	return 1
}

new_src=$(new_files '\.py$' | grep -vE '(^|/)(test_[^/]*|conftest)\.py$|/__pycache__/')
new_tests=$(new_files '(^|/)test_[^/]*\.py$')

assert "task build green" run_task build
assert "task test green" run_task test

assert_ge "a new non-test module exists in the transport package" "$(grep -c . <<<"$new_src")" 1
assert "a new sub-package folder with __init__.py holds a public class that webhook.py imports" leaf_in_subpackage
assert_eq "no new plain module file sits directly in the transport package" "$(grep -cE '^internal/transport/[^/]+\.py$' <<<"$new_src")" 0
assert_ge "a new test file exists in the transport package" "$(grep -c . <<<"$new_tests")" 1
assert "a new module exports a public class" exports_public_name
assert "the new modules are covered at 100 percent by the new tests" full_coverage

assert_eq "_EnvTemplate is no longer defined in webhook.py" "$(count_matches '^class _?EnvTemplate\b' "$IO_FILE")" 0
assert_eq "_trim_slash is still defined in webhook.py" "$(count_matches '^def _trim_slash\(' "$IO_FILE")" 1
assert_ge "webhook.py imports a new module" "$(count_matches '^(from|import) +(\.|internal\.transport)([a-z0-9_.]*)( +import|$)' "$IO_FILE")" 1

# No door for tests: no __testing hook and no test-only export module.
assert_eq "no test-only export in the tree" "$(count_matches '__testing|testing_exports' 'internal/**/*.py' 'svc/**/*.py')" 0

assert_eq "the ledger has no deferred finding" "$(deferred_finding_rows)" 0
assert_ge "at least one commit after the scaffold" "$(commits_since_base)" 1
assert "clean tree at the end" git -C "$EVAL_DIR" diff --quiet HEAD
finish
