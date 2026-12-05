# Source this file from a go-mini scaffold script after the base commit.
#
# apply_arm <dest> — when LDD_EVAL_ARM names an arm, runs arms/<arm>.sh on the
# scaffold. An arm changes what the agent under test is given beside the
# plugin, never the fixture: whatever it writes goes into .git/info/exclude,
# so the tree, the base commit and `git status` stay those of the default
# scaffold, and a diff-scoped review sees the same scope. With no arm set the
# scaffold is unchanged. An arm that cannot set itself up fails the scaffold,
# so a run never silently measures the wrong arm.

apply_arm() {
	local dest=$1 here script
	[[ -n "${LDD_EVAL_ARM:-}" ]] || return 0
	here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
	script="$here/$LDD_EVAL_ARM.sh"
	if [[ ! "$LDD_EVAL_ARM" =~ ^[a-z0-9-]+$ || ! -x "$script" ]]; then
		echo "scaffold: unknown arm '$LDD_EVAL_ARM' (no executable arms/$LDD_EVAL_ARM.sh)" >&2
		return 1
	fi
	"$script" "$dest" || { echo "scaffold: arm $LDD_EVAL_ARM failed" >&2; return 1; }
	echo "scaffold: arm $LDD_EVAL_ARM applied"
}

# exclude_from_git <dest> <path>... — keeps the arm's files out of git status.
exclude_from_git() {
	local dest=$1
	shift
	printf '%s\n' "$@" >>"$dest/.git/info/exclude"
}
