package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/weka/ldd-evals/runner/internal/effort"
	"github.com/weka/ldd-evals/runner/internal/trace"
)

const (
	filePerm = 0o644
	// killGrace is the time claude has after SIGINT to write its result event
	// and exit before it is killed.
	killGrace      = 10 * time.Second
	scaffoldBudget = 5 * time.Minute
)

// ErrIncompleteTrace is returned when claude exited without a result event.
var ErrIncompleteTrace = errors.New("runner: trace has no result event")

// scaffold runs `<script> <dest>` and saves its combined output as
// <outDir>/scaffold.txt.
func scaffold(ctx context.Context, script, dest, outDir string) error {
	ctx, cancel := context.WithTimeout(ctx, scaffoldBudget)
	defer cancel()
	cmd := exec.CommandContext(ctx, script, dest)
	cmd.Dir = filepath.Dir(script)
	out, err := cmd.CombinedOutput()
	_ = os.WriteFile(filepath.Join(outDir, "scaffold.txt"), out, filePerm) // diagnostic artifact; failure is reported via err below
	if err != nil {
		return fmt.Errorf("scaffold %s: %w: %s", script, err, tail(out))
	}
	return nil
}

// agentSpec is one headless claude invocation.
type agentSpec struct {
	Prompt             string
	PluginDir          string
	Model              string
	Effort             effort.Level
	MaxTurns           int
	Timeout            time.Duration
	AppendSystemPrompt string
	AllowedTools       []string
	WorkDir            string
	OutDir             string
	Env                []string
}

// args renders the exact `claude -p` command line from the runner contract.
func (s agentSpec) args() []string {
	args := []string{
		"-p", s.Prompt,
		"--plugin-dir", s.PluginDir,
		"--output-format", "stream-json",
		"--verbose",
		"--model", s.Model,
		"--effort", string(s.Effort),
		"--permission-mode", "bypassPermissions",
		"--max-turns", strconv.Itoa(s.MaxTurns),
		"--no-session-persistence",
		// The agent under test must not inherit this machine's user-level
		// hooks, plugins or output-style settings; only the scaffold's own
		// project settings apply.
		"--setting-sources", "project,local",
		// Nor this machine's claude.ai account, nor the files of the plugins
		// installed on it: see agentSettings.
		"--settings", agentSettings(),
		"--disallowedTools", "ListAgents",
	}
	if s.AppendSystemPrompt != "" {
		args = append(args, "--append-system-prompt", s.AppendSystemPrompt)
	}
	if len(s.AllowedTools) > 0 {
		args = append(args, "--allowedTools", strings.Join(s.AllowedTools, ","))
	}
	return args
}

// connectorsOffVar turns the claude.ai connectors off in the environment too.
const connectorsOffVar = "ENABLE_CLAUDEAI_MCP_SERVERS=false"

// autoBackgroundVar is the claude setting under which a foreground Agent call
// still running after 120 seconds is turned into a background task and answered
// "Async agent launched". Cloud sessions export it; a developer's shell does not.
const autoBackgroundVar = "CLAUDE_AUTO_BACKGROUND_TASKS"

// effortLevelVar and subagentEffortVar set an effort level from the environment.
// The first wins over --effort and over a plugin's own effort settings, the
// second sets the level of a subagent that names none, so either would make the
// level in result.json wrong.
const (
	effortLevelVar    = "CLAUDE_CODE_EFFORT_LEVEL"
	subagentEffortVar = "CLAUDE_CODE_SUBAGENT_EFFORT"
)

// noBackgroundTasksVar turns off background shells and agents. A headless
// run has no user to read a background task's notice: the notice starts one
// more segment after the report, and the agent answers it, not the task.
const noBackgroundTasksVar = "CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1"

// noInstalledPluginsVar points the plugin scripts' list of installed plugins
// at a path that is not a file, so they find none. --setting-sources keeps this
// machine's plugins out of claude itself, but the scripts read the list from
// disk: without it, the generic plugin hands each language to the plugin
// installed for it, and the run measures that plugin instead.
const noInstalledPluginsVar = "LDD_INSTALLED_PLUGINS=" + os.DevNull

// agentEnv is the environment the agent runs in: the runner's own, then
// noInstalledPluginsVar, then the case's variables, which win over both, with
// IS_SANDBOX=1 added (bypassPermissions is refused for root without it),
// connectorsOffVar and noBackgroundTasksVar added. The strippedVar variables are
// removed from both, so a run measures the plugin's waiting behavior rather
// than the host's, at the effort level the result records.
func agentEnv(environ, caseEnv []string) []string {
	env := make([]string, 0, len(environ)+len(caseEnv)+4)
	for _, kv := range slices.Concat(environ, []string{noInstalledPluginsVar}, caseEnv) {
		if strippedVar(kv) {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "IS_SANDBOX=1", connectorsOffVar, noBackgroundTasksVar)
}

// strippedVar reports whether a KEY=value entry must not reach the agent.
func strippedVar(kv string) bool {
	name, _, _ := strings.Cut(kv, "=")
	switch name {
	case autoBackgroundVar, effortLevelVar, subagentEffortVar:
		return true
	default:
		return false
	}
}

// runAgent executes claude inside WorkDir with agentEnv, streaming stdout to
// <OutDir>/trace.jsonl and stderr to <OutDir>/stderr.txt, then parses the
// trace. On a timeout it returns the trace of the interrupted run with the
// error, so the cost up to its last result event still counts.
func runAgent(ctx context.Context, spec agentSpec) (trace.Trace, error) {
	ctx, cancel := context.WithTimeout(ctx, spec.Timeout)
	defer cancel()
	tracePath := filepath.Join(spec.OutDir, "trace.jsonl")
	traceFile, err := os.Create(tracePath)
	if err != nil {
		return trace.Trace{}, fmt.Errorf("runner: create trace: %w", err)
	}
	// stderr goes to a file, not a pipe: a tool child that outlives claude then
	// cannot hold the run open until WaitDelay.
	stderrPath := filepath.Join(spec.OutDir, "stderr.txt")
	stderrFile, err := os.Create(stderrPath)
	if err != nil {
		_ = traceFile.Close() // empty and unused; the create error is the one to report
		return trace.Trace{}, fmt.Errorf("runner: create stderr file: %w", err)
	}
	cmd := exec.CommandContext(ctx, "claude", spec.args()...)
	cmd.Dir = spec.WorkDir
	cmd.Env = withScaffoldBin(agentEnv(os.Environ(), spec.Env), spec.WorkDir)
	cmd.Stdout, cmd.Stderr = traceFile, stderrFile
	cmd.WaitDelay = killGrace
	// On timeout claude gets SIGINT: it then writes a result event with the
	// cost so far, which SIGTERM and SIGKILL do not give. interrupted stays false
	// when claude exited before the signal, so a finished run is not a timeout.
	var interrupted atomic.Bool
	cmd.Cancel = func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			return fmt.Errorf("runner: interrupt claude: %w", err) // os.ErrProcessDone stays visible to Wait
		}
		interrupted.Store(true)
		return nil
	}
	// claude spawns tool subprocesses in its own process group; the group is
	// killed after claude exits, so no tool outlives the run.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	runErr := cmd.Run()
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // ESRCH when no process of the group is left
	}
	_ = traceFile.Close()                // flushed by the kernel on close; parse below reopens it
	_ = stderrFile.Close()               // diagnostic artifact
	stderr, _ := os.ReadFile(stderrPath) // an unreadable file only empties the error's tail
	timedOut := interrupted.Load() && errors.Is(ctx.Err(), context.DeadlineExceeded)
	return parseAgentTrace(timedOut, tracePath, runErr, stderr)
}

func parseAgentTrace(timedOut bool, tracePath string, runErr error, stderr []byte) (trace.Trace, error) {
	tr, perr := trace.ParseFile(tracePath)
	switch {
	case timedOut && perr == nil && tr.EndsWithResult():
		return tr, fmt.Errorf("runner: claude timed out: %w", context.DeadlineExceeded)
	case timedOut && perr == nil && tr.Complete():
		return tr, fmt.Errorf("runner: claude timed out; the cost after its last result event is not counted: %w", context.DeadlineExceeded)
	case timedOut:
		return trace.Trace{}, fmt.Errorf("runner: claude timed out and wrote no result event, so its cost is not counted: %w", context.DeadlineExceeded)
	case perr != nil:
		return trace.Trace{}, fmt.Errorf("runner: %w", perr)
	case !tr.Complete():
		return trace.Trace{}, fmt.Errorf("%w (exit: %v): %s", ErrIncompleteTrace, runErr, tail(stderr))
	}
	return tr, nil
}

func tail(b []byte) string {
	const keep = 800
	s := strings.TrimSpace(string(b))
	if len(s) > keep {
		return "…" + s[len(s)-keep:]
	}
	return s
}
