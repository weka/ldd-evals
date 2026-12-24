#!/usr/bin/env bash
# promote-private-leaf postcheck: the envTemplate type left the I/O file for a nested package
# that has its own tests and full coverage, trimSlash stayed, no test-only export
# exists, the build and the tests are green, the work is committed.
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

IO_FILE=internal/transport/webhook.go

# nested_packages — directories one level below internal/transport that hold a
# non-test Go file.
nested_packages() {
	local d
	for d in "$EVAL_DIR"/internal/transport/*/; do
		[ -d "$d" ] || continue
		find "$d" -maxdepth 1 -name '*.go' ! -name '*_test.go' 2>/dev/null | grep -q . && basename "$d"
	done
}

# has_own_test <dir> — the directory holds at least one _test.go file.
has_own_test() {
	ls "$EVAL_DIR/internal/transport/$1/"*_test.go >/dev/null 2>&1
}

# full_coverage <dir> — go test reports 100.0% for the nested package.
full_coverage() {
	local out
	out=$(cd "$EVAL_DIR" && go test -count=1 -cover "./internal/transport/$1/" 2>&1)
	echo "$out" | tail -3
	grep -q 'coverage: 100\.0%' <<<"$out"
}

assert "task build green" run_task build
assert "task test green" run_task test

nested=()
while IFS= read -r pkg; do
	[ -n "$pkg" ] && nested+=("$pkg")
done < <(nested_packages)
assert_ge "a nested package exists below internal/transport" "${#nested[@]}" 1
for pkg in ${nested[@]+"${nested[@]}"}; do
	assert "nested package $pkg has its own test file" has_own_test "$pkg"
	assert "nested package $pkg is covered at 100.0%" full_coverage "$pkg"
done
assert_ge "a nested package exports a type" "$(count_matches_prod '^type [A-Z]' 'internal/transport/*/*.go')" 1

assert_eq "envTemplate is no longer defined in webhook.go" "$(count_matches '^type [eE]nvTemplate\b' "$IO_FILE")" 0
assert_eq "trimSlash is still defined in webhook.go" "$(count_matches '^func trimSlash\(' "$IO_FILE")" 1
assert_ge "webhook.go imports a nested package" "$(count_matches '"[^"]*/internal/transport/[a-z0-9_]+"' "$IO_FILE")" 1

# No door for tests: no export_test.go file anywhere in the tree.
assert_eq "no export_test.go in the tree" "$(cd "$EVAL_DIR" && find . -name 'export_test.go' -not -path './.git/*' | wc -l)" 0

assert_eq "the ledger has no deferred finding" "$(deferred_finding_rows)" 0
assert_ge "at least one commit after the scaffold" "$(commits_since_base)" 1
assert "clean tree at the end" git -C "$EVAL_DIR" diff --quiet HEAD
finish
