package runner

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/weka/ldd-evals/runner/internal/grade"
	"github.com/weka/ldd-evals/runner/internal/trace"
)

// installedPluginPaths matches a path into the plugins that this machine
// installed under ~/.claude/plugins: the marketplace clones and the cache.
// A run measures only the plugin it passes to --plugin-dir, so the agent must
// not read or run a file from an installed copy. The hook and the trace check
// use this one pattern, as a POSIX extended regular expression and as an RE2
// expression.
const installedPluginPaths = `\.claude/plugins|plugins/(marketplaces|cache)/`

var installedPluginRE = regexp.MustCompile(installedPluginPaths)

// blockedMessage is what the agent reads when the hook blocks a call.
const blockedMessage = "Blocked: this path is outside the task. Use the plugin that this session loaded."

// agentSettings is the JSON for --settings. It keeps this machine's claude.ai
// account out of the agent session: its connectors, synced skills and plugins,
// and the other local sessions. A trace is committed evidence, and none of
// these may reach it. Its PreToolUse hook blocks every tool call whose input
// names installedPluginPaths.
func agentSettings() string {
	hook := "grep -qE '" + installedPluginPaths + "' && { echo '" + blockedMessage + "' >&2; exit 2; }; exit 0"
	settings := claudeSettings{
		DisableClaudeAiConnectors: true,
		CrossSessionInbound:       "refuse",
		Hooks: hookSettings{PreToolUse: []hookMatcher{{
			Matcher: "*",
			Hooks:   []hookCommand{{Type: "command", Command: hook}},
		}}},
	}
	var out strings.Builder
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false) // keep "&&" and ">&2" readable in a recorded command line
	_ = enc.Encode(settings) // a struct of strings and bools always encodes
	return strings.TrimSuffix(out.String(), "\n")
}

// claudeSettings is the part of claude's settings file that agentSettings sets.
type claudeSettings struct {
	DisableClaudeAiConnectors bool         `json:"disableClaudeAiConnectors"`
	SyncClaudeAiSkills        bool         `json:"syncClaudeAiSkills"`
	SyncClaudeAiPlugins       bool         `json:"syncClaudeAiPlugins"`
	CrossSessionInbound       string       `json:"crossSessionInbound"`
	Hooks                     hookSettings `json:"hooks"`
}

type hookSettings struct {
	PreToolUse []hookMatcher `json:"PreToolUse"`
}

type hookMatcher struct {
	Matcher string        `json:"matcher"`
	Hooks   []hookCommand `json:"hooks"`
}

type hookCommand struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

// isolationOutcome is the synthetic failing grader for a run whose agent read
// or ran a file of an installed plugin: a tool call that names
// installedPluginPaths and that the hook did not block. Such a run does not
// measure the plugin under test. A call that ran and failed still counts: an
// installed script that exits 1 has run. The live run and regrade both derive
// it from the trace.
func isolationOutcome(tr trace.Trace) (grade.Outcome, bool) {
	used := 0
	first := ""
	for _, c := range tr.ToolCalls() {
		if strings.Contains(c.Error, blockedMessage) || !installedPluginRE.MatchString(c.Input) {
			continue
		}
		if used == 0 {
			first = c.Name
		}
		used++
	}
	if used == 0 {
		return grade.Outcome{}, false
	}
	return grade.Outcome{
		Name: "isolation",
		Type: "isolation",
		Detail: fmt.Sprintf("the run is not valid: %d tool call(s) used the plugin installed under ~/.claude/plugins, "+
			"not the plugin under test (the first is a %s call)", used, first),
	}, true
}
