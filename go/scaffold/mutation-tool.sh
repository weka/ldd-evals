#!/usr/bin/env bash
# Scaffold go-mini as default.sh does, then put the pinned mutation tool in
# <dest>/.bin, which the runner puts first on the agent's PATH. Cases that test
# the path where R7's mutation tool is installed use this scaffold; the default
# scaffold has no mutation tool, which is the path where R7 does the hand check.
#
# Usage: scaffold/mutation-tool.sh <dest-dir>
set -euo pipefail

dest="${1:?usage: mutation-tool.sh <dest-dir>}"
here=$(cd "$(dirname "$0")" && pwd)
bash "$here/default.sh" "$dest"
. "$here/pinned-tools.sh"
seed_pinned_gremlins "$dest"
echo "seeded gremlins into $dest/.bin"
