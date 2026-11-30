#!/usr/bin/env bash
# require-node.sh — sourced by the scaffolds that install ts-react-mini. It stops
# the scaffold when the `node` on PATH is not the major version the fixture runs
# on, so a run on another Node fails here and not in every test of the agent's
# session. Node 25 and later define a global localStorage that hides the one the
# test DOM (happy-dom) gives, so `window.localStorage.clear()` in the test setup
# fails in every test. CI runs the fixture on the same major version.
FIXTURE_NODE_MAJOR=22
node_major=$(node -p 'process.versions.node.split(".")[0]' 2>/dev/null || echo none)
if [[ "$node_major" != "$FIXTURE_NODE_MAJOR" ]]; then
  echo "scaffold: ts-react-mini runs on Node $FIXTURE_NODE_MAJOR, but the node on PATH is major version $node_major. Put Node $FIXTURE_NODE_MAJOR first on PATH." >&2
  exit 1
fi
