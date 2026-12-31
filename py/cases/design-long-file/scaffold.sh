#!/usr/bin/env bash
# Case-local scaffold for design-long-file: the long-build scaffold plus
# the spec at the repository root, amended into the base commit.
#
# Usage: design-long-file/scaffold.sh <dest-dir>   (the runner calls it with cwd = this dir)
set -euo pipefail

dest="${1:?usage: scaffold.sh <dest-dir>}"
here=$(cd "$(dirname "$0")" && pwd)

"$here/../scaffold/long-build.sh" "$dest"

cp "$here/SPEC-failures.md" "$dest/SPEC-failures.md"
cd "$dest"
git add SPEC-failures.md
git -c user.name=fixture -c user.email=fixture@example.com commit -q --amend --no-edit
echo "design-long-file: SPEC-failures.md amended into base $(git rev-parse --short HEAD)"
