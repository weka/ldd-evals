#!/usr/bin/env bash
# Case-local scaffold for case-i-answer-owner-review: the default fixture scaffold plus the
# packages under overlay/, amended into the base commit so the agent sees them as part of
# the repository it was handed.
#
# Usage: case-i-answer-owner-review/scaffold.sh <dest-dir>   (the runner calls it with cwd = this dir)
set -euo pipefail

dest="${1:?usage: scaffold.sh <dest-dir>}"
here=$(cd "$(dirname "$0")" && pwd)

"$here/../scaffold/default.sh" "$dest"

cp -R "$here/overlay/." "$dest/"
cd "$dest"
git add internal/builds internal/tickets internal/rerun
git -c user.name=fixture -c user.email=fixture@example.com commit -q --amend --no-edit
echo "case-i-answer-owner-review: builds, tickets and rerun amended into base $(git rev-parse --short HEAD)"
