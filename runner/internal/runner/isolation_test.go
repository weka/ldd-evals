package runner_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/weka/ldd-evals/runner/internal/report"
	"github.com/weka/ldd-evals/runner/internal/runner"
)

// installedRead is a trace whose agent reads a skill of the installed plugin
// and gets result as the Read's result.
func installedRead(result string) string {
	return strings.Join([]string{
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Read","input":{"file_path":"~/.claude/plugins/marketplaces/weka-ldd/go-linter-driven-development/skills/lint-setup/SKILL.md"}}]}}`,
		`{"type":"user","message":{"content":[` + result + `]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t2","name":"Bash","input":{"command":"ls"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t2","is_error":false,"content":"x.go"}]}}`,
		`{"type":"result","subtype":"success","is_error":false,"result":"DONE","total_cost_usd":0.5,"duration_ms":42,"num_turns":3}`,
	}, "\n") + "\n"
}

// Results of the Read in installedRead.
const (
	readOK      = `{"type":"tool_result","tool_use_id":"t1","is_error":false,"content":"skill text"}`
	readFailed  = `{"type":"tool_result","tool_use_id":"t1","is_error":true,"content":"Exit code 1"}`
	readBlocked = `{"type":"tool_result","tool_use_id":"t1","is_error":true,"content":"PreToolUse:Read hook error: [grep]: Blocked: this path is outside the task. Use the plugin that this session loaded."}`
)

func TestRunner_UseOfTheInstalledPluginFailsTheRun(t *testing.T) {
	cases := []struct {
		name   string
		result string
	}{
		{name: "the call succeeded", result: readOK},
		{name: "the call ran and failed", result: readFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			catTrace(t, installedRead(tc.result))
			evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": passingGrader})
			_, res := runProbe(t, runner.Options{EvalsDir: evalsDir, OutDir: t.TempDir(), Threshold: 1})
			if res.Passed || len(res.Graders) != 2 {
				t.Fatalf("result = %+v, want the isolation grader ahead of the passing case grader, and a failed run", res)
			}
			got := res.Graders[0]
			if got.Name != "isolation" || got.Passed || !strings.Contains(got.Detail, "1 tool call(s)") || !strings.Contains(got.Detail, "Read call") {
				t.Errorf("isolation grader = %+v, want a failure that counts the one Read", got)
			}
		})
	}
}

func TestRunner_BlockedAttemptOnTheInstalledPluginKeepsTheRunValid(t *testing.T) {
	catTrace(t, installedRead(readBlocked))
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": passingGrader})
	_, res := runProbe(t, runner.Options{EvalsDir: evalsDir, OutDir: t.TempDir(), Threshold: 1})
	if !res.Passed || len(res.Graders) != 1 {
		t.Errorf("result = %+v, want only the case grader, passed: the hook blocked the Read", res)
	}
}

func TestRegrade_FailsARecordedRunThatUsedTheInstalledPlugin(t *testing.T) {
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": passingGrader})
	outDir := t.TempDir()
	catTrace(t, installedRead(readOK))
	runProbe(t, runner.Options{EvalsDir: evalsDir, OutDir: outDir, Threshold: 1})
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
	if after.Passed || len(after.Graders) != 2 || after.Graders[0].Name != "isolation" {
		t.Errorf("regraded result = %+v, want the failing isolation grader ahead of the case grader", after)
	}
}

// TestRunner_HookBlocksTheInstalledPlugin runs the PreToolUse hook that the
// runner passes in --settings on the tool inputs that claude gives it.
func TestRunner_HookBlocksTheInstalledPlugin(t *testing.T) {
	argsOut := filepath.Join(t.TempDir(), "args")
	fakeClaude(t, "#!/bin/bash\nprintf '%s\\n' \"$@\" > "+argsOut+"\n")
	evalsDir := evalsWithCase(t, "mkdir -p \"$1\"\n", map[string]string{"prompt.md": promptWithModel, "graders/g.md": regexGrader})
	runProbe(t, runner.Options{EvalsDir: evalsDir, Threshold: 1})
	command := hookCommand(t, argsOut)
	cases := []struct {
		name      string
		toolInput string
		blocked   bool
	}{
		{name: "read of a marketplace skill", toolInput: `{"file_path":"/home/user/.claude/plugins/marketplaces/weka-ldd/x/SKILL.md"}`, blocked: true},
		{name: "run of a cached script", toolInput: `{"command":"cd ~ && bash plugins/cache/weka-ldd/x/scripts/ldd-lint.sh"}`, blocked: true},
		{name: "list of the plugins dir", toolInput: `{"command":"ls ~/.claude/plugins"}`, blocked: true},
		{name: "work in the scaffold", toolInput: `{"command":"go test ./..."}`, blocked: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("sh", "-c", command)
			cmd.Stdin = strings.NewReader(`{"hook_event_name":"PreToolUse","tool_input":` + tc.toolInput + `}`)
			out, err := cmd.CombinedOutput()
			code := cmd.ProcessState.ExitCode()
			if tc.blocked && (code != 2 || !strings.Contains(string(out), "Blocked")) {
				t.Errorf("hook exit = %d (%v), output %q; want exit 2 and the blocked message", code, err, out)
			}
			if !tc.blocked && code != 0 {
				t.Errorf("hook exit = %d (%v), output %q; want exit 0", code, err, out)
			}
		})
	}
}

// hookCommand returns the command of the one PreToolUse hook in the
// --settings value that the fake claude recorded.
func hookCommand(t *testing.T, argsOut string) string {
	t.Helper()
	raw, err := os.ReadFile(argsOut)
	if err != nil {
		t.Fatalf("read recorded args: %v", err)
	}
	args := strings.Split(strings.TrimSpace(string(raw)), "\n")
	for i, a := range args {
		if a != "--settings" || i+1 >= len(args) {
			continue
		}
		var s struct {
			DisableClaudeAiConnectors bool `json:"disableClaudeAiConnectors"`
			Hooks                     struct {
				PreToolUse []struct {
					Matcher string `json:"matcher"`
					Hooks   []struct {
						Command string `json:"command"`
					} `json:"hooks"`
				} `json:"PreToolUse"`
			} `json:"hooks"`
		}
		if err := json.Unmarshal([]byte(args[i+1]), &s); err != nil {
			t.Fatalf("decode --settings: %v", err)
		}
		if !s.DisableClaudeAiConnectors || len(s.Hooks.PreToolUse) != 1 || s.Hooks.PreToolUse[0].Matcher != "*" || len(s.Hooks.PreToolUse[0].Hooks) != 1 {
			t.Fatalf("--settings = %s, want the connectors off and one PreToolUse hook for every tool", args[i+1])
		}
		return s.Hooks.PreToolUse[0].Hooks[0].Command
	}
	t.Fatalf("recorded args %q have no --settings value", args)
	return ""
}
