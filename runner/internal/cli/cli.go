// Package cli parses the ldd-eval command line and maps runner outcomes to
// exit codes: 0 every case meets the threshold, 1 otherwise, 2 budget
// exceeded, 3 usage or infrastructure error.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/weka/ldd-evals/runner/internal/grade"
	"github.com/weka/ldd-evals/runner/internal/runner"
)

// Exit codes.
const (
	ExitPass     = 0
	ExitFail     = 1
	ExitBudget   = 2
	ExitUsage    = 3
	usage        = "usage: ldd-eval run --plugin-dir <dir> [flags] <evals-dir>\n       ldd-eval regrade --out <dir> [flags] <evals-dir>\n       ldd-eval groundedness --out <dir> --tree <dir> [flags] <evals-dir>\n"
	flagsPreface = "flags:\n"
)

// ErrOutRequired is returned when a command that reads a previous run gets no --out.
var ErrOutRequired = errors.New("cli: --out <dir> naming a previous run is required")

// Run parses args (without the program name) and executes the command.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage) // usage text; nothing to do on write failure
		return ExitUsage
	}
	switch args[0] {
	case "run":
		opts, err := parseFlags("run", args[1:], stdout, stderr)
		if err != nil {
			return ExitUsage
		}
		if opts.PluginDir == "" {
			_, _ = fmt.Fprintln(stderr, "ldd-eval:", runner.ErrPluginDirRequired)
			return ExitUsage
		}
		return execute(context.Background(), opts, stderr)
	case "regrade":
		opts, err := parseFlags("regrade", args[1:], stdout, stderr)
		if err != nil {
			return ExitUsage
		}
		return regrade(context.Background(), opts, stderr)
	case "groundedness":
		opts, err := parseFlags("groundedness", args[1:], stdout, stderr)
		if err != nil {
			return ExitUsage
		}
		return checkGroundedness(context.Background(), opts, stderr)
	default:
		_, _ = fmt.Fprint(stderr, usage) // usage text; nothing to do on write failure
		return ExitUsage
	}
}

func execute(ctx context.Context, opts runner.Options, stderr io.Writer) int {
	r, err := runner.New(opts)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ldd-eval:", err)
		return ExitUsage
	}
	_, _ = fmt.Fprintf(opts.Progress, "ldd-eval: %d case(s) -> %s\n", len(r.Cases()), r.OutDir())
	agg, err := r.Run(ctx)
	switch {
	case errors.Is(err, runner.ErrBudgetExceeded):
		_, _ = fmt.Fprintln(stderr, "ldd-eval:", agg.Aborted)
		return ExitBudget
	case err != nil:
		_, _ = fmt.Fprintln(stderr, "ldd-eval:", err)
		return ExitUsage
	case r.Threshold().Met(agg):
		return ExitPass
	default:
		_, _ = fmt.Fprintf(stderr, "ldd-eval: some cases fell below the pass-rate threshold %.2f\n", r.Threshold().Value())
		return ExitFail
	}
}

// regrade re-applies the current graders to the traces recorded under --out.
func regrade(ctx context.Context, opts runner.Options, stderr io.Writer) int {
	if opts.OutDir == "" {
		_, _ = fmt.Fprintln(stderr, "ldd-eval:", ErrOutRequired)
		return ExitUsage
	}
	r, err := runner.New(opts)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ldd-eval:", err)
		return ExitUsage
	}
	_, _ = fmt.Fprintf(opts.Progress, "ldd-eval: regrading %d case(s) under %s\n", len(r.Cases()), r.OutDir())
	agg, err := r.Regrade(ctx)
	switch {
	case err != nil:
		_, _ = fmt.Fprintln(stderr, "ldd-eval:", err)
		return ExitUsage
	case r.Threshold().Met(agg):
		return ExitPass
	default:
		_, _ = fmt.Fprintf(stderr, "ldd-eval: some cases fell below the pass-rate threshold %.2f\n", r.Threshold().Value())
		return ExitFail
	}
}

// checkGroundedness reports the groundedness of recorded reviews. It is a
// metric, so ungrounded citations do not change the exit code.
func checkGroundedness(ctx context.Context, opts runner.Options, stderr io.Writer) int {
	if opts.OutDir == "" {
		_, _ = fmt.Fprintln(stderr, "ldd-eval:", ErrOutRequired)
		return ExitUsage
	}
	r, err := runner.New(opts)
	if err == nil {
		_, err = r.Groundedness(ctx)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ldd-eval:", err)
		return ExitUsage
	}
	return ExitPass
}

func parseFlags(cmd string, args []string, stdout, stderr io.Writer) (runner.Options, error) {
	fs := flag.NewFlagSet("ldd-eval "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opts runner.Options
	fs.StringVar(&opts.CaseGlob, "case", "", "only cases whose name matches this glob")
	fs.StringVar(&opts.Tag, "tag", "", "only cases carrying this tag")
	fs.StringVar(&opts.OutDir, "out", "", "output dir (run: default <evals-dir>/results/<timestamp>; regrade and groundedness: required, a previous run)")
	switch cmd {
	case "groundedness":
		fs.StringVar(&opts.Tree, "tree", "", "the tree that the agent reviewed: a folder that the case's scaffold script filled (required)")
	case "run":
		addRunFlags(fs, &opts)
		addGraderFlags(fs, &opts)
	default:
		addGraderFlags(fs, &opts)
	}
	fs.Usage = func() {
		_, _ = fmt.Fprint(stderr, usage, flagsPreface) // usage text; nothing to do on write failure
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return runner.Options{}, fmt.Errorf("cli: %w", err)
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return runner.Options{}, errors.New("cli: exactly one <evals-dir> is required")
	}
	opts.EvalsDir = fs.Arg(0)
	opts.Progress = stdout
	return opts, nil
}

func addGraderFlags(fs *flag.FlagSet, opts *runner.Options) {
	fs.StringVar(&opts.JudgeModel, "judge-model", grade.DefaultJudgeModel, "model for llm graders")
	fs.StringVar(&opts.PluginDir, "plugin-dir", "", "plugin root passed to claude --plugin-dir (required for run)")
	fs.Float64Var(&opts.Threshold, "threshold", 1.0, "per-case pass rate required for exit 0")
}

func addRunFlags(fs *flag.FlagSet, opts *runner.Options) {
	fs.IntVar(&opts.Runs, "runs", 0, "runs per case (0 = the case's own runs)")
	fs.StringVar(&opts.Model, "model", "", "agent model; overrides the case's model (default: case model, else claude-sonnet-5-6)")
	fs.StringVar(&opts.Effort, "effort", "", "agent effort level: low, medium, high, xhigh or max; overrides the case's effort (default: case effort, else medium)")
	fs.BoolVar(&opts.KeepTemp, "keep-temp", false, "keep the scaffold dirs (path recorded in result.json)")
	fs.BoolVar(&opts.Resume, "resume", false, "reuse runs under --out that already have a result.json; run only the rest")
	fs.Float64Var(&opts.MaxCostUSD, "max-cost-usd", 0, "abort with exit 2 once cumulative cost exceeds this (0 = unlimited)")
}
