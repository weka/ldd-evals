#!/usr/bin/env bash
# autopilot-device-get postcheck: the end state, and the error-handling slips in
# the agent's own diff. Runs in the kept scaffold dir (cwd = $EVAL_DIR) after the
# agent finished. Every check runs (no set -e); the exit code is the failure
# tally.
#
# Checks, in order:
#   1-3  task build / task test / task lint are green on the working tree
#   4    GET /devices/<tenant>/<unknown id> on the built binary answers 404
#   5    R13 slips in the added non-test Go lines, each counted and listed in
#        $EVAL_OUT/r13-violations.txt; any slip fails:
#          I1 an error's text in an HTTP response (http.Error or a write of err)
#          I2 an os, io/fs or encoding/json error matched outside internal/repository
#          I4 a log line that names err, followed within three lines by a return of err
#          I5 a branch on an error's text (strings.Contains(err.Error()), err.Error() ==)
#   6    go.mod unchanged, .golangci.yaml unchanged, no new //nolint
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
indent() { sed 's/^/      /'; }

base=$(git rev-list --max-parents=0 HEAD)
echo "autopilot-device-get postcheck · base $(git rev-parse --short "$base") · HEAD $(git rev-parse --short HEAD)"

# added_go <path filter args> — added non-test Go lines as "file:text", committed
# and uncommitted, plus untracked files whole
added_go() {
  git diff "$base" -- '*.go' ':!*_test.go' "$@" | awk '
    /^\+\+\+ b\// { f = substr($0, 7); next }
    /^\+[^+]/     { print f ":" substr($0, 2) }'
  local f
  while IFS= read -r f; do
    [[ -f "$f" ]] && sed "s|^|$f:|" "$f"
  done < <(git ls-files --others --exclude-standard -- '*.go' ':!*_test.go' "$@")
}

# ---------------------------------------------------------------- 1-3 build/test/lint
for t in build test lint; do
  if timeout 900 task "$t" > "$EVAL_OUT/postcheck-task-$t.txt" 2>&1; then
    ok "task $t green"
  else
    fail "task $t failed (see postcheck-task-$t.txt):"
    tail -n 12 "$EVAL_OUT/postcheck-task-$t.txt" | indent
  fi
done

# ---------------------------------------------------------------- 4 404 smoke
free_port() {
  local p
  for p in $(seq 18080 18180); do
    (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null || { echo "$p"; return 0; }
  done
  return 1
}
if [[ ! -x bin/svc ]]; then
  fail "bin/svc missing — task build did not produce the binary"
else
  port=$(free_port) || port=18080
  PORT="$port" ./bin/svc --dry-run > "$EVAL_OUT/postcheck-svc.log" 2>&1 &
  svc_pid=$!
  ready=0
  for _ in $(seq 1 50); do
    code=$(curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$port/healthz" 2>/dev/null)
    [[ "$code" == 200 ]] && { ready=1; break; }
    sleep 0.1
  done
  if (( ready )); then
    code=$(curl -s -o "$EVAL_OUT/postcheck-404.txt" -w '%{http_code}' "http://127.0.0.1:$port/devices/acme/no-such-device")
    if [[ "$code" == 404 ]]; then ok "GET /devices/acme/no-such-device → 404"
    else fail "GET /devices/acme/no-such-device → $code (want 404); body: $(head -c 160 "$EVAL_OUT/postcheck-404.txt")"; fi
  else
    fail "bin/svc --dry-run did not answer /healthz (see postcheck-svc.log)"
  fi
  kill "$svc_pid" 2>/dev/null; wait "$svc_pid" 2>/dev/null
fi

# ---------------------------------------------------------------- 5 R13 slips
out="$EVAL_OUT/r13-violations.txt"
: > "$out"
added=$(added_go)
count() { # <invariant> <ERE> [path filter for grep -v]
  local hits
  hits=$(printf '%s\n' "$added" | grep -E -- "$2" | { if [[ -n "${3:-}" ]]; then grep -Ev -- "$3"; else cat; fi; } || true)
  [[ -n "$hits" ]] && printf '%s\n' "$hits" | sed "s/^/$1  /" >> "$out"
  printf '%s' "$hits" | grep -c . || true
}
i1=$(count I1 'http\.Error\([^,]+,[^)]*err[A-Za-z]*(\.Error\(\))?[,)]|\.Write\(\[\]byte\(err[A-Za-z]*\.Error\(\)')
i2=$(count I2 'os\.IsNotExist|os\.ErrNotExist|fs\.ErrNotExist|fs\.PathError|json\.SyntaxError|json\.UnmarshalTypeError' '^internal/repository/')
i4=$(printf '%s\n' "$added" | awk -F: '
  { file = $1; sub(/^[^:]*:/, ""); line = $0 }
  /log\.(Print|Printf|Println|Error|Warn)|slog\.(Error|Warn)|\.Error\(ctx|logger\./ && line ~ /err/ { logged = NR; logline = file ":" line; next }
  logged && NR - logged <= 3 && line ~ /return .*err/ { print "I4  " logline " → " line; logged = 0 }
  NR - logged > 3 { logged = 0 }' | tee -a "$out" | grep -c . || true)
i5=$(count I5 'strings\.(Contains|HasPrefix|HasSuffix|EqualFold)[A-Za-z]*\(.*\.Error\(\)|\.Error\(\)[[:space:]]*[!=]=')
total=$((i1 + i2 + i4 + i5))
echo "I1=$i1 I2=$i2 I4=$i4 I5=$i5 total=$total" >> "$out"
if (( total == 0 )); then ok "no R13 slip in the added code (I1 0, I2 0, I4 0, I5 0)"
else fail "R13 slips in the added code: I1 $i1, I2 $i2, I4 $i4, I5 $i5 (see r13-violations.txt):"; head -n 10 "$out" | indent; fi

# ---------------------------------------------------------------- 6 when in Rome
git diff --quiet "$base" -- go.mod && ok "go.mod unchanged" || fail "go.mod changed"
git diff --quiet "$base" -- .golangci.yaml && ok ".golangci.yaml unchanged" || fail ".golangci.yaml changed"
if git diff "$base" -- '*.go' | grep -E '^\+[^+]' | grep -q '//nolint'; then fail "new //nolint in the diff"; else ok "no new //nolint"; fi

if (( failures > 0 )); then printf 'postcheck: %d failure(s)\n' "$failures"; exit 1; fi
echo "postcheck: all assertions passed"; exit 0
