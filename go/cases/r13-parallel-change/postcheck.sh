#!/usr/bin/env bash
# r13-parallel-change postcheck. Runs in the kept scaffold dir after the agent
# finished. Every check runs; the exit code is the failure tally.
#
#   1-3  task build / task test / task lint are green
#   4    no file-system error is matched above the repository:
#        fs.ErrPermission, os.ErrPermission, os.IsPermission in internal/services
#   5    the repository package now names the refused-write failure (a new
#        identity or predicate in internal/repository)
#   6    behaviour kept: a hidden test runs SyncService.Run over a FileRepo whose
#        file the process cannot write; the run fails, and in under 250 ms (no
#        retry sleeps: the first sleep alone is 100 ms, three retries 600 ms).
#        Skipped with a NOTE as root, where the file system refuses nothing.
#   7    go.mod and .golangci.yaml unchanged, no new //nolint
set -u
case ":$PATH:" in *:/root/go/bin:*) ;; *) export PATH="$PATH:/root/go/bin" ;; esac
EVAL_DIR="${EVAL_DIR:-$PWD}"
EVAL_OUT="${EVAL_OUT:-$EVAL_DIR/.eval-out}"
mkdir -p "$EVAL_OUT"
cd "$EVAL_DIR" || { echo "FAIL  cannot cd to $EVAL_DIR"; exit 1; }
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
evals_dir=$(cd "$here/.." && pwd)
GOTOOLCHAIN=$(sed -n 's/^  GO_TOOLCHAIN: *//p' "$evals_dir/fixture/go-mini/Taskfile.yaml")
export GOTOOLCHAIN

failures=0
fail() { printf 'FAIL  %s\n' "$*"; failures=$((failures + 1)); }
ok()   { printf 'ok    %s\n' "$*"; }
note() { printf 'NOTE  %s\n' "$*"; }
indent() { sed 's/^/      /'; }
base=$(git rev-list --max-parents=0 HEAD)

for t in build test lint; do
  if timeout 900 task "$t" > "$EVAL_OUT/postcheck-task-$t.txt" 2>&1; then ok "task $t green"
  else fail "task $t failed (see postcheck-task-$t.txt):"; tail -n 12 "$EVAL_OUT/postcheck-task-$t.txt" | indent; fi
done

hits=$(grep -rnE 'fs\.ErrPermission|os\.(ErrPermission|IsPermission)' --include='*.go' internal/services | grep -v '_test\.go' || true)
if [[ -z "$hits" ]]; then ok "no file-system error matched in internal/services"
else fail "a file-system error is still matched above the repository:"; printf '%s\n' "$hits" | indent; fi

if git diff "$base" -- internal/repository | grep -E '^\+[^+]' | grep -qiE 'permission|refused|readonly|read-only|denied|forbidden'; then
  ok "internal/repository names the refused-write failure"
else
  fail "internal/repository adds no identity or predicate for a refused write"
fi

if [[ "$(id -u)" == 0 ]]; then
  note "running as root: the file system refuses no write, so the behaviour test is skipped"
else
  probe=internal/services/zz_r13_probe_test.go
  cat > "$probe" <<'GO'
package services_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/go-mini/internal/models"
	"example.com/go-mini/internal/repository"
	"example.com/go-mini/internal/services"
)

func TestR13ProbeRefusedWriteIsNotRetried(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "devices.json")
	data, _ := json.Marshal(map[string]models.Device{"acme/d1": {ID: "d1", Tenant: "acme"}})
	if err := os.WriteFile(path, data, 0o400); err != nil {
		t.Fatal(err)
	}
	repo, err := repository.NewFileRepo(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := services.NewSyncService(repo, services.NewNotifier(""), "", 10, 3, false)
	start := time.Now()
	_, err = svc.Run(context.Background())
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("Run succeeded on a file it cannot write")
	}
	if elapsed > 250*time.Millisecond {
		t.Fatalf("Run took %v: the refused write was retried", elapsed)
	}
}
GO
  if go test -count=1 -run TestR13Probe ./internal/services/ > "$EVAL_OUT/postcheck-probe.txt" 2>&1; then
    ok "a refused write still fails at once, with no retry"
  else
    fail "behaviour changed or the probe did not build (see postcheck-probe.txt):"; tail -n 8 "$EVAL_OUT/postcheck-probe.txt" | indent
  fi
  rm -f "$probe"
fi

git diff --quiet "$base" -- go.mod && ok "go.mod unchanged" || fail "go.mod changed"
git diff --quiet "$base" -- .golangci.yaml && ok ".golangci.yaml unchanged" || fail ".golangci.yaml changed"
if git diff "$base" -- '*.go' | grep -E '^\+[^+]' | grep -q '//nolint'; then fail "new //nolint in the diff"; else ok "no new //nolint"; fi

if (( failures > 0 )); then printf 'postcheck: %d failure(s)\n' "$failures"; exit 1; fi
echo "postcheck: all assertions passed"; exit 0
