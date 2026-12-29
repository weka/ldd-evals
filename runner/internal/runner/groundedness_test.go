package runner_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/weka/ldd-evals/runner/internal/groundedness"
	"github.com/weka/ldd-evals/runner/internal/report"
	"github.com/weka/ldd-evals/runner/internal/runner"
)

const (
	reviewPrompt = "---\nname: probe\nruns: 1\ntags: [cheap, review]\n---\nReview.\n"
	// reviewTrace cites line 1, which exists, and line 9, which does not.
	reviewTrace = `{"type":"result","subtype":"success","is_error":false,"result":"DONE\na.go:1 | x\na.go:9 | y","total_cost_usd":0.5,"duration_ms":42,"num_turns":3}` + "\n"
	scaffoldA   = "mkdir -p \"$1\"\nprintf 'package a\\n' > \"$1/a.go\"\n"
)

func reviewSuite(t *testing.T, prompt string) string {
	t.Helper()
	return evalsWithCase(t, scaffoldA, map[string]string{"prompt.md": prompt, "graders/g.md": passingGrader})
}

func wantOneOfTwo(t *testing.T, got *groundedness.Result) {
	t.Helper()
	want := groundedness.Counts{Checked: 2, Grounded: 1, Ungrounded: 1}
	if got == nil || got.Counts != want || len(got.Items) != 1 || got.Items[0].Claim != "a.go:9" {
		t.Errorf("Groundedness = %+v, want %+v with a.go:9 ungrounded", got, want)
	}
}

func TestRun_ReportsGroundednessAndKeepsTheVerdict(t *testing.T) {
	catTrace(t, reviewTrace)
	agg, res := runProbe(t, runner.Options{EvalsDir: reviewSuite(t, reviewPrompt), OutDir: t.TempDir(), Threshold: 1})
	wantOneOfTwo(t, res.Groundedness)
	if !res.Passed || len(res.Graders) != 1 {
		t.Errorf("result = %+v, want a pass from the one grader: groundedness is not a grader", res)
	}
	if sum := agg.Cases[0].Groundedness; sum == nil || sum.Ungrounded != 1 {
		t.Errorf("case groundedness = %+v, want the counts of its run", sum)
	}
}

func TestRun_ChecksTheTreeThatTheAgentGot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	if err := os.WriteFile(path, []byte(reviewTrace), 0o600); err != nil {
		t.Fatalf("write trace: %v", err)
	}
	fakeClaude(t, "#!/bin/bash\nseq 20 > a.go\ncat "+path+"\n") // the agent makes a.go longer
	_, res := runProbe(t, runner.Options{EvalsDir: reviewSuite(t, reviewPrompt), OutDir: t.TempDir(), Threshold: 1})
	wantOneOfTwo(t, res.Groundedness)
}

func TestRun_NoGroundednessForACaseThatIsNotAReview(t *testing.T) {
	catTrace(t, reviewTrace)
	agg, res := runProbe(t, runner.Options{EvalsDir: reviewSuite(t, promptWithModel), OutDir: t.TempDir(), Threshold: 1})
	if res.Groundedness != nil || agg.Cases[0].Groundedness != nil {
		t.Errorf("Groundedness = %+v, want none", res.Groundedness)
	}
}

func TestRegrade_KeepsTheRecordedGroundednessWithoutAScaffold(t *testing.T) {
	catTrace(t, reviewTrace)
	evalsDir, outDir := reviewSuite(t, reviewPrompt), t.TempDir()
	runProbe(t, runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	wantOneOfTwo(t, regradeProbe(t, evalsDir, outDir).Groundedness)
}

func TestRegrade_ChecksGroundednessAgainstAKeptScaffold(t *testing.T) {
	catTrace(t, reviewTrace)
	evalsDir, outDir := reviewSuite(t, reviewPrompt), t.TempDir()
	_, res := runProbe(t, runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1, KeepTemp: true})
	t.Cleanup(func() { _ = os.RemoveAll(res.ScaffoldDir) })
	res.Groundedness = nil // as in a result recorded before the metric existed
	if err := report.WriteJSON(filepath.Join(outDir, "probe", "run-1", "result.json"), res); err != nil {
		t.Fatalf("write result: %v", err)
	}
	wantOneOfTwo(t, regradeProbe(t, evalsDir, outDir).Groundedness)
}

func regradeProbe(t *testing.T, evalsDir, outDir string) report.RunResult {
	t.Helper()
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	agg, err := r.Regrade(context.Background())
	if err != nil {
		t.Fatalf("Regrade: %v", err)
	}
	return agg.Cases[0].Results[0]
}

func TestGroundedness_ReadsRecordedRunsAndWritesNothing(t *testing.T) {
	catTrace(t, reviewTrace)
	evalsDir, outDir, tree := reviewSuite(t, reviewPrompt), t.TempDir(), t.TempDir()
	runProbe(t, runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
	if err := os.WriteFile(filepath.Join(tree, "a.go"), []byte(strings.Repeat("x\n", 9)), 0o600); err != nil {
		t.Fatalf("write tree: %v", err)
	}
	resultPath := filepath.Join(outDir, "probe", "run-1", "result.json")
	before, err := os.ReadFile(resultPath)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	var out strings.Builder
	r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: outDir, Tree: tree, Progress: &out})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got, err := r.Groundedness(context.Background())
	if want := (groundedness.Counts{Checked: 2, Grounded: 2}); err != nil || got != want {
		t.Errorf("Groundedness = %+v, %v, want %+v from the named tree", got, err, want)
	}
	if !strings.Contains(out.String(), "probe run-1: groundedness: 2 of 2") || !strings.Contains(out.String(), "total over 1 review runs") {
		t.Errorf("output = %q", out.String())
	}
	if after, err := os.ReadFile(resultPath); err != nil || string(after) != string(before) {
		t.Errorf("result.json changed: %v", err)
	}
}

func TestGroundedness_Errors(t *testing.T) {
	evalsDir := reviewSuite(t, reviewPrompt)
	cases := []struct {
		name string
		tree string
		want error
	}{
		{name: "no tree", want: runner.ErrTreeRequired},
		{name: "tree does not exist", tree: filepath.Join(evalsDir, "none"), want: os.ErrNotExist},
		{name: "no recorded runs", tree: evalsDir, want: runner.ErrNoReviews},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := runner.New(runner.Options{EvalsDir: evalsDir, OutDir: t.TempDir(), Tree: tc.tree})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			if _, err := r.Groundedness(context.Background()); !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}
