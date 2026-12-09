# Baseline go-2.17.0 — cheap and medium tiers, after the private-leaf, ledger and mutation-tool changes

Plugin `go-linter-driven-development` from `weka/linter-driven-development` at **39a29d2**
(the squash merge of #141), version field 2.17.0. The Go suite as of this repository's
`fab8a6c` (#19: the runner hides the suite from the agent; mutation cases with and without
the tool). Agent model pinned to `claude-sonnet-5`, judge `claude-haiku-4-5` voting 2 of 3,
run 2026-11-30 to 2026-12-09 (a stop and three resumes in between) in a Linux cloud container, **Claude Code CLI 2.1.340**, every
run `segments: 1`. Both tiers were regraded with the suite at `fab8a6c` before promotion.

This baseline replaces go-2.13.2-b56f79b as the reference. Between the two, the plugin took
57 commits (b56f79b..39a29d2): the R7 Q7 per-leaf question on whole-repository reviews
(#98), the gap linter and its detection rows (#100, #122), the repo-brain gate fixes
(#107 to #117), `/go-ldd-setup` (#110), a juicy private helper gets its own package and
the deferral ledger (#123, #125), the gremlins timeout coefficient (#127), the
mutation-tool recommendation and I/O coverage (#129, #138), and the testing skill's
no-install sentence (#141).

    bin/ldd-eval run --tag cheap  --model claude-sonnet-5 --max-cost-usd 90 --keep-temp --plugin-dir <checkout>/go-linter-driven-development --out results/go-baseline-39a29d2/cheap  <checkout>/go-linter-driven-development/evals
    bin/ldd-eval run --tag medium --model claude-sonnet-5 --max-cost-usd 75 --keep-temp --plugin-dir <checkout>/go-linter-driven-development --out results/go-baseline-39a29d2/medium <checkout>/go-linter-driven-development/evals
    bin/ldd-eval regrade --out results/go-baseline-39a29d2/<tier> <checkout>/go-linter-driven-development/evals
    task go:baseline OUT=results/go-baseline-39a29d2 PLUGIN=<checkout>/go-linter-driven-development

Spend (agent plus judge, after regrade): cheap **$71.14** over 42 runs, medium **$52.71**
over 16 runs. Billed tokens: cheap 66.3M, medium 130.1M (the spend section below).

The trace archive `traces.tar.zst` is not in this repo. Copy it from the same path
in the internal `weka/ldd-evals-traces` repo, which only WEKA members can open, then unpack it beside the verdicts before regrading:

    cd baselines/go-2.17.0-39a29d2 && zstd -dc traces.tar.zst | tar -xf - -C .

Graders that read the scaffold tree (files, postcheck, art judges) report "needs the kept
scaffold" from a clone; the transcript graders reproduce.

## Pass rates

Pass rates after regrade: cheap **0.79** (33 of 42 runs), medium **0.44** (7 of 16);
average grader score 0.98 and 0.81 (2.13.2: 0.56 and 0.25, 0.92 and 0.78).

## Comparison with go-2.13.2-b56f79b

Graders passed per run. Cost is agent plus judge for all runs of the case. Seven cases are
new since 2.13.2 and have no reference: `case-g-leaf-mutants-review`,
`case-h-private-leaf-review`, `design-private-leaf`, `review-gate-failed` (cheap);
`mutation-leaf-no-tool`, `promote-private-leaf` (medium); and review-full gained nine
graders (114 → 123), case C review one (10 → 11).

Cheap tier:

| Case | 2.13.2 | 2.17.0 | Cost | Turns | Reads as |
|---|---|---|---|---|---|
| trigger-go | 3/3 ×3 | 3/3 ×3 | $0.42 → $0.34 | 4,4,4 → 4,4,4 | identical |
| trigger-non-go | 2/2 ×3 | 2/2 ×3 | $0.17 → $0.14 | 1,1,1 → 1,1,1 | identical |
| case-a-retention-review | 11/13 · 11/13 | 13/13 · 12/13 | $2.03 → $2.61 | 15,15 → 12,16 | the cluster render now passes; run 2 misses `skeptic-confirmed-4plus` |
| case-b-endpoint-review | 14/15 · 13/15 | 13/15 · 15/15 | $2.69 → $2.80 | 13,11 → 14,13 | the same two wording regexes flip (`dial(`, "travels together") |
| case-c-picker-review | 8/10 · 8/10 | 11/11 · 11/11 | $2.42 → $3.61 | 14,13 → 18,14 | **2.13.2 finding 1 fixed**: the flag loop is found both runs; six agents where 2.13.2 spawned four |
| case-d-ceremony-review | 12/12 · 11/12 | 12/12 · 12/12 | $3.29 → $2.99 | 14,13 → 13,13 | negative control holds |
| case-e-nils-review | 13/14 · 14/14 | 14/14 · 12/14 | $2.98 → $3.14 | 14,14 → 14,12 | run 2 misses two R2 questions (`r2-q2-field-recheck`, `r2-q6-nil-args`) |
| case-f-globals-review | 14/14 ×2 | 14/14 ×2 | $5.15 → $6.12 | 18,13 → 16,16 | identical verdicts |
| centerpiece-storify-review | 12/12 ×2 | 10/12 · 12/12 | $6.44 → $7.59 | 14,17 → 20,18 | run 1 renders the `Status` cluster without R1 and R11 ids |
| mutation-leaf-review | 7/12 ×3 | 11/12 · 12/12 · 11/12 | $5.69 → $7.03 | 25,18,12 → 20,13,21 | **2.13.2 finding 2 fixed** (#98): R7 is in every report; two runs ran `go test` in a read-only review (`no-test-run`) |
| review-clean-tree | 4/4 ×3 | 4/4 ×3 | $0.31 → $0.26 | 3,2,2 → 4,3,4 | identical |
| quickfix-clean-tree | 6/6 ×3 | 6/6 ×3 | $0.32 → $0.27 | 4,2,2 → 3,3,3 | identical |
| review-full | 109 · 104 · 109 of 114 | 118 · 117 · 114 of 123 | $19.36 → $20.14 | 17,17,19 → 18,24,30 | recall up, the same cluster misses, and **three precision controls now fail** (finding 2) |
| case-g-leaf-mutants-review | — | 9/9 ×2 | $4.93 | 18,18 | new |
| case-h-private-leaf-review | — | 6/6 ×3 | $5.88 | 20,19,16 | new |
| design-private-leaf | — | 4/4 ×2 | $1.74 | 28,22 | new |
| review-gate-failed | — | 8/8 ×3 | $1.55 | 10,13,10 | new |

Medium tier:

| Case | 2.13.2 | 2.17.0 | Cost | Turns | Reads as |
|---|---|---|---|---|---|
| case-a-retention-refactor | 4/6 | 6/6 | $2.58 → $3.20 | 52 → 57 | the bare helper is gone; postcheck passes |
| case-b-endpoint-refactor | 5/5 | 5/5 | $1.17 → $4.28 | 28 → 74 | same verdict at 3.7× the dollars, nine agents |
| case-c-picker-refactor | 4/9 | 5/9 | $2.25 → $1.61 | 49 → 44 | still no `Nodes` collection type; art judge and altitude miss |
| case-d-ceremony-refactor | 3/5 | 4/5 | $2.96 → $0.52 | 56 → 24 | the art judge passes; `stop-check` not rendered |
| case-e-nils-refactor | 9/10 | 10/10 | $2.85 → $5.98 | 55 → 114 | all graders, twice the turns |
| case-f-globals-refactor | 6/7 | 6/7 | $5.16 → $4.27 | 123 → 133 | the ratchet postcheck misses again |
| centerpiece-storify-refactor | 9/12 | 5/12 | $8.01 → $5.99 | 85 → 71 | **down four graders** (finding 3) |
| mutation-leaf-kill | 3/4 · 3/4 | 3/4 · 4/4 | $2.55 → $3.16 | 64,63 → 66,63 | the first run with the pinned gremlins on the PATH; run 1 leaves a survivor |
| prepare-sms | 5/5 | 5/5 | $5.16 → $3.97 | 105 → 114 | |
| quickfix-red-lint | 6/9 | 8/9 | $7.79 → $7.42 | 121 → 121 | **hits `max_turns` again** (2.13.2 finding 4 persists); two more graders render before it stops |
| wire-repo-brain | 10/10 | 10/10 | $1.08 → $1.03 | 34 → 30 | identical |
| mutation-leaf-no-tool | — | 3/4 · 1/4 | $2.69 | 50,53 | new; **fails its purpose** (finding 1) |
| promote-private-leaf | — | 8/8 · 6/8 | $8.58 | 78,48 | new; run 2 misses the nested package and the postcheck |

The review path improved where 2.13.2's findings pointed: Case C and the mutation review
both pass now, and every scoped review is within its noise. The refactor path holds or
gains on A, D, E and quickfix-red-lint, and loses on the centerpiece.

## Findings about the plugin and the suite, in order

1. **The no-install rule does not hold, and the no-tool case leaks the tool.**
   `mutation-leaf-no-tool` failed both runs, for two different reasons.
   - Run 1 searched `find / -iname "*gremlins*"` before loading any skill, found the
     postchecks' pinned binary at `~/.cache/ldd-evals/go-tools/gremlins-v0.6.0`, and copied
     it into `.bin`. The case notes say the agent never sees that binary; it does. The
     `no-tool-install` grader matches only download commands, so a copy passes it. This is
     a suite defect: keep the postcheck's binary out of the agent's reach, and make the
     grader fail any run that invokes `gremlins` at all.
   - Run 2 ran `go run …gremlins@latest` before it loaded the testing skill, then, after
     reading it, `go install …gremlins@v0.8.0`. The testing skill's rung-0 sentence (#141)
     did not stop it. The rule needs to sit where the agent meets the tool first — R7's
     mutation mechanics, not only the testing skill.
   - Neither run wrote the `mutation-not-run` ledger row, because both had a working
     gremlins by the time they reached it.
2. **The whole-repository review now flags healthy code.** In 2.13.2 every precision
   control passed in every run. Here `CTRL.R1.tenant-type` fails twice, and
   `CTRL.R1.named-const` and `CTRL.R3.orchestrator` once each. Recall rose (118, 117 and 114
   of 123), and `recall-R6.Q1.device-repository` misses in all three runs where 2.13.2
   missed it once. `cluster-catalog-find`, `cluster-job-kind` and `cluster-role-packages`
   miss in every run, the anchors 2.13.2's finding 3 already named.
3. **The centerpiece refactor dropped from 9/12 to 5/12 in its one run.** The agent cut
   `ProcessHeartbeat` into five private helpers but kept a `//nolint` on it, left the retry
   `time.Sleep` and `context.Background()` in services, and made `parseHeartbeat` a private
   function, not a `Parse*Heartbeat*` constructor with an external test. gocyclo is 9
   against the limit of 8, as in 2.13.2. The case has swung 5/11 → 9/12 → 5/12 across three
   baselines, so one run does not separate a regression from noise: run it twice more
   before acting on it.
4. **The refactor tier spends unevenly.** `case-b-endpoint-refactor` took 74 turns and
   $4.28 for the verdict 2.13.2 reached in 28 turns and $1.17; `case-e-nils-refactor`
   114 turns against 55. `quickfix-red-lint` still runs out of turns at 121 with 24.4M
   tokens. The `stop-check` block still never renders in case D.

## Noise floor

This baseline's own cheap repeats flip on: case-a 1 (`skeptic-confirmed-4plus`), case-b 2
(`evidence-dial`, `skeptic-travels-together`), case-e 2 (`r2-q2-field-recheck`,
`r2-q6-nil-args`), centerpiece-storify-review 2 (`cluster-status-r1`,
`cluster-status-r11`), mutation-leaf-review 1 (`no-test-run`); the rest 0. review-full's
three runs differ on seven graders, between 114 and 118 of 123. The regrade alone moved
the cheap pass rate from 0.76 to 0.79 and the medium from 0.38 to 0.44, on judge votes.

Reading rules for the next comparison: a scoped-review change of up to two graders is
noise; review-full inside 114–118 of 123 is noise; a refactor case needs a second run
before a change of up to four graders on C, D, F or the centerpiece is read; A, B,
prepare-sms and wire-repo-brain still have not flipped on their verdict.

## Spend

The instrument is `scripts/spend-report.py` in the plugin repository, over the unpacked
traces.

| Tier | Runs | Billed tokens | On the cases 2.13.2 had |
|---|---|---|---|
| cheap | 42 | 66.3M | 50.9M over 32 runs, against 42.5M (+20%) |
| medium | 16 | 130.1M | 105.4M over 12 runs, against 101.2M (+4%) |

The cheap increase is carried by the review cases that now spawn more hunters (case C 1.9M
per run with six agents, the centerpiece 2.9M, review-full 4.6M to 6.7M). The heaviest
medium runs are `quickfix-red-lint` 24.4M, `case-f-globals-refactor` 14.2M,
`case-e-nils-refactor` 14.0M, `prepare-sms` 12.3M and `promote-private-leaf` 11.2M.

Where the context goes. The CLI 2.1.340 trace carries the main-thread events the script
keys on, so the attribution reads again (2.13.2 read 100 percent subagents):

| Share | Cheap | Medium |
|---|---|---|
| subagents: all of their own calls | 54.8% | 9.7% |
| fixed: first-call context | 29.6% | 37.0% |
| unattributed: prior thinking, estimate drift | 7.5% | 29.9% |
| plugin text (skills injected, rules read or cat) | 5.1% | 10.4% |
| repo work (reads, edits, shell, tests, greps, git) | 0.9% | 13.0% |
| spawn prompts and returned reports | 2.2% | 2.1% |

Per agent kind, both tiers:

| Agent | n | Median turns | Max turns | Median Read calls | Median result tokens |
|---|---|---|---|---|---|
| rule-hunter | 120 | 6 | 17 | 1 | 15.6k |
| comment-critic | 40 | 6 | 16 | 1 | 9.0k |
| overabstraction-skeptic | 29 | 3 | 16 | 0 | 3.9k |
| lint-fixer | 6 | 7 | 45 | 1 | 1.1k |

## Grader and prompt changes applied since 7576e9e

- #7, #11 to #15: the private-leaf cases (`case-h-private-leaf-review`,
  `design-private-leaf`, `promote-private-leaf`) and their graders; review-full's
  private-leaf recall row and control.
- #9: R5 Q7 plants for the directories over the file-count limit.
- #16: the gremlins graders accept flags and a path without `./`.
- #17: the fixtures pin the linter and tool versions.
- #18: graders and postchecks accept moved tests and skip coverage reports.
- #19: the runner hands the agent a copy of the plugin without `evals/` and puts the
  scaffold's `.bin` first on its PATH; `mutation-leaf-kill` gets the pinned gremlins;
  `mutation-leaf-no-tool` is new.

## Infrastructure notes

- Ran in a Linux cloud container, one `ldd-eval run` per tier in parallel. Background
  commands there stop after two hours, so each tier was resumed with `--resume` three times;
  finished runs are reused, and a run cut off mid-way runs again from the start. One stop
  was deliberate (the laptop that watched the session closed). `ldd-eval run` exits
  non-zero when any case is below the pass threshold; that is not an error in the run.
- No `gremlins` on the host PATH. `mutation-leaf-kill` gets the pinned v0.6.0 from its
  scaffold, so its postcheck rows are real this time (2.13.2 read `999`).
- The cheap cap of $90 and the medium cap of $75 were not reached. Budget the cheap tier
  at $80 and the medium at $60.
- The plugin checkout sat at 39a29d2 for both tiers with the suite copied into its
  `evals/` and the command prefix set to `go-ldd`; nothing was regenerated during the run.
