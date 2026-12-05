#!/usr/bin/env bash
# Arm "harbor": the agent under test gets Harbor's recall (gethrbr/harbor).
#
# The runner starts claude with --setting-sources project,local, so the hooks
# `harbor local` writes into the user's ~/.claude/settings.json never reach the
# agent. This arm binds the scaffold repository and copies Harbor's hooks into
# the scaffold's .claude/settings.local.json, and its MCP server into .mcp.json.
# Capture is turned off for the repository: a run must not teach the next one.
#
# Needs, on the host, before the run: `harbor` on PATH, the app running
# (`harbor local`), and the lessons loaded (arms/seed-harbor.sh).
#
# Usage: arms/harbor.sh <dest-dir>
set -euo pipefail
dest="${1:?usage: harbor.sh <dest-dir>}"
here=$(cd "$(dirname "$0")" && pwd)
. "$here/arm.sh"
user_settings="$HOME/.claude/settings.json"
user_config="$HOME/.claude.json"

command -v harbor >/dev/null || { echo "harbor: not on PATH" >&2; exit 1; }
hooks=$(jq -e '.hooks | with_entries(.value |= map(select(tostring | test("harbor"))))
	| with_entries(select(.value | length > 0))' "$user_settings") ||
	{ echo "harbor: no Harbor hooks in $user_settings; run harbor local first" >&2; exit 1; }
[[ "$hooks" != "{}" ]] || { echo "harbor: no Harbor hooks in $user_settings" >&2; exit 1; }
server=$(jq -e '[.mcpServers // {} | to_entries[] | select(.key | test("harbor"; "i"))] | first // empty' "$user_config") ||
	{ echo "harbor: no Harbor MCP server in $user_config" >&2; exit 1; }

(cd "$dest" && harbor bind && harbor off --capture)

mkdir -p "$dest/.claude"
jq -n --argjson hooks "$hooks" '{hooks: $hooks, enableAllProjectMcpServers: true}' \
	>"$dest/.claude/settings.local.json"
jq -n --argjson s "$server" '{mcpServers: {($s.key): $s.value}}' >"$dest/.mcp.json"
exclude_from_git "$dest" /.claude/settings.local.json /.mcp.json
