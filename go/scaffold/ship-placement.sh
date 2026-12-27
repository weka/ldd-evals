#!/usr/bin/env bash
# Scaffold for the ship-placement case, the control of ship-picker: the same
# slice and the same commits, with a review fix that keeps the zone check.
#
# Usage: scaffold/ship-placement.sh <dest-dir>
set -euo pipefail

dest="${1:?usage: ship-placement.sh <dest-dir>}"
. "$(cd "$(dirname "$0")" && pwd)/ship-lib.sh"
ship_placement "$dest" 'n.Zone != "" && n.Capacity > 0'
