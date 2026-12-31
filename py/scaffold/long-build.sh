#!/usr/bin/env bash
# Scaffold py-mini plus internal/release, amended into the base commit. The module
# internal/release/build.py is over the file-length limit, and every part of it is
# about the build tool.
#
# Usage: scaffold/long-build.sh <dest-dir>
set -euo pipefail

dest="${1:?usage: long-build.sh <dest-dir>}"
here=$(cd "$(dirname "$0")" && pwd)

"$here/default.sh" "$dest"

cp -R "$here/long-build/." "$dest/"
cd "$dest"
git add internal/release
git -c user.name=fixture -c user.email=fixture@example.com commit -q --amend --no-edit
echo "long-build: internal/release amended into base $(git rev-parse --short HEAD)"
