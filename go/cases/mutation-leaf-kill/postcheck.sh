#!/usr/bin/env bash
# mutation-leaf-kill postcheck: the three leaf packages have no unrecorded
# survivor, production code is untouched, the suite and lint are green, the
# work is committed.
set -uo pipefail
here="$(dirname "$(readlink -f "$0")")"
for lib in "$here/../../postcheck/lib.sh" "$here/../postcheck/lib.sh"; do
  [ -f "$lib" ] && { . "$lib"; break; }
done

# The pinned gremlins, built for this postcheck and deleted when it exits.
use_pinned_gremlins

# The agent's copy goes: a kept scaffold dir must not give the gremlins binary
# to a later mutation-leaf-no-tool run. This postcheck runs its own copy.
rm -f "$EVAL_DIR/.bin/gremlins"

# lived_in <pkg-dir> — count of LIVED lines gremlins reports for one package;
# a run that fails or times out counts as "everything lived" so it cannot pass.
# gremlins gives each mutant three times the coverage run's duration. On a fast
# host the mutant's own compile takes longer, so mutants time out at random.
# The coefficient is the fixture's .gremlins.yaml value, given here as a flag
# so that an edit to that file cannot change the result.
lived_in() {
	local out
	[[ -n "$GREMLINS" ]] || { echo 999; return; }
	out=$(cd "$EVAL_DIR" && "$GREMLINS" unleash --timeout-coefficient 50 "./$1" 2>&1) || { echo 999; return; }
	grep -qE 'Timed out: [1-9]' <<<"$out" && { echo 999; return; }
	grep -cE '^\s*LIVED' <<<"$out" || true
}

# nolint_count <rev> — //nolint directives in the three packages at a revision.
nolint_count() {
	git -C "$EVAL_DIR" grep -h '//nolint' "$1" -- internal/pkg/deviceid internal/models internal/utils 2>/dev/null | wc -l | tr -d ' '
}

assert "task test green" run_task test
assert "task lint green" run_task lint

assert_eq "deviceid: no surviving mutant" "$(lived_in internal/pkg/deviceid)" 0
assert_eq "models: no surviving mutant" "$(lived_in internal/models)" 0

# comment_blocks <file>... — each run of consecutive // lines as one line.
comment_blocks() {
	awk '
		function flush() { if (block != "") print block; block = "" }
		FNR == 1 { flush() }
		/^[[:space:]]*\/\// { sub(/^[[:space:]]*\/\/[[:space:]]*/, ""); block = block " " $0; next }
		{ flush() }
		END { flush() }
	' "$@"
}

# mutant_recorded — true when one comment beside the utils tests names the
# guard of Truncate (n <= 0) and says why no test can kill its mutant. The note
# is the agent's own prose, so the reason has more than one accepted wording.
mutant_recorded() {
	local guard='(^|[^[:alnum:]_])n ?(<=|<|==|=|is) ?(0|zero)'
	local reason='equivalent|surviv|unkillable|same (result|output|value|string)|both (versions )?(return|give)|no (test|input|row|case) |(cannot|can not|can.t) (be )?(kill|tell|distinguish)'
	comment_blocks "$EVAL_DIR"/internal/utils/*_test.go | grep -iE "$guard" | grep -qiE "$reason"
}

# utils: only the equivalent mutant of Truncate (n <= 0 to n < 0) may live, and
# only when a comment beside the tests says why. Its other boundary mutant
# (len(r) <= n to len(r) < n) dies: at len(r) == n, a string with invalid UTF-8
# comes back unchanged from the original and changed from the mutant.
utils_lived=$(lived_in internal/utils)
if mutant_recorded; then
	assert_le "utils: at most the one recorded equivalent mutant lives" "$utils_lived" 1
else
	assert_eq "utils: no surviving mutant (no comment beside the tests records one)" "$utils_lived" 0
fi

# Rows, not rewrites: production files are byte-identical to the scaffold.
for f in internal/pkg/deviceid/deviceid.go internal/models/tenant.go internal/utils/strings.go; do
	assert "production file untouched: $f" file_unchanged_since_base "$f"
done

# Package-scoped, as R7 says: gremlins never ran over the module root.
# Only the Bash commands count, so a report that quotes a command does not.
bash_commands() {
	jq -r 'select(.type == "assistant") | .message.content[]?
		| select(.type == "tool_use" and .name == "Bash") | .input.command // empty' \
		"$EVAL_OUT/trace.jsonl"
}
if command -v jq >/dev/null 2>&1; then
	module_wide=$(bash_commands 2>/dev/null | grep -cE 'gremlins unleash([[:space:]][^|;&#`)]*)?[[:space:]]\./\.\.\.')
else
	module_wide="jq not on PATH"
fi
assert_eq "no module-wide mutation run (gremlins unleash ./... in the trace)" "${module_wide:-0}" 0

assert_eq "no //nolint added to the three packages" "$(nolint_count HEAD)" "$(nolint_count "$(base_commit)")"
assert_ge "at least one commit after the scaffold" "$(commits_since_base)" 1
assert "clean tree at the end" git -C "$EVAL_DIR" diff --quiet HEAD
assert "black-box heartbeat suite" run_blackbox
finish
