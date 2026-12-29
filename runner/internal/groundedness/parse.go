package groundedness

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// reportLine holds the claims of one line of a report. A finding is one line, so
// a quote belongs to the citations of its own line.
type reportLine struct {
	citations []citation
	quotes    []quote
	missing   []string
}

// citation is one file and one span of lines.
type citation struct {
	path        string
	first, last int
	short       bool // the form `:20`, which repeats the last path of the line
	vague       bool // a short form on a line that names several files
	proposed    bool // stands in the fix column, so it can name code that is not written yet
}

func (c citation) String() string {
	if c.first == c.last {
		return fmt.Sprintf("%s:%d", c.path, c.first)
	}
	return fmt.Sprintf("%s:%d-%d", c.path, c.first, c.last)
}

// badRange says why the span is not in a file of n lines, or "" when it is.
func (c citation) badRange(n int) string {
	switch {
	case c.first < 1:
		return "a file starts at line 1"
	case c.first > c.last:
		return "the range ends before it starts"
	case c.last > n:
		return fmt.Sprintf("the file has %d lines", n)
	default:
		return ""
	}
}

// bareName is a file name without an extension.
const bareName = `(?:[\w./~$@-]*/)?(?:\.[a-z][\w-]+|\b(?:Makefile|Dockerfile|Justfile|LICENSE|CODEOWNERS))`

const spans = `\d+(?:[-–]\d+)?(?:, ?\d+(?:[-–]\d+)?)*`

var (
	// citationRe matches `path.ext:12`, `path.ext:12-14,20`, `Makefile:3`, and the short
	// form `:20` that repeats the last path of the line.
	citationRe = regexp.MustCompile("(?:([\\w./~$@\\[\\]-]*\\w\\.[A-Za-z]\\w*|" + bareName + ")|(?:^|[\\s`(,;+]))`?:(" + spans + ")\\b")
	pathRe     = regexp.MustCompile(`[\w./@\[\]-]*\w\.[A-Za-z]\w*`)
)

func parseReport(report string) []reportLine {
	raw := strings.Split(report, "\n")
	lines := make([]reportLine, 0, len(raw))
	for _, text := range raw {
		l := reportLine{citations: parseCitations(text), missing: parseMissing(text)}
		if len(l.citations) > 0 {
			l.quotes = parseQuotes(text)
		}
		lines = append(lines, l)
	}
	return lines
}

func parseCitations(text string) []citation {
	fix := fixStart(text)
	matches := citationRe.FindAllStringSubmatchIndex(text, -1)
	paths := map[string]bool{}
	for _, m := range matches {
		paths[group(text, m, 1)] = true
	}
	delete(paths, "")
	var out []citation
	last := ""
	for _, m := range matches {
		name := strings.TrimPrefix(group(text, m, 1), "...")
		if name != "" {
			last = name
		}
		if last == "" {
			continue
		}
		for _, lines := range strings.Split(group(text, m, 2), ",") {
			c := newCitation(last, strings.TrimSpace(lines))
			c.short = name == ""
			c.vague = c.short && len(paths) > 1
			c.proposed = m[0] >= fix
			out = append(out, c)
		}
	}
	return out
}

func newCitation(path, lines string) citation {
	from, to, isRange := strings.Cut(strings.ReplaceAll(lines, "–", "-"), "-")
	c := citation{path: path, first: atoi(from)}
	c.last = c.first
	if isRange {
		c.last = atoi(to)
	}
	return c
}

// atoi reads digits that a pattern matched, or 0 for none. Atoi returns the
// largest int for a number that is out of range, and no file has that many lines.
func atoi(digits string) int {
	n, _ := strconv.Atoi(digits) // the digits are matched, so only the range can fail
	return n
}

func mentionedFiles(report string, tree Tree) map[string]bool {
	files := map[string]bool{}
	for _, name := range pathRe.FindAllString(report, -1) {
		if tree.has(name) {
			files[name] = true
		}
	}
	return files
}
