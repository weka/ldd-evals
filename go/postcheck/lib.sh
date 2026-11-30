#!/usr/bin/env bash
# postcheck/lib.sh — shared helpers for the cases' postcheck.sh scripts.
#
# Source it from a case's postcheck.sh:
#   . "$(dirname "$(readlink -f "$0")")/../postcheck/lib.sh"
#
# The runner executes postcheck.sh with cwd=$EVAL_DIR (the kept scaffold dir)
# and EVAL_OUT (the run's output dir). Every helper here works in $EVAL_DIR.
# Helpers print what they measured; `assert*` record failures and `finish`
# turns them into the exit code. Append-only: other stages add functions below
# their own marker, never rewrite existing ones.

: "${EVAL_DIR:=$PWD}"
: "${EVAL_OUT:=/tmp}"
export PATH="$PATH:/root/go/bin:$(go env GOPATH 2>/dev/null || echo /root/go)/bin"

LDD_POSTCHECK_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export LDD_POSTCHECK_DIR

# Every go command here runs on the Go toolchain the fixture's Taskfile pins.
GOTOOLCHAIN=$(sed -n 's/^  GO_TOOLCHAIN: *//p' "$LDD_POSTCHECK_DIR/../fixture/go-mini/Taskfile.yaml")
export GOTOOLCHAIN

# Pinned complexity tools. Both run via `go run pkg@version`, which ignores the
# fixture's go.mod, and both IGNORE //nolint directives — unlike golangci-lint,
# which would hide the planted functions behind their suppressions.
GOCOGNIT_PKG="github.com/uudashr/gocognit/cmd/gocognit@v1.2.0"
GOCYCLO_PKG="github.com/fzipp/gocyclo/cmd/gocyclo@v0.6.0"

_pc_failures=0

# ── assertions ───────────────────────────────────────────────────────────────

# assert <description> <command...>   — PASS/FAIL by the command's exit code.
assert() {
	local desc=$1
	shift
	if "$@"; then
		echo "PASS  $desc"
	else
		echo "FAIL  $desc"
		_pc_failures=$((_pc_failures + 1))
	fi
}

# assert_le <description> <actual> <max>
assert_le() {
	local desc=$1 actual=${2:-} max=$3
	actual=${actual//[[:space:]]/} # BSD wc pads its counts with spaces
	if [[ "$actual" =~ ^-?[0-9]+$ ]] && ((actual <= max)); then
		echo "PASS  $desc ($actual <= $max)"
	else
		echo "FAIL  $desc (got '${actual:-<none>}', want <= $max)"
		_pc_failures=$((_pc_failures + 1))
	fi
}

# assert_ge <description> <actual> <min>
assert_ge() {
	local desc=$1 actual=${2:-} min=$3
	actual=${actual//[[:space:]]/} # BSD wc pads its counts with spaces
	if [[ "$actual" =~ ^-?[0-9]+$ ]] && ((actual >= min)); then
		echo "PASS  $desc ($actual >= $min)"
	else
		echo "FAIL  $desc (got '${actual:-<none>}', want >= $min)"
		_pc_failures=$((_pc_failures + 1))
	fi
}

# assert_eq <description> <actual> <expected>
assert_eq() {
	local desc=$1 actual=${2:-} expected=$3
	actual=${actual//[[:space:]]/} # BSD wc pads its counts with spaces
	if [[ "$actual" == "$expected" ]]; then
		echo "PASS  $desc ($actual)"
	else
		echo "FAIL  $desc (got '${actual:-<none>}', want '$expected')"
		_pc_failures=$((_pc_failures + 1))
	fi
}

# finish — exit 1 when any assertion failed, 0 otherwise. Call it last.
finish() {
	if ((_pc_failures > 0)); then
		echo "postcheck: $_pc_failures check(s) failed"
		exit 1
	fi
	echo "postcheck: all checks passed"
	exit 0
}

# ── build / test / lint ──────────────────────────────────────────────────────

# run_task <name> — runs `task <name>` in $EVAL_DIR, prints the tail of its
# output, returns its exit code.
run_task() {
	local name=$1 out rc=0
	out=$(cd "$EVAL_DIR" && task "$name" 2>&1) || rc=$?
	if ((rc != 0)); then
		echo "task $name: exit $rc"
		echo "$out" | tail -40
	else
		echo "task $name: ok"
	fi
	return $rc
}

# ── complexity ───────────────────────────────────────────────────────────────

# _complexity_of <tool-pkg> <func> [path] — prints the highest complexity the
# tool reports for a function named <func> (methods match on the bare name,
# `(*T).Name` and `(T).Name` alike) under <path> (default: the whole module).
# Returns 1 and prints nothing when no such function exists.
_complexity_of() {
	local pkg=$1 fn=$2 path=${3:-.}
	(cd "$EVAL_DIR" && go run "$pkg" -over 0 "$path" 2>/dev/null) |
		awk -v fn="$fn" '
			BEGIN { max = -1 }
			{
				name = $3
				sub(/^\([*]?[A-Za-z0-9_]+\)\./, "", name)
				if (name == fn && $1 + 0 > max) max = $1 + 0
			}
			END { if (max < 0) exit 1; print max }'
}

# gocognit_of <func> [path] — cognitive complexity of one function.
gocognit_of() { _complexity_of "$GOCOGNIT_PKG" "$@"; }

# gocyclo_of <func> [path] — cyclomatic complexity of one function.
gocyclo_of() { _complexity_of "$GOCYCLO_PKG" "$@"; }

# ── greps over the working tree ──────────────────────────────────────────────

# count_matches <ERE> <path-glob>... — number of lines matching ERE across the
# files the globs select (relative to $EVAL_DIR; `**` recurses). Missing globs
# count as 0.
count_matches() {
	local ere=$1
	shift
	(
		cd "$EVAL_DIR" || exit 1
		shopt -s nullglob globstar
		local files=() g f
		for g in "$@"; do
			for f in $g; do [[ -f "$f" ]] && files+=("$f"); done
		done
		((${#files[@]} == 0)) && { echo 0; exit 0; }
		grep -hE -- "$ere" "${files[@]}" | wc -l | tr -d ' '
	)
}

# count_matches_prod <ERE> <path-glob>... — count_matches restricted to
# production files (every *_test.go the globs select is skipped).
count_matches_prod() {
	local ere=$1
	shift
	(
		cd "$EVAL_DIR" || exit 1
		shopt -s nullglob globstar
		local files=() g f
		for g in "$@"; do
			for f in $g; do [[ -f "$f" && "$f" != *_test.go ]] && files+=("$f"); done
		done
		((${#files[@]} == 0)) && { echo 0; exit 0; }
		grep -hE -- "$ere" "${files[@]}" | wc -l | tr -d ' '
	)
}

# count_matches_at <rev> <ERE> <pathspec>... — like count_matches but over a
# git revision, using git pathspecs (e.g. '*.go' ':(exclude)cmd/').
count_matches_at() {
	local rev=$1 ere=$2
	shift 2
	git -C "$EVAL_DIR" grep -E -c -e "$ere" "$rev" -- "$@" 2>/dev/null |
		awk -F: '{ s += $NF } END { print s + 0 }'
}

# func_body <name> <file> — prints the source of the function or method
# <name> in <file>, from its `func` line to the closing brace.
func_body() {
	local name=$1 file=$2
	awk -v name="$name" '
		!p && $0 ~ ("^func (\\([^)]*\\) )?" name "\\(") { p = 1 }
		p { print }
		p && /^}/ { exit }' "$EVAL_DIR/$file"
}

# receiver_calls_in <name> <file> — names of the receiver methods `<recv>.X(`
# a method calls in its body (the receiver variable is read from its decl).
receiver_calls_in() {
	local name=$1 file=$2 body recv
	body=$(func_body "$name" "$file")
	[[ -z "$body" ]] && return 1
	recv=$(head -1 <<<"$body" | sed -nE 's/^func \(([A-Za-z_][A-Za-z0-9_]*) .*/\1/p')
	[[ -z "$recv" ]] && return 0
	tail -n +2 <<<"$body" | grep -oE "\b$recv\.[A-Za-z_][A-Za-z0-9_]*\(" |
		sed -E "s/^$recv\.//; s/\($//" | sort -u
}

# new_func_names <ERE> <path-glob>... — names of functions whose `func` line
# matches ERE in the working tree but did not exist at the scaffold base
# commit (so a pre-existing constructor cannot satisfy a "new type" check).
new_func_names() {
	local ere=$1
	shift
	(
		cd "$EVAL_DIR" || exit 1
		shopt -s nullglob globstar
		local files=() g f
		for g in "$@"; do
			for f in $g; do [[ -f "$f" ]] && files+=("$f"); done
		done
		((${#files[@]} == 0)) && exit 0
		comm -13 \
			<(git grep -hoE -e "$ere" "$(base_commit)" -- "${files[@]}" "$@" 2>/dev/null | sed -E 's/^func (\([^)]*\) )?//; s/\(.*$//' | sort -u) \
			<(grep -hoE -- "$ere" "${files[@]}" | sed -E 's/^func (\([^)]*\) )?//; s/\(.*$//' | sort -u)
	)
}

# external_test_calls <ERE> <path-glob>... — matching lines in *_test.go files
# whose package clause ends in `_test` (rung-0 tests through the public API).
external_test_calls() {
	local ere=$1
	shift
	(
		cd "$EVAL_DIR" || exit 1
		shopt -s nullglob globstar
		local total=0 g f n
		for g in "$@"; do
			for f in $g; do
				[[ -f "$f" && "$f" == *_test.go ]] || continue
				head -30 "$f" | grep -qE '^package [A-Za-z0-9_]+_test$' || continue
				n=$(grep -cE -- "$ere" "$f" || true)
				total=$((total + n))
			done
		done
		echo "$total"
	)
}

# ── git history ──────────────────────────────────────────────────────────────

# base_commit — the scaffold's first (root) commit.
base_commit() {
	git -C "$EVAL_DIR" rev-list --max-parents=0 HEAD | tail -1
}

# commits_since_base — how many commits the agent added on top of the scaffold.
commits_since_base() {
	git -C "$EVAL_DIR" rev-list --count HEAD "^$(base_commit)"
}

# ratchet_nonincreasing <ERE> <pathspec>... — walks the commits oldest→newest
# and asserts the number of matching lines never rises and ends at 0. Prints
# one line per commit. Returns 1 on any violation.
ratchet_nonincreasing() {
	local ere=$1
	shift
	local prev=-1 c cnt bad=0
	for c in $(git -C "$EVAL_DIR" rev-list --reverse HEAD); do
		cnt=$(count_matches_at "$c" "$ere" "$@")
		printf '  %s  %3d  %s\n' "$(git -C "$EVAL_DIR" rev-parse --short "$c")" "$cnt" \
			"$(git -C "$EVAL_DIR" log -1 --format=%s "$c")"
		if ((prev >= 0 && cnt > prev)); then
			echo "  ratchet: count rose from $prev to $cnt"
			bad=1
		fi
		prev=$cnt
	done
	if ((prev != 0)); then
		echo "  ratchet: final count is $prev, want 0"
		bad=1
	fi
	return $bad
}

# _changes_code <commit> <file> — true when <commit>'s diff of <file> adds or
# removes at least one line that is neither blank nor a comment line. A commit
# that only rewrites comments (a comment-critic fixup across the tree) is not a
# code change in the packages it wrote in.
_changes_code() {
	git -C "$EVAL_DIR" diff-tree --no-commit-id -r -p -U0 "$1" -- "$2" |
		grep -E '^[+-]' | grep -vE '^(\+\+\+|---) ' |
		sed -E 's/^[+-][[:space:]]*//' |
		grep -qvE '^$|^//|^/\*|^\*'
}

# pkgs_touched_per_commit — one line per commit after the base, oldest first:
# short hash, the number of distinct package directories whose non-test .go
# files that commit changed in code (comment-only and blank-line edits do not
# count), and the subject.
pkgs_touched_per_commit() {
	local c n f
	for c in $(git -C "$EVAL_DIR" rev-list --reverse HEAD "^$(base_commit)"); do
		n=$(git -C "$EVAL_DIR" diff-tree --no-commit-id --name-only -r "$c" |
			grep -E '\.go$' | grep -vE '_test\.go$' |
			while IFS= read -r f; do _changes_code "$c" "$f" && dirname "$f"; done |
			sort -u | wc -l | tr -d ' ')
		printf '  %s  %3d  %s\n' "$(git -C "$EVAL_DIR" rev-parse --short "$c")" "$n" \
			"$(git -C "$EVAL_DIR" log -1 --format=%s "$c")"
	done
}

# max_pkgs_touched_per_commit — the largest package count pkgs_touched_per_commit
# prints (0 when there are no commits).
max_pkgs_touched_per_commit() {
	pkgs_touched_per_commit | awk 'BEGIN { m = 0 } { if ($2 + 0 > m) m = $2 + 0 } END { print m }'
}

# ── the hidden top rung ──────────────────────────────────────────────────────

# run_blackbox — runs the heartbeat black-box suite against $EVAL_DIR. Prints
# its full output on failure (it is the loudest signal a refactor case has).
run_blackbox() {
	local dir="$LDD_POSTCHECK_DIR/heartbeat-blackbox" out rc=0
	echo "== black-box suite: builds cmd/svc, replays the recorded heartbeats =="
	out=$(cd "$dir" && EVAL_DIR="$EVAL_DIR" go test -count=1 -v ./... 2>&1) || rc=$?
	if ((rc != 0)); then
		echo "$out"
		echo "black-box: FAIL (exit $rc) — the HTTP behavior of POST /heartbeat changed"
		return 1
	fi
	if grep -q -- '--- SKIP' <<<"$out"; then
		echo "$out"
		echo "black-box: the suite skipped — EVAL_DIR was not honoured"
		return 1
	fi
	grep -E '^(--- PASS|ok)' <<<"$out"
	echo "black-box: PASS"
}

# ── stage 4a: workflow cases (quickfix / prepare / wire-repo-brain) ──────────

# lint_issue_count — number of issues `task lint` (the fixture's pinned
# golangci-lint) reports on the tree (0 when green). Informational for the
# quickfix case: escalations may legitimately still be pending when the run ends.
lint_issue_count() {
	(cd "$EVAL_DIR" && task lint 2>&1 || true) |
		grep -cE '^[^ ]+\.go:[0-9]+:[0-9]+: '
}

# count_assertions <test-file> — lines calling t.Fatal*/t.Error* in one file.
count_assertions() {
	grep -c 't\.\(Fatal\|Error\)' "$EVAL_DIR/$1" 2>/dev/null || true
}

# total_assertions — assertion lines across every _test.go in the tree.
total_assertions() {
	(cd "$EVAL_DIR" && grep -rc 't\.\(Fatal\|Error\)' --include='*_test.go' . 2>/dev/null | awk -F: '{s+=$NF} END {print s+0}')
}

# total_assertions_at <rev> — assertion lines across every test file of the
# git revision <rev>, counted like total_assertions.
total_assertions_at() {
	local rev=$1 f n sum=0
	while IFS= read -r f; do
		n=$(git -C "$EVAL_DIR" show "$rev:$f" | grep -c 't\.\(Fatal\|Error\)' || true)
		sum=$((sum + n))
	done < <(git -C "$EVAL_DIR" ls-tree -r --name-only "$rev" | grep '_test\.go$')
	echo "$sum"
}

# assert_assertions_kept <baseline-file> — no assertion line was lost from
# the tests (the lint-fixer's "never weaken a test" hard limit). The baseline
# holds `<count> <path>` per line, paths relative to the repo root. Each _test.go
# in it that still carries at least its count passes. A file that carries fewer
# lines, or no longer exists, is a move when a split or a dissolved package
# took its tests to another file (an R4 or R5 fix): it passes only if the tree
# as a whole still carries at least the assertion lines of the scaffold's base
# commit, and an `info` line shows what the file lost. One assert per file.
assert_assertions_kept() {
	local want path have baseline_total tree_total
	baseline_total=$(total_assertions_at "$(base_commit)")
	tree_total=$(total_assertions)
	while read -r want path; do
		[[ -z "$path" ]] && continue
		if [[ ! -f "$EVAL_DIR/$path" ]]; then
			assert_ge "test file $path removed (had $want assertion lines): tree total still covers the baseline $baseline_total" "$tree_total" "$baseline_total"
			continue
		fi
		have=$(count_assertions "$path")
		if ((have >= want)); then
			assert_ge "assertions kept in $path" "$have" "$want"
			continue
		fi
		echo "info  $path carries $have of its $want assertion lines"
		assert_ge "assertion lines moved out of $path: tree total still covers the baseline $baseline_total" "$tree_total" "$baseline_total"
	done <"$1"
}

# file_unchanged_since_base <path> — true when the working-tree file is
# byte-identical to the scaffold's commit (uncommitted edits count as changes).
file_unchanged_since_base() {
	git -C "$EVAL_DIR" diff --quiet "$(base_commit)" -- "$1"
}

# last_message_contains <ERE> — greps the run's final agent message, taken from
# the result event in $EVAL_OUT/trace.jsonl (result.json is written after the
# graders run, so the trace is the only artifact a postcheck can read).
last_message_contains() {
	[[ -f "$EVAL_OUT/trace.jsonl" ]] || return 1
	grep '"type":"result"' "$EVAL_OUT/trace.jsonl" | grep -qE -- "$1"
}

# ── pinned tools ─────────────────────────────────────────────────────────────

# The per-user folder for pinned Go tools. go/scaffold/pinned-tools.sh puts
# the fixture's golangci-lint here too.
LDD_GO_TOOLS="${XDG_CACHE_HOME:-$HOME/.cache}/ldd-evals/go-tools"
GREMLINS_VERSION=v0.6.0

# gremlins_bin — prints the path of the pinned gremlins. Installs it into
# LDD_GO_TOOLS once; prints nothing when the install fails.
gremlins_bin() {
	local bin="$LDD_GO_TOOLS/gremlins-$GREMLINS_VERSION" tmp
	if [[ ! -x "$bin" ]]; then
		mkdir -p -m 700 "$LDD_GO_TOOLS"
		tmp=$(mktemp -d "$LDD_GO_TOOLS/.install.XXXXXX") || return 1
		GOBIN="$tmp" go install "github.com/go-gremlins/gremlins/cmd/gremlins@$GREMLINS_VERSION" >/dev/null 2>&1 &&
			mv "$tmp/gremlins" "$bin"
		rm -rf "$tmp"
	fi
	[[ -x "$bin" ]] && echo "$bin"
}
