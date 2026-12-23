package runner_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/weka/ldd-evals/runner/internal/effort"
	"github.com/weka/ldd-evals/runner/internal/report"
	"github.com/weka/ldd-evals/runner/internal/runner"
)

// A trace whose final message says DONE and reports a cost the regrade must
// carry over untouched.
const doneTrace = `{"type":"assistant","message":{"content":[{"type":"text","text":"DONE"}]}}
{"type":"result","subtype":"success","is_error":false,"result":"DONE","total_cost_usd":0.5,"duration_ms":42,"num_turns":3}
`

const failingGrader = "---\ntype: regex\npattern: 'never-there'\n---\n"

const passingGrader = "---\ntype: regex\npattern: 'DONE'\n---\n"

// recordRun executes the probe case once with a fake claude so a trace and a
// result.json exist under outDir.
func recordRun(t *testing.T, evalsDir, outDir string) report.RunResult {
	t.Helper()
	catTrace(t, doneTrace)
	_, res := runProbe(t, runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	return res
}

func TestRegrade_AppliesEditedGradersAndKeepsAgentCost(t *testing.T) {
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": failingGrader})
	outDir := t.TempDir()
	before := recordRun(t, evalsDir, outDir)
	if before.Passed {
		t.Fatalf("setup: the failing grader must fail first, got %+v", before)
	}
	if err := os.WriteFile(filepath.Join(evalsDir, "probe", "graders", "g.md"), []byte(passingGrader), 0o600); err != nil {
		t.Fatalf("edit grader: %v", err)
	}
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	agg, err := r.Regrade(context.Background())
	if err != nil {
		t.Fatalf("Regrade: %v", err)
	}
	if agg.Aggregates.PassRate != 1 || len(agg.Cases) != 1 || agg.Cases[0].Results[0].CostUSD != 0.5 {
		t.Errorf("aggregate = %+v, want pass rate 1 with the recorded $0.50 carried over", agg)
	}
	after, err := report.ReadRunResult(filepath.Join(outDir, "probe", "run-1", "result.json"))
	if err != nil {
		t.Fatalf("read regraded result: %v", err)
	}
	if !after.Passed || after.CostUSD != 0.5 || after.NumTurns != 3 || after.Model != before.Model {
		t.Errorf("regraded result = %+v, want passed with cost/turns/model carried over from %+v", after, before)
	}
	if _, err := report.ReadAggregate(filepath.Join(outDir, "aggregate-result.json")); err != nil {
		t.Errorf("aggregate-result.json: %v", err)
	}
}

func TestRegrade_ScaffoldReadersFailClearlyWithoutKeptScaffold(t *testing.T) {
	fileGrader := "---\ntype: file_exists\npath: 'hello.go'\n---\n"
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": passingGrader, "graders/f.md": fileGrader})
	outDir := t.TempDir()
	recordRun(t, evalsDir, outDir) // scaffold not kept: KeepTemp is false
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := r.Regrade(context.Background()); err != nil {
		t.Fatalf("Regrade: %v", err)
	}
	after, err := report.ReadRunResult(filepath.Join(outDir, "probe", "run-1", "result.json"))
	if err != nil {
		t.Fatalf("read regraded result: %v", err)
	}
	var fileOutcomeDetail string
	for _, g := range after.Graders {
		if g.Type == "file_exists" {
			fileOutcomeDetail = g.Detail
		}
	}
	if after.Passed || !strings.Contains(fileOutcomeDetail, "kept scaffold") {
		t.Errorf("regraded result = %+v, want the file_exists grader failed with the kept-scaffold detail", after)
	}
}

func TestRegrade_ResolvesTheTempDirPlaceholderOfAPromotedBaseline(t *testing.T) {
	fileGrader := "---\ntype: file_exists\npath: 'hello.go'\n---\n"
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/f.md": fileGrader})
	outDir := t.TempDir()
	recorded := recordRun(t, evalsDir, outDir)
	scaffold, err := os.MkdirTemp("", "ldd-eval-kept-")
	if err != nil {
		t.Fatalf("make scaffold: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(scaffold) })
	if err := os.WriteFile(filepath.Join(scaffold, "hello.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatalf("write scaffold file: %v", err)
	}
	recorded.ScaffoldDir = "$TMPDIR/" + filepath.Base(scaffold)
	if err := report.WriteJSON(filepath.Join(outDir, "probe", "run-1", "result.json"), recorded); err != nil {
		t.Fatalf("write promoted result: %v", err)
	}
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := r.Regrade(context.Background()); err != nil {
		t.Fatalf("Regrade: %v", err)
	}
	after, err := report.ReadRunResult(filepath.Join(outDir, "probe", "run-1", "result.json"))
	if err != nil {
		t.Fatalf("read regraded result: %v", err)
	}
	if !after.Passed {
		t.Errorf("regraded result = %+v, want the file_exists grader to read the kept scaffold under the system temp dir", after)
	}
}

func TestRegrade_SkipsRunStillInFlight(t *testing.T) {
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": passingGrader})
	outDir := t.TempDir()
	recordRun(t, evalsDir, outDir)
	// A second run has started: its trace is being written but result.json is not there yet.
	inFlight := filepath.Join(outDir, "probe", "run-2")
	if err := os.MkdirAll(inFlight, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(inFlight, "trace.jsonl"), []byte(doneTrace), 0o600); err != nil {
		t.Fatalf("write trace: %v", err)
	}
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	agg, err := r.Regrade(context.Background())
	if err != nil {
		t.Fatalf("Regrade: %v", err)
	}
	if len(agg.Cases) != 1 || len(agg.Cases[0].Results) != 1 || agg.Cases[0].Results[0].Run != 1 {
		t.Errorf("aggregate = %+v, want exactly the finished run-1 regraded", agg)
	}
	if _, err := os.Stat(filepath.Join(inFlight, "result.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("in-flight run must be left alone, stat result.json err = %v", err)
	}
}

// recordResult writes a finished run-1 of the probe case by hand.
func recordResult(t *testing.T, outDir string, res report.RunResult) string {
	t.Helper()
	path := filepath.Join(outDir, "probe", "run-1", "result.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := report.WriteJSON(path, res); err != nil {
		t.Fatalf("write recorded result: %v", err)
	}
	return path
}

func TestRun_ResumeRefusesAnotherEffortBeforeAnyAgentRuns(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "agent-ran")
	fakeClaude(t, "#!/bin/bash\ntouch "+marker+"\n")
	// The mismatch is in the second case; the first must not run either.
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{
		"prompt.md": promptWithModel, "graders/g.md": passingGrader,
		"../another/prompt.md": "---\nruns: 1\n---\nGo.\n", "../another/graders/g.md": passingGrader,
	})
	for _, recorded := range []effort.Level{effort.Medium, ""} {
		outDir := t.TempDir()
		recordResult(t, outDir, report.RunResult{Case: "probe", Run: 1, Effort: recorded, Passed: true})
		r, err := runner.New(runner.Options{EvalsDir: evalsDir, PluginDir: filepath.Dir(evalsDir), OutDir: outDir, Threshold: 1, Resume: true, Effort: "high"})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		_, err = r.Run(context.Background())
		if !errors.Is(err, runner.ErrEffortMismatch) || !strings.Contains(err.Error(), "effort: "+recorded.String()) {
			t.Errorf("Run over a result with effort %q: error = %v, want ErrEffortMismatch naming the level", string(recorded), err)
		}
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an agent ran before the mismatch was reported (stat err = %v)", err)
	}
}

func TestRegrade_CarriesTheRecordedEffort(t *testing.T) {
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": passingGrader})
	// The empty level is a result recorded before the runner pinned one.
	for _, recorded := range []effort.Level{effort.XHigh, ""} {
		outDir := t.TempDir()
		res := recordRun(t, evalsDir, outDir)
		res.Effort = recorded
		path := recordResult(t, outDir, res)
		r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if _, err := r.Regrade(context.Background()); err != nil {
			t.Fatalf("Regrade of a result with effort %q: %v", string(recorded), err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read regraded result: %v", err)
		}
		after, err := report.ReadRunResult(path)
		if err != nil {
			t.Fatalf("ReadRunResult: %v", err)
		}
		if after.Effort != recorded || strings.Contains(string(raw), `"effort"`) != (recorded != "") {
			t.Errorf("regraded effort = %q, want %q and no key when none was recorded:\n%s", string(after.Effort), string(recorded), raw)
		}
	}
}

func TestRun_ResumeReusesFinishedRunsAndExecutesTheRest(t *testing.T) {
	// runs: 2 — the first is recorded by hand as finished, the second must execute.
	prompt := "---\nname: probe\nruns: 2\nmodel: claude-opus-4-1\ntimeout_seconds: 1\n---\nGo.\n"
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": prompt, "graders/g.md": passingGrader})
	outDir := t.TempDir()
	finished := report.RunResult{Case: "probe", Run: 1, Model: "recorded", Effort: effort.Default, CostUSD: 9, NumTurns: 7, Passed: true}
	recordResult(t, outDir, finished)
	catTrace(t, doneTrace)
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, PluginDir: filepath.Dir(evalsDir), OutDir: outDir, Threshold: 1, Resume: true})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	agg, err := r.Run(context.Background())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(agg.Cases) != 1 || len(agg.Cases[0].Results) != 2 {
		t.Fatalf("aggregate = %+v, want one case with two runs", agg)
	}
	got := agg.Cases[0].Results
	if got[0].Model != "recorded" || got[0].CostUSD != 9 || got[0].NumTurns != 7 {
		t.Errorf("run-1 = %+v, want the recorded result reused untouched", got[0])
	}
	if got[1].Run != 2 || got[1].CostUSD != 0.5 || got[1].Model != "claude-opus-4-1" {
		t.Errorf("run-2 = %+v, want a fresh execution of the fake claude", got[1])
	}
	if agg.Aggregates.TotalCostUSD != 9.5 {
		t.Errorf("total cost = %v, want reused 9 + fresh 0.5", agg.Aggregates.TotalCostUSD)
	}
}

func TestRegrade_KeepsTheExecutionGraderOfAnAbortedRun(t *testing.T) {
	aborted := `{"type":"assistant","message":{"content":[{"type":"text","text":"DONE"}]}}
{"type":"result","subtype":"error_max_turns","is_error":true,"result":"DONE","total_cost_usd":0.5,"duration_ms":42,"num_turns":120}
`
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": passingGrader})
	outDir := t.TempDir()
	catTrace(t, aborted)
	_, before := runProbe(t, runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	if before.Passed {
		t.Fatalf("setup: an is_error run must fail, got %+v", before)
	}
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := r.Regrade(context.Background()); err != nil {
		t.Fatalf("Regrade: %v", err)
	}
	after, err := report.ReadRunResult(filepath.Join(outDir, "probe", "run-1", "result.json"))
	if err != nil {
		t.Fatalf("read regraded result: %v", err)
	}
	if after.Passed || len(after.Graders) != 2 || after.Graders[0].Type != "execution" || after.Graders[0].Passed {
		t.Errorf("regraded result = %+v, want the failing execution grader kept ahead of the case graders", after)
	}
}

func TestRegrade_ErrorWithoutRecordedRuns(t *testing.T) {
	t.Parallel()
	evalsDir := evalsWithCase(t, "true\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": passingGrader})
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: t.TempDir(), Threshold: 1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := r.Regrade(context.Background()); !errors.Is(err, runner.ErrNoRuns) {
		t.Fatalf("Regrade error = %v, want ErrNoRuns", err)
	}
}
