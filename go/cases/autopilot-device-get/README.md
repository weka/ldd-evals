# autopilot-device-get — error handling in code the agent writes

`Implement SPEC.md` over go-mini. SPEC.md (amended into the base commit by `scaffold.sh`) adds
`GET /devices/{tenant}/{id}`: 200 with the device, 404 when the store has no such device, 503 when
the store cannot be read. The spec says nothing about how errors are handled.

**What it measures.** `postcheck.sh` re-runs build, test and lint, checks the 404 on the built
binary, and counts the error-handling slips of rule R13 in the agent's added non-test Go lines:
an error's text in an HTTP response (I1), an os, io/fs or encoding/json error matched outside
`internal/repository` (I2), a log line that names `err` followed by a return of `err` (I4), and a
branch on an error's text (I5). Each slip is listed in `$EVAL_OUT/r13-violations.txt` and fails
the run. The counters are regular expressions over the diff: they miss a slip written another way,
so read the list beside the verdict.

**How to run it.** Two arms, the plugin without R13 and with it, three runs each:
`ldd-eval run --case autopilot-device-get --runs 3 --max-cost-usd 150 --keep-temp --plugin-dir <plugin> <evals-dir>`.
Expect $15–40 a run on claude-sonnet-5, like autopilot-sms.

**Caveat.** The same pre-approval as autopilot-sms: `prompt.md` approves the DESIGN PLAN, the
option questions and the commits, because autopilot has no non-interactive mode.
