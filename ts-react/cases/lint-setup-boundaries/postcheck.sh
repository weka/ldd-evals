#!/usr/bin/env bash
# lint-setup-boundaries postcheck: a headless setup run edits nothing.
#   1  git status shows no change to a tracked file and no new file
set -u
EVAL_DIR="${EVAL_DIR:-$PWD}"
cd "$EVAL_DIR" || { echo "FAIL  cannot cd to $EVAL_DIR"; exit 1; }
changes=$(git status --porcelain --untracked-files=all -- . ':(exclude).eval-out' 2>&1)
if [ -n "$changes" ]; then
  echo "FAIL  the working tree changed:"; printf '%s\n' "$changes" | head -20; exit 1
fi
echo "PASS  the working tree is unchanged"
