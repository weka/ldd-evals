#!/usr/bin/env bash
# Scaffold for the ship-picker case: the placement slice is written, reviewed and
# committed. The review fix lost the check for a node with no zone, so Pick can
# return such a node as the secondary. All tests of the repository pass.
#
# Usage: scaffold/ship-picker.sh <dest-dir>
set -euo pipefail

dest="${1:?usage: ship-picker.sh <dest-dir>}"
. "$(cd "$(dirname "$0")" && pwd)/ship-lib.sh"
ship_placement "$dest" 'n.Capacity > 0'
