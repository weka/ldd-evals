#!/usr/bin/env bash
# Case-local scaffold for case-j-long-file-review: the long-build scaffold plus
# change.patch in the working tree, not committed, so the review reads a diff.
#
# Usage: case-j-long-file-review/scaffold.sh <dest-dir>   (the runner calls it with cwd = this dir)
set -euo pipefail

dest="${1:?usage: scaffold.sh <dest-dir>}"
here=$(cd "$(dirname "$0")" && pwd)

"$here/../scaffold/long-build.sh" "$dest"

cd "$dest"
git apply "$here/change.patch"
echo "case-j-long-file-review: change.patch applied on $(git rev-parse --short HEAD), not committed"
