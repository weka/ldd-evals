#!/usr/bin/env bash
# Scaffold go-mini as default.sh does, and make sure the agent has no mutation
# tool: no gremlins in a cache this suite fills, and none on PATH. Cases that
# test the path where R7's mutation tool is not installed use this scaffold.
#
# Usage: scaffold/no-mutation-tool.sh <dest-dir>
set -euo pipefail

dest="${1:?usage: no-mutation-tool.sh <dest-dir>}"
here=$(cd "$(dirname "$0")" && pwd)
. "$here/pinned-tools.sh"
refuse_gremlins_on_path
bash "$here/default.sh" "$dest"
