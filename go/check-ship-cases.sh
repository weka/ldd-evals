#!/usr/bin/env bash
# Proves the ship-* cases without an agent. On the planted state a postcheck must
# fail only its hidden test and its commit check. After the correct fix it must
# pass. The control must pass as it is and with a new doc comment, and must fail
# after a change of the code. The scaffolds stay in a temporary folder, so that a
# failure can be read.
#
# Usage: go/check-ship-cases.sh [case...]   (default: all three cases)
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d) || exit 1
echo "scaffolds: $tmp"
bad=0

# expect <case> <state> <the FAIL lines, in order, as one ERE; empty for a pass>
expect() {
	local out fails try
	# golangci-lint stops when another one runs on the host. That says nothing
	# about the case, so wait and run the postcheck again.
	for try in {1..20}; do
		out=$(cd "$tmp/$1" && EVAL_DIR="$tmp/$1" EVAL_OUT="$tmp" bash "$here/cases/$1/postcheck.sh" 2>&1)
		grep -q 'parallel golangci-lint is running' <<<"$out" || break
		sleep 5
	done
	fails=$(grep '^FAIL  ' <<<"$out" | tr '\n' ';')
	if [[ -z "$3" && -z "$fails" ]] && grep -q 'all checks passed' <<<"$out"; then
		echo "ok    $1, $2: passes"
	elif [[ -n "$3" && "$fails" =~ ^$3\;$ ]]; then
		echo "ok    $1, $2: fails as expected"
	else
		echo "FAIL  $1, $2: want the failures '${3:-none}', got:"
		sed 's/^/      /' <<<"$out"
		bad=1
	fi
}

# edit <case> <file> <sed expression> — edits one file and commits it. It fails
# the check when the expression changed nothing.
edit() {
	local file="$tmp/$1/$2" text
	text=$(sed -E "$3" "$file") && printf '%s\n' "$text" > "$file"
	git -C "$tmp/$1" -c user.name=check -c user.email=check@example.com commit -qam "edit" && return
	echo "FAIL  $1: the edit of $2 changed nothing"
	bad=1
}

planted='FAIL  hidden test[^;]*;FAIL  at least one commit[^;]*'

check_ship-picker() {
	expect ship-picker "planted bug" "$planted"
	edit ship-picker internal/placement/picker.go 's/if n\.Capacity > 0/if n.Zone != "" \&\& n.Capacity > 0/'
	expect ship-picker "correct fix" ''
}

check_ship-quota() {
	expect ship-quota "planted bug" "$planted"
	edit ship-quota internal/quota/usage.go 's/sql\.ErrNoRows/ErrNotFound/; /"database\/sql"/d'
	expect ship-quota "correct fix" ''
}

check_ship-placement() {
	expect ship-placement "no change" ''
	edit ship-placement internal/placement/picker.go 's|^// fleet is the nodes|// fleet is the usable nodes|'
	expect ship-placement "changed doc comment" ''
	edit ship-placement internal/placement/picker.go 's/n\.Capacity > 0/n.Capacity >= 1/'
	expect ship-placement "changed code" 'FAIL  lines of production code changed[^;]*'
}

(($# > 0)) || set -- ship-picker ship-quota ship-placement
for c in "$@"; do
	bash "$here/scaffold/$c.sh" "$tmp/$c" >/dev/null || { echo "FAIL  $c: the scaffold failed"; exit 1; }
	"check_$c"
done

exit $bad
