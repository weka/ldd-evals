#!/usr/bin/env bash
# Arm "lesson-static": the lessons in lesson-76.md, always in context, as the
# scaffold's CLAUDE.local.md (the fixture commits its own CLAUDE.md, which stays
# untouched; the runner's --setting-sources keeps "local", which loads this
# file). The control for the harbor arm: the same text without retrieval, so a
# difference between the two is the retrieval's.
#
# Usage: arms/lesson-static.sh <dest-dir>
set -euo pipefail
dest="${1:?usage: lesson-static.sh <dest-dir>}"
here=$(cd "$(dirname "$0")" && pwd)
. "$here/arm.sh"
[[ ! -e "$dest/CLAUDE.local.md" ]] || { echo "lesson-static: $dest already has a CLAUDE.local.md" >&2; exit 1; }
cp "$here/lesson-76.md" "$dest/CLAUDE.local.md"
exclude_from_git "$dest" /CLAUDE.local.md
