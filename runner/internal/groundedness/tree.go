package groundedness

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/weka/ldd-evals/runner/internal/grade"
)

// lineOffset is how far a quote may stand from the cited line. A report often
// cites the declaration and quotes the comment above it or the first statement below.
const lineOffset = 5

// Tree is a snapshot of the text files that the agent reviewed. It holds the
// content, so a later edit of the directory does not change a verdict.
type Tree struct {
	files map[string][]string // slash path relative to the root -> lines
}

// ReadTree loads the files under root, without the directories that no grader
// reads (see grade.SkipDir).
func ReadTree(root string) (Tree, error) {
	t := Tree{files: map[string][]string{}}
	walk := func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("walk %s: %w", p, err)
		}
		if d.IsDir() {
			return grade.SkipDir(root, p, d)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return t.add(root, p)
	}
	if err := filepath.WalkDir(root, walk); err != nil {
		return Tree{}, fmt.Errorf("groundedness: read tree: %w", err)
	}
	return t, nil
}

func (t Tree) add(root, p string) error {
	data, err := os.ReadFile(p)
	if err != nil {
		return fmt.Errorf("read %s: %w", p, err)
	}
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return fmt.Errorf("relative path of %s: %w", p, err)
	}
	t.files[filepath.ToSlash(rel)] = splitLines(string(data))
	return nil
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func (t Tree) has(name string) bool {
	_, ok := t.files[path.Clean(relative(name))]
	return ok
}

// lookup returns the files that a cited name can mean: the exact path, else
// every file whose path ends with the name. A path into the scaffold of the
// agent names one file only.
func (t Tree) lookup(name string) []string {
	if t.has(name) {
		return []string{path.Clean(relative(name))}
	}
	if relative(name) != name {
		return nil
	}
	clean := path.Clean(name)
	var found []string
	for p := range t.files {
		if strings.HasSuffix(p, "/"+clean) {
			found = append(found, p)
		}
	}
	slices.Sort(found)
	return found
}

// scaffoldRe matches a path into the temp folder that the runner makes for one
// run of a case, ldd-eval-<case>-<number>. The runner also makes such folders
// for the copy of the plugin and for the Go tools.
var (
	scaffoldRe = regexp.MustCompile(`^[/$~].*?/ldd-eval-[^/]+/`)
	runnerRe   = regexp.MustCompile(`/ldd-eval-(?:plugin|gobin)-\d+/$`)
)

// relative turns a path into the agent's scaffold into a path of the tree. It
// returns every other name as it is.
func relative(name string) string {
	root := scaffoldRe.FindString(name)
	if runnerRe.MatchString(root) {
		return name
	}
	return name[len(root):]
}

// outsideTree reports whether a name points out of the reviewed tree, such as
// a rule file of the plugin.
func outsideTree(name string) bool {
	name = relative(name)
	return strings.HasPrefix(name, "/") || strings.HasPrefix(name, "~") || strings.HasPrefix(name, "../") || strings.HasPrefix(name, "$")
}

func (t Tree) lineCount(p string) int { return len(t.files[p]) }

func (t Tree) text(p string) string { return strings.Join(t.files[p], "\n") }

// quotedNear reports whether the file holds the quote and a part of it starts
// near the cited lines, or near the line that the report gives the quote itself.
func (t Tree) quotedNear(q quote, s spot) bool {
	if !q.standsIn(t.text(s.path)) {
		return false
	}
	return t.touchesNear(q, s) || q.line > 0 && t.touchesNear(q, spot{path: s.path, first: q.line, last: q.line})
}

func (t Tree) touchesNear(q quote, s spot) bool {
	lines := t.files[s.path]
	from := min(max(s.first-1-lineOffset, 0), len(lines))
	to := min(s.last+lineOffset, len(lines))
	for i := from; i < to; i++ {
		if q.touches(lines[i:]) {
			return true
		}
	}
	return false
}

// holds reports whether any file of the tree holds the quote.
func (t Tree) holds(q quote) bool {
	for p := range t.files {
		if q.standsIn(t.text(p)) {
			return true
		}
	}
	return false
}

// isFileName tells a file name from a host name: it has a folder, no extension,
// or an extension that a file of the tree has.
func (t Tree) isFileName(name string) bool {
	if strings.Contains(name, "/") || strings.LastIndex(name, ".") <= 0 {
		return true
	}
	for p := range t.files {
		if path.Ext(p) == path.Ext(name) {
			return true
		}
	}
	return false
}
