// Package effort holds the reasoning effort level an agent runs at.
package effort

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Level is a value of claude's --effort flag. The zero value means that no
// level was chosen, or that a result recorded none.
type Level string

// The levels claude accepts. A level name does not stand for the same amount
// of reasoning on two models.
const (
	Low    Level = "low"
	Medium Level = "medium"
	High   Level = "high"
	XHigh  Level = "xhigh"
	Max    Level = "max"
)

// Default is the level of a run that chooses none: the default of
// claude-sonnet-5, which the baselines recorded without a level ran on.
const Default = High

// levelVar and subagentLevelVar set an effort level from the environment. The
// first wins over --effort and over a plugin's own effort settings, the second
// sets the level of a subagent that names none.
const (
	levelVar         = "CLAUDE_CODE_EFFORT_LEVEL"
	subagentLevelVar = "CLAUDE_CODE_SUBAGENT_EFFORT"
)

// WithoutOverrides returns a copy of the KEY=value entries without the
// variables that would override the --effort a claude process is started with.
func WithoutOverrides(environ []string) []string {
	return slices.DeleteFunc(slices.Clone(environ), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == levelVar || name == subagentLevelVar
	})
}

// ErrUnknownLevel is returned for a level that claude does not accept.
var ErrUnknownLevel = errors.New("effort: level must be low, medium, high, xhigh or max")

// Parse validates a level name; an empty name is the zero Level.
func Parse(name string) (Level, error) {
	switch l := Level(strings.TrimSpace(name)); l {
	case "", Low, Medium, High, XHigh, Max:
		return l, nil
	default:
		return "", fmt.Errorf("%w: got %q", ErrUnknownLevel, name)
	}
}

// String names the level for messages.
func (l Level) String() string {
	if l == "" {
		return "not recorded"
	}
	return string(l)
}
