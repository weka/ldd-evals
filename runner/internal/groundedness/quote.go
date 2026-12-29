package groundedness

import (
	"regexp"
	"slices"
	"strings"
)

// quote is code in backticks on the line of a finding.
type quote struct {
	raw     string
	comment bool
	// opens is true for the code that opens the evidence, where a report puts
	// the code it read. Code in the middle of a sentence can be an example or a
	// mutant, so its absence from the file proves nothing.
	opens bool
	line  int // the line in `code` (151); 0 when the report gives none
}

var (
	ownLineRe   = regexp.MustCompile(`^ \((?:line )?(\d+)\)`)
	commentRe   = regexp.MustCompile(`^(//|# |/\*|"""|''')`)
	statementRe = regexp.MustCompile(`\s.*[=<>{}]|[=<>{}].*\s|&&|\|\||^(func|def|function|class|type|const|let|var|export)\s`)
	notCodeRe   = regexp.MustCompile(`^(grep|find|rg|git|go (test|run|build)|task|npm|npx|wc|ls|cat)\s|\\$|\bX\b|\(-`)
	proposalRe  = regexp.MustCompile(`→|(?i:\b(fix|rewrite|extract|replace|introduce|helper|instead|cheaper alternative|should|could|add|proposed|example|rule['’]s own)\b)`)
	trimRe      = regexp.MustCompile(`\bTRIM\b`)
	effortRe    = regexp.MustCompile(`^[\s*]*(S|M|L|XL)\b(.{0,12}|[\s*]*\x60?\[cluster.*)$`)
	leadRe      = regexp.MustCompile("(?i)(?:^|\\|)(?:\\[[^\\]]*\\]|\\([^)]*\\)|`[^`]*`|R\\d+|Q\\d+|SUPPRESS|critic|hunter|floor|godoc|jsdoc|docstring|comment|the|delete|trim|in-body|only|and|[\\s*_:,.+/&;–—-])*$")
	hasWordRe   = regexp.MustCompile(`\w`)
	elisionRe   = regexp.MustCompile(`…|\.\.\.`)
	// A marker stands at the start or the end of a line. In a comment that a report
	// puts on one line, the markers of the later lines, or a "/" for the
	// line break, stand between words.
	lineMarkRe   = regexp.MustCompile(`(?m)^[ \t]*(?://+|/\*+|\*+/|[*#]+(?:[ \t]|$))|\*+/[ \t]*$`)
	joinedMarkRe = regexp.MustCompile(`(?:\s(?:/+|#+))+\s`)
	blockMarkRe  = regexp.MustCompile(`\s\*+\s`)
	spaceRe      = regexp.MustCompile(`(?:;?\s)+|;$`)
	symbolRe     = regexp.MustCompile(` ?([^\w ]) ?`)
	wordRe       = regexp.MustCompile(`[A-Za-z_]{3,}`)
)

// parseQuotes reads the code in the evidence of a finding.
func parseQuotes(text string) []quote {
	var out []quote
	text = text[:evidenceEnd(text)]
	for _, sp := range codeSpans(text) {
		q := quote{raw: strings.ReplaceAll(sp.code(text), `\|`, "|"), opens: leadRe.MatchString(text[:sp.start])}
		q.comment = commentRe.MatchString(q.raw)
		if m := ownLineRe.FindStringSubmatch(text[sp.end:]); m != nil {
			q.line = atoi(m[1])
		}
		if q.isCode() {
			out = append(out, q)
		}
	}
	return out
}

// isCode tells a quote from a name, a command and a cited path in backticks.
func (q quote) isCode() bool {
	if citationRe.MatchString(q.raw) || notCodeRe.MatchString(q.raw) {
		return false
	}
	return q.comment || statementRe.MatchString(q.raw)
}

// fixStart returns where the fix column of a finding starts, or the end of a
// text without one.
func fixStart(text string) int {
	cells := evidenceCells(text)
	return cells[len(cells)-1].end
}

// evidenceEnd returns the end of the part of a finding that describes the code
// as it is. A sentence proposes a change from its first proposal word on.
func evidenceEnd(text string) int {
	end := fixStart(text)
	if loc := proposalRe.FindStringIndex(prose(text[:end])); loc != nil {
		return loc[0]
	}
	return end
}

// evidenceCells drops the columns that propose. The columns of a finding are
// anchor, evidence, fix and effort. Three columns without an effort can also be
// anchor, verdict and evidence, so the last of them stays.
func evidenceCells(text string) []span {
	cells := splitCells(text)
	n := len(cells)
	hasEffort := n > 2 && effortRe.MatchString(text[cells[n-1].start:cells[n-1].end])
	if hasEffort {
		n--
	}
	if n > 3 || n > 2 && hasEffort {
		n--
	}
	isTrim := func(c span) bool { return trimRe.MatchString(text[c.start:c.end]) }
	if i := slices.IndexFunc(cells[:n], isTrim); i >= 0 {
		n = i + 1 // the next column holds the shorter comment
	}
	return cells[:n]
}

// prose blanks the code and the paths of a text and keeps every offset, so a
// word such as "should" in a quote or "helper" in a path proposes nothing.
func prose(text string) string {
	blank := func(s string) string { return strings.Repeat(" ", len(s)) }
	for _, sp := range codeSpans(text) {
		text = text[:sp.start] + blank(text[sp.start:sp.end]) + text[sp.end:]
	}
	return pathRe.ReplaceAllStringFunc(text, blank)
}

// splitCells splits a line at each "|" that is not escaped and not in code. It
// leaves out the empty cells at the two edges of a table row.
func splitCells(text string) []span {
	code := codeSpans(text)
	var cells []span
	start := 0
	for i := range len(text) {
		inCode := func(s span) bool { return s.holds(span{i, i + 1}) }
		if text[i] == '|' && (i == 0 || text[i-1] != '\\') && !slices.ContainsFunc(code, inCode) {
			cells = append(cells, span{start, i})
			start = i + 1
		}
	}
	cells = append(cells, span{start, len(text)})
	if len(cells) > 1 && isBlank(text, cells[0]) {
		cells = cells[1:]
	}
	if n := len(cells); n > 1 && isBlank(text, cells[n-1]) {
		cells = cells[:n-1]
	}
	return cells
}

func isBlank(text string, c span) bool { return strings.TrimSpace(text[c.start:c.end]) == "" }

// hasWord reports whether the quote says anything: `{ ... }` is in most files.
func (q quote) hasWord() bool { return hasWordRe.MatchString(q.raw) }

func (q quote) parts() []string {
	var parts []string
	for _, p := range elisionRe.Split(q.raw, -1) {
		if p = q.squash(p); p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}

// standsIn reports whether the parts of the quote appear in text in order.
func (q quote) standsIn(text string) bool {
	text = q.squash(text)
	for _, part := range q.parts() {
		i := strings.Index(text, part)
		if i < 0 {
			return false
		}
		text = text[i+len(part):]
	}
	return true
}

// abridges reports whether every word of the quote is in text. A report often
// shortens code to one line, and such a form cannot be compared word for word.
func (q quote) abridges(text string) bool {
	text = strings.ToLower(text)
	for _, w := range wordRe.FindAllString(strings.ToLower(q.raw), -1) {
		if !strings.Contains(text, w) {
			return false
		}
	}
	return true
}

// touches reports whether a part of the quote starts on the first of the lines.
func (q quote) touches(lines []string) bool {
	text := q.squash(strings.Join(lines, "\n"))
	end := max(len(q.squash(lines[0])), 1)
	for _, part := range q.parts() {
		if i := strings.Index(text, part); i >= 0 && i < end {
			return true
		}
	}
	return false
}

// squash drops what a report changes when it puts code on one line: the
// amount of white space, the semicolons that end statements and the markers of
// a comment. It keeps operators and the gap between two words, so neither
// `a * b` nor `ab` is a quote of `a / b`. The text of the file
// goes through the squash of the quote, so both lose the same things.
func (q quote) squash(s string) string {
	s = strings.TrimRight(strings.ReplaceAll(s, `\n`, "\n"), " .,:/*\"'")
	s = lineMarkRe.ReplaceAllString(s, "")
	switch {
	case strings.HasPrefix(q.raw, "/*"):
		s = blockMarkRe.ReplaceAllString(s, " ")
	case q.comment:
		s = joinedMarkRe.ReplaceAllString(s, " ")
	}
	s = strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
	return symbolRe.ReplaceAllString(s, "$1")
}
