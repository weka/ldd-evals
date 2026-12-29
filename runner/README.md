# ldd-eval — behavioral eval runner for the linter-driven-development plugins

Stop-gap runner for the suites under `<lang>/cases/` while `claude plugin eval` is gated for this org.
Cases use plugin-eval's exact file format (`prompt.md` frontmatter + body, `graders/*.md`);
only the `effort` key of `prompt.md`, `case.yaml` (`scaffold_script`, `postcheck`, `tier`, `env`, `src_glob`, `test_glob`) and the optional suite-level `suite.yaml` are ours. **When the gate opens, delete
`runner/` and keep the cases** — nothing in them depends on this module. The runner is
language-neutral: a suite is any directory whose children are case directories.

## Usage

    task build                                   # from the repository root: bin/ldd-eval
    ldd-eval run --plugin-dir p [--case glob] [--tag t] [--runs N] [--model m] [--effort l] [--judge-model m] \
                 [--keep-temp] [--resume] [--out dir] [--max-cost-usd x] [--threshold r] <evals-dir>
    ldd-eval regrade --out dir [--case glob] [--tag t] [--judge-model m] <evals-dir>
    ldd-eval groundedness --out dir --tree dir [--case glob] [--tag t] <evals-dir>
Every run spends real money. Smoke first:
`ldd-eval run --plugin-dir <plugin> --case 'trigger-*' --runs 1 --max-cost-usd 1 <evals-dir>`.
`task go:run` in this repository wraps the command with the model and the effort level pinned and the cap set.

| Flag | Default | Meaning |
|---|---|---|
| `--case` | all | `path.Match` glob over case names |
| `--tag` | all | keep only cases carrying the tag (`cheap`, `medium`, `expensive`, ...) |
| `--runs` | case `runs` (3) | runs per case |
| `--model` | case `model`, else `claude-sonnet-5-6` | agent model; always pinned on the command line |
| `--effort` | case `effort`, else `medium` | agent effort level: `low`, `medium`, `high`, `xhigh` or `max`; always pinned on the command line and recorded as `effort` in result.json |
| `--judge-model` | `claude-haiku-5-5` | model for `llm` graders; always runs at effort `medium` |
| `--plugin-dir` | required for `run` | the plugin a run measures; the agent gets a temp copy of it without the evals directory, so it cannot read the graders. The scaffold's `.bin` directory goes first on the agent's `PATH` |
| `--keep-temp` | off | keep scaffold dirs; path recorded as `scaffold_dir` in result.json |
| `--resume` | off | with `--out`, reuse every run that already has a `result.json` and execute only the rest; a killed tier continues where it stopped, and reused cost still counts against `--max-cost-usd`. Fails with exit 3, before any agent starts, when a selected case has a run recorded at another effort level or at none |
| `--out` | `<evals-dir>/results/<timestamp>` | output directory |
| `--max-cost-usd` | unlimited | abort with exit 2 once agent + judge cost exceeds this |
| `--threshold` | 1.0 | per-case pass rate required for exit 0 |

Outputs: `<out>/<case>/run-<i>/{trace.jsonl,stderr.txt,scaffold.txt,result.json,postcheck.txt,judge-<grader>.txt}`
and `<out>/aggregate-result.json` (`schemaVersion "1"`, `suite`, `cases[]`, `aggregates{passRate, averageScore, totalCostUSD}`).
Each entry of `cases[]` also has these metrics:

| Field | Meaning |
|---|---|
| `passAt1` | pass@1: the share of runs that passed. It has the same value as `passRate` |
| `passPowK` | pass^k: `k` is the number of runs, and `allPassed` is true when all of them passed |
| `groundedness` | review cases only: the sum of the counts of the runs, see [Groundedness](#groundedness) |

A case has one to three runs, so pass@1 and pass^k are rough. The log prints the run count beside them:
`case-a-retention-review: pass@1=0.50 pass^2=no (1 of 2 runs passed)`. Do not compare pass^k between
two runs with a different `k`.

Exit codes: 0 every case ≥ threshold · 1 some case below · 2 budget exceeded (aggregate still written) · 3 usage/infrastructure.

## Semantics worth knowing

- `regex` with `target: files` counts matching **lines** across the scaffold tree (`.git` skipped); `last_message`/`trace` count matches.
- `last_message` is the agent's final text. When the agent scheduled its own wakeups, headless claude runs several segments and emits one result event each; `last_message` is then every segment's final text joined in order (the report may land in any segment), `num_turns`/`duration_ms` are summed, and `segments` in result.json records how many there were (1 = no wakeups).
- `tool_used`: `input_match` is a regex over the compact JSON tool input; `min: 0 max: 0` means "must not call".
- `tool_order`: the first `before` call must precede the first `after` call, and both must occur.
- `llm` judge votes **2-of-3** like plugin-eval: `claude -p --model <judge> --tools ""` calls whose replies must end with
  `VERDICT: PASS|FAIL`, stopping once two agree (a unanimous verdict costs two calls, a split one three). The grader's
  detail carries the tally (`judge claude-haiku-5-5 (PASS,FAIL,PASS): …`), `judge-<grader>.txt` holds every vote, and
  the summed cost is `judge_cost_usd` in result.json and counts against `--max-cost-usd`. Baselines up to
  go-2.10.0-5828c34 were graded by a single vote.
  `focus` names what the judge reads: `last_message` (default), `{source: file, path: <rel>}`, or
  `{source: files, paths: [<rel>, …]}` which renders each file under a `### <path>` heading so one judge can
  check that concepts landed in the right file (the `art-judge` graders of the refactor cases use it). A path
  that is a directory stands for its non-test source files, chosen by the suite's source and test globs
  (`path.Match` patterns over the file's base name): `<evals-dir>/suite.yaml` sets `src_glob` and `test_glob`
  for every case, a case's `case.yaml` may override either, and the default is Go's (`*.go` minus `*_test.go`),
  so a suite that names nothing grades exactly as before. A directory path that ends in `/...` also covers the
  subdirectories, for a concept that a refactor may move into a subpackage.
- The effort level is pinned because models differ in their default: `high` for `claude-sonnet-5`, `medium` for
  Sonnet 5.6 and Opus 5.6. The default here is `medium` for every
  model, so a change of model alone changes only the model. A level name
  does not stand for the same amount of reasoning on two models. result.json records the level the runner asked for:
  an organization's effort cap can lower it, and a skill or subagent that sets its own `effort` runs at that. A
  result without `effort` was recorded before the runner pinned it. The judge runs at `medium` on every
  machine: the runner passes the level and removes the same two effort variables from the judge's environment.
- `is_error` results get a failing synthetic `execution` grader; timeouts/incomplete traces set `error` and skip grading.
  On a timeout the runner sends claude SIGINT. claude then writes a result event, so the run keeps its cost,
  turns and segments, and the cost counts toward `--max-cost-usd`. When claude writes no result event in 10
  seconds, the runner kills it. The run then keeps the cost up to its last result event, and the `error` says
  which cost is not counted.
  The agent runs with `IS_SANDBOX=1` because `--permission-mode bypassPermissions` is refused for root without it
  (harmless for other users), and without `CLAUDE_AUTO_BACKGROUND_TASKS`: cloud sessions export that flag, and
  under it claude turns any foreground `Agent` call still running after 120 seconds into a background task
  answered "Async agent launched", which a developer's shell never does. It runs without
  `CLAUDE_CODE_EFFORT_LEVEL` and `CLAUDE_CODE_SUBAGENT_EFFORT`, which would override the recorded level. The agent also runs without the
  machine's claude.ai account: `ENABLE_CLAUDEAI_MCP_SERVERS=false` and `--settings` turn off its connectors,
  synced skills and plugins, and messages from other sessions, and `--disallowedTools ListAgents` hides the
  other local sessions. A trace is committed evidence, so none of these may reach it. `GOBIN` points at a
  temporary folder that the runner deletes when the run ends, so a binary the agent installs with `go install`
  does not stay in the host's `GOPATH/bin` for a later run to find.
  `LDD_INSTALLED_PLUGINS` points
  at `/dev/null`, so the plugin's scripts find no installed plugin: a generic plugin that finds one hands it the
  files of its language, and the run then measures that plugin. A `PreToolUse` hook in `--settings` blocks
  each tool call whose input names a path under `~/.claude/plugins` (a marketplace clone or the plugin cache),
  and the agent reads "Blocked: this path is outside the task". A run whose trace holds such a call that the
  hook did not block gets a failing synthetic `isolation` grader, in a live run and in a regrade: the run used an
  installed plugin, not the plugin under test. `CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1` turns off background
  shells and agents, so no background notice starts a segment after the report. A case's `case.yaml` `env:` map
  adds its variables to the agent's environment, after the runner's own, so a case value wins over the runner's,
  except that a case cannot set `CLAUDE_AUTO_BACKGROUND_TASKS` or the two effort variables, or override `IS_SANDBOX=1`,
  `ENABLE_CLAUDEAI_MCP_SERVERS=false` or `CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1`. The postcheck does
  not get the map. Runs recorded before `CLAUDE_AUTO_BACKGROUND_TASKS` was stripped
  (every baseline up to go-2.10.0-5828c34) carry that host behavior in their `segments` and polling counts.

## Groundedness

For each case with the tag `review`, the runner compares the final report with the files that the agent
reviewed. No model takes part. The check shows that a citation is real. It does not show that the
finding is right: a wrong finding on a real line is grounded.

Groundedness is a metric, not a grader. It never changes `passed`, a pass rate or the exit code.

The check reads three kinds of claims:

| Kind | Grounded when |
|---|---|
| `line`: `store.go:12`, `store.go:12-14,20` | the file exists and the lines are in it. Each span is one claim |
| `quote`: code in backticks on the line of a citation | the cited file has the code, at most 5 lines from the cited line |
| `missing`: "`docs/x.md` does not exist", "no `AGENTS.md`" | the reviewed tree has no such file |

`groundedness` in result.json holds the counts `checked`, `grounded`, `ungrounded` and `notCheckable`.
`checked` is `grounded` plus `ungrounded`. `ungroundedItems` lists each ungrounded claim with its `kind`,
`claim` and `reason`, and the `groundedness` command prints the same list.

A claim is `notCheckable`, and never grounded, in these cases:
- A short file name matches more than one file, and the report does not give one of them in full.
- The path points out of the reviewed tree, for example to a rule file of the plugin.
- The short form `:20` stands on a line that names more than one file.
- The citation stands in the fix column, and the file or the line does not exist. The fix can create it.
- The code stands in the middle of a sentence, where it can be an example or a mutant.
- The quote has no word in it, for example `{ ... }`.
- The code is a shorter form of the source: each word is in the file, but not in that form.
- The file that the report calls missing exists only in another directory.

The comparison of a quote ignores the amount of white space, semicolons at the end of a statement and comment markers, and `...` stands for left-out
code. The check does not count a path without a line, a line number in words ("line 12"), or the code
that the report proposes as the fix.

A live run reads the tree before the agent starts. A regrade keeps the recorded `groundedness`, because a
kept scaffold also holds the edits of the agent.

To check recorded reviews against a tree that you rebuild, run:

    bash <lang>/scaffold/default.sh <tree>      # at the ldd-evals commit that the baseline names
    ldd-eval groundedness --out <run-dir> --tree <tree> [--case glob] [--tag t] <evals-dir>

The command is free: it starts no agent and no judge, and it writes no file. It exits 0 when it could check the
reports, also when a citation is ungrounded, and 3 on an error. `--tree` must be the tree of each selected case. A case with its own
`scaffold_script`, such as `review-gate-failed`, needs a separate call with `--case`.

## Regrading without re-running

`ldd-eval regrade --out <previous-run-dir> [--case glob] [--tag t] [--judge-model m] <evals-dir>`
re-applies the cases' *current* graders to the traces already recorded under
`--out`, rewrites each `result.json` (agent cost, turns, model and effort are carried
over; judge cost is whatever llm graders spend now) and recomputes
`aggregate-result.json`. Use it to calibrate graders against real traces
without paying for agents again. Graders that read the working tree
(`file_exists`, `postcheck`, `regex` with `target: files`) need the scaffold:
run with `--keep-temp` if you intend to regrade those, otherwise they fail
with a "needs the kept scaffold" detail.
