package runner

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/weka/ldd-evals/runner/internal/evalcase"
	"github.com/weka/ldd-evals/runner/internal/groundedness"
	"github.com/weka/ldd-evals/runner/internal/trace"
)

// ErrTreeRequired is returned by Groundedness when no reviewed tree was named.
var ErrTreeRequired = errors.New("runner: --tree is required for groundedness")

// ErrNoReviews is returned by Groundedness when the output directory holds no
// trace for any selected review case.
var ErrNoReviews = errors.New("runner: no recorded review runs")

// groundednessCheck reads the tree now and returns the check of the report that
// the trace ends with. A live run calls it before the agent starts, so the
// report is compared with the tree that the agent got. For a case that is not
// a review, or a tree that cannot be read, the check returns nil.
func (r *Runner) groundednessCheck(c evalcase.Case, dir string) func(trace.Trace) *groundedness.Result {
	none := func(trace.Trace) *groundedness.Result { return nil }
	if !c.IsReview() {
		return none
	}
	tree, err := groundedness.ReadTree(dir)
	if err != nil {
		r.logf("%s: groundedness is not reported: %v", c.Name, err)
		return none
	}
	return func(tr trace.Trace) *groundedness.Result {
		res := groundedness.Check(tr.LastMessage(), tree)
		return &res
	}
}

// Groundedness checks the reports recorded under OutDir against Options.Tree
// and prints the counts and each ungrounded citation. It runs no grader and
// writes no file, so it is free and leaves a baseline as it is.
func (r *Runner) Groundedness(_ context.Context) (groundedness.Counts, error) {
	if r.opts.Tree == "" {
		return groundedness.Counts{}, ErrTreeRequired
	}
	tree, err := groundedness.ReadTree(r.opts.Tree)
	if err != nil {
		return groundedness.Counts{}, fmt.Errorf("runner: %w", err)
	}
	var total groundedness.Counts
	runs := 0
	for _, c := range r.cases {
		if !c.IsReview() {
			continue
		}
		dirs, err := recordedRuns(filepath.Join(r.opts.OutDir, c.Name))
		if err != nil {
			return groundedness.Counts{}, err
		}
		for _, dir := range dirs {
			counts, err := r.printGroundedness(c.Name, dir, tree)
			if err != nil {
				return groundedness.Counts{}, err
			}
			total = total.Plus(counts)
		}
		runs += len(dirs)
	}
	if runs == 0 {
		return groundedness.Counts{}, fmt.Errorf("%w: under %s", ErrNoReviews, r.opts.OutDir)
	}
	r.logf("total over %d review runs: %s", runs, total)
	return total, nil
}

func (r *Runner) printGroundedness(name, dir string, tree groundedness.Tree) (groundedness.Counts, error) {
	tr, err := trace.ParseFile(filepath.Join(dir, "trace.jsonl"))
	if err != nil {
		return groundedness.Counts{}, fmt.Errorf("runner: %w", err)
	}
	res := groundedness.Check(tr.LastMessage(), tree)
	r.logf("%s %s: %s", name, filepath.Base(dir), res.Counts)
	for _, item := range res.Items {
		r.logf("  %s", item)
	}
	return res.Counts, nil
}
