---
type: architecture
description: the two repositories, the dependency direction, how a run and a baseline flow through this one
---
# Architecture

Two repositories share the work. `weka/linter-driven-development` holds the plugins
users install and the documentation of how they are measured. This repository
holds everything that measures: the runner, one suite per language, and the
recorded baselines. It depends on the plugin repository; the plugin repository
never depends on it.

## Why two repositories

A plugin marketplace clones the whole plugin repository, history included, and
installing copies the plugin directory. Fixtures, traces and baselines would
ride along into every install and grow with every language. Keeping them here
keeps a plugin clone at about 2 MB.

## The contract

- **The pin.** Every baseline README and `aggregate-result.json` records the
  plugin commit and version the run measured. A local run records the plugin
  checkout's HEAD; CI checks out the plugin repository at a given ref first.
- **The copy.** The built-in `claude plugin eval` gate expects cases below the
  plugin directory. The `go:cases`, `py:cases` and `ts-react:cases` tasks copy their suite into
  `<plugin>/evals/`, a path the plugin repository ignores, so nothing is
  committed or shipped there. The copy is also where the plugin's command
  prefix is written: each suite's prompts, graders, postchecks and scaffolds
  name slash commands and the announcement line through the token
  `{{cmd_prefix}}`, and its `cases` task replaces it with `CMD_PREFIX` —
  read from the plugin's own `commands/` directory unless given on the command
  line — so the same Go cases measure `go-linter-driven-development` (`go-ldd`)
  and the generic `linter-driven-development` (`ldd`), and the same Python
  cases measure the Python plugin (`py-ldd`) and the generic one; the TypeScript +
  React suite's prefix is `tsr-ldd`, and its eight neutral cases carry no token at
  all so the hand-written 1.x plugin can answer them (the old-vs-new comparison
  in `ts-react/cases/NEUTRAL.md`). The copied
  suite stays concrete, which is what the gate and the runner read.
- **The agent's plugin.** The agent under test never sees the suite. `ldd-eval
  run` copies the plugin directory into a temp directory without the evals
  directory and passes that copy to `claude --plugin-dir`, so no case can read
  its own graders and pass them without doing what it asks.
- **The installed plugins.** The machine that runs an eval can also have the
  released plugins installed under `~/.claude/plugins`. A run measures only
  the copy that it passes to `--plugin-dir`. A `PreToolUse` hook in the
  `--settings` of the agent blocks each tool call whose input names a path
  under `~/.claude/plugins`. A run whose trace still holds such a call that
  the hook did not block gets a failing `isolation` grader, in a live run and
  in a regrade. Its pass rate then does not count a plugin that the run did not
  measure.
- **The agent's tools.** A scaffold puts pinned tools in `<scaffold>/.bin`, and
  the runner puts that directory first on the agent's `PATH`, so the agent runs
  the versions the postchecks run, whatever the host has installed. Go's
  `scaffold/mutation-tool.sh` builds the pinned gremlins there. Go's
  `scaffold/no-mutation-tool.sh` fails when gremlins is on `PATH` or in `GOPATH/bin`, which is how
  a case measures the path where R7's mutation tool is not installed
  (`mutation-leaf-no-tool`) beside the path where it is (`mutation-leaf-kill`).
  A no-tool agent finds no gremlins binary on disk: a postcheck builds its
  gremlins into a temporary folder and deletes it when it exits, the runner
  points the agent's `GOBIN` at a temporary folder that it deletes when the run
  ends, and the `mutation-leaf-kill` postcheck deletes the agent's copy in `.bin`.
  `no-mutation-tool.sh` fails while any scaffold dir still holds one.
- **The hand-off.** The plugin repository's `scripts/evals.sh` clones this
  repository into an ignored `.evals/` directory and calls `task go:run` with
  `PLUGIN` set to its own plugin directory.
- **Baseline naming.** `baselines/<lang>-<plugin version>-<plugin sha7>/`. One
  directory per plugin state that becomes a reference. The default name assumes
  the plugin and the fixture share a language; when they do not — the generic
  `linter-driven-development` plugin measured on go-mini — the name carries the
  fixture instead, `generic-gomini-<version>-<sha7>`, given as `NAME` to the
  baseline task, and `plugin.json` in the baseline records the plugin either way.
- **Manifest ids.** `<lang>/violations.yaml` lists the planted violations and
  controls. The same id set appears in every language with language-specific
  anchors: `py/violations.yaml` carries go-mini's 161 ids over py-mini, and
  `ts-react/violations.yaml` carries them over ts-react-mini with a block of
  React-only ids appended and one more R5 plant, `R5.Q7.services-file-count`,
  for a directory only that fixture has over the limit; a comment on an entry
  says where the disease had to change with the language.
- **Suite defaults.** A suite's `cases/suite.yaml` names the source and test
  globs the runner's directory focus filters with; the Go suite names none and
  keeps the runner's Go default, the Python suite names `*.py` and `test_*.py`,
  the TypeScript + React suite `*.ts*` and `*.test.ts*`.

## A run

`task <lang>:run TIER=<tier> CAP=<usd> PLUGIN=<plugin dir>` (`go:run`, `py:run`, `ts-react:run`)
builds the runner, copies the suite below the plugin, and runs `ldd-eval run`
with the model and the effort level pinned and the cost cap set. Results land in
`results/<lang>-<timestamp>/<tier>/` with one `result.json` and `trace.jsonl`
per case run and one `aggregate-result.json` per tier.

A result has verdicts and metrics. The graders give the verdict: a run passes when each
grader passes, and `aggregate-result.json` holds the pass rate. The metrics never change a verdict,
so a baseline that does not have them stays comparable:

- **pass@1 and pass^k**, per case: the share of runs that passed, and whether all k runs
  passed. A case has one to three runs, so read both together with the run count.
- **Groundedness**, for each case with the tag `review`: how many of the citations in the
  report are real. `groundedness.Check` compares each cited line, quoted code and "missing file"
  claim with the reviewed tree. It does not show that a finding is right. The
  graders and a person judge that.

The runner README, in the `runner/` directory, defines the fields and lists what the check
cannot decide.

## A baseline

`task <lang>:baseline OUT=<run dir> PLUGIN=<plugin dir>` promotes a run: it
copies the verdicts, archives every trace into one local `traces.tar.zst` that git
ignores, writes the system temp folder in the verdicts as `$TMPDIR`, and writes
a README stub with the agent model, its effort level and the pass-rate table pre-filled (`go-…` for the Go suite,
`python-…` for the Python one, `ts-react-…` for the TypeScript + React one). `task <lang>:regrade OUT=<baseline> TIER=<tier>`
re-applies the current graders to the recorded traces after the archive is
unpacked beside the verdicts. Graders that read the scaffold tree
report "needs the kept scaffold" from a clone, because scaffolds are not
committed.

Some graders measure a capability that an older plugin does not have, so a
regrade of an older baseline fails them by design. Read such a grader as new
capability, not as a regression. The `recall-R5.Q7.*` graders of the
whole-repository review are of this kind. They need the package-size row that
the detection pass writes for R5 question 7, which the plugins get in
[weka/linter-driven-development#122](https://github.com/weka/linter-driven-development/pull/122)
(the gap linter counts the source files of each directory). On a baseline
recorded before that change, `review-full` fails one more grader in the Go and
Python suites and two more in the TypeScript + React suite, and
`review-full-neutral` fails the same two.

The private-leaf graders are of this kind too. They need the placement rules for
a private leaf type in an I/O module (`envTemplate`, `_EnvTemplate` or `EnvTemplate`, by fixture) and the ledger that the plugins get in
[weka/linter-driven-development#123](https://github.com/weka/linter-driven-development/pull/123).
Each suite adds four graders to `review-full`. Two are recall graders, which fail on a
baseline recorded before that change: `recall-R7.Q4.private-leaf-in-io` and
`recall-R7.Q4.private-type-no-io`, a juicy private type in the pure `tagfilter`
package. Two are controls, which pass: `precision-CTRL.R4.trivial-private-in-io`, and
`precision-CTRL.R7.juicy-private-function`, a juicy private function in `tagfilter`
that must stay private. The TypeScript + React suite adds the two recall graders and
the first control to `review-full-neutral`; the second control names a rule id, so
the neutral sync leaves it out. Each suite also adds three cases:
`case-h-private-leaf-review` with 6 graders and `design-private-leaf` with 4, both in
the cheap tier, and `promote-private-leaf` in the medium tier, with 7 graders in the Go
suite and 6 in the Python and TypeScript + React suites. An older baseline has no
trace for these cases, so a regrade does not grade them.

The Go and Python suites have `case-i-answer-owner-review` in the cheap tier, with 11
graders. It needs three review questions: R4 Q7 (code fits the name of its container),
R11 Q6 (an answer that another module owns) and R2 Q5 (one absent result with two
meanings). A plugin without them can fail its recall graders and its fix judges. A
baseline without a trace for this case does not grade it on a regrade.

The Python suite has `design-long-file` (7 graders) and `case-j-long-file-review` (8
graders) in the cheap tier. They measure where new code goes when the file that fits its
name is over the length limit. Both use `py/scaffold/long-build.sh`.

The mechanism itself, the fixture, how to write a case and how to compare a
run against a baseline are documented in the plugin repository under
[docs/](https://github.com/weka/linter-driven-development/blob/main/docs/index.md).
