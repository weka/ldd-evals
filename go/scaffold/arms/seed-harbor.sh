#!/usr/bin/env bash
# Load the lessons in lesson-76.md into Harbor as approved rules, one rule per
# top-level bullet. Run once on the host, after `harbor local`, before a run of
# the harbor arm; then check them with `harbor rules search`.
#
# Usage: arms/seed-harbor.sh
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
command -v harbor >/dev/null || { echo "seed-harbor: harbor not on PATH" >&2; exit 1; }
awk '/^- /{ if (r) print r; r = substr($0, 3); next }
	/^  /{ sub(/^ +/, ""); r = r " " $0 }
	END { if (r) print r }' "$here/lesson-76.md" |
	while IFS= read -r rule; do
		harbor rules add "$rule"
	done
