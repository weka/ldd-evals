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
	codeSpanRe  = regexp.MustCompile("(?:``+ ?(.+?) ?``+|`([^`]+)`)(?: \\((?:line )?(\\d+)\\))?")
	commentRe   = regexp.MustCompile(`^(//|# |/\*|"""|''')`)
	statementRe = regexp.MustCompile(`\s.*[=<>{}]|[=<>{}].*\s|&&|\|\||^(func|def|function|class|type|const|let|var|export)\s`)
	notCodeRe   = regexp.MustCompile(`^(grep|find|rg|git|go (test|run|build)|task|npm|npx|wc|ls|cat)\s|\\$|\bX\b|\(-`)
	proposalRe  = regexp.MustCompile(`→|(?i:\b(fix|rewrite|extract|replace|introduce|helper|instead|cheaper alternative|should|could|add|example|rule['’]s own)\b)`)
	trimRe      = regexp.MustCompile(`\bTRIM\b`)
	effortRe    = regexp.MustCompile(`^[\s*]*(S|M|L|XL)\b.{0,12}$`)
	leadRe      = regexp.MustCompile("(?i)(?:^|\\| )(?:\\[[^\\]]*\\]|\\([^)]*\\)|`[^`]*`|R\\d+|Q\\d+|SUPPRESS|critic|hunter|floor|godoc|jsdoc|docstring|comment|the|delete|trim|in-body|only|and|[\\s*_:,.+/&;–—-])*$")
	elisionRe   = regexp.MustCompile(`…|\.\.\.`)
	// A marker stands at the start or the end of a line. In a comment that a report
	// puts on one line, the markers of the later lines, or a "/" for the
	// line break, stand between words.
	lineMarkRe   = regexp.MustCompile(`(?m)^[ \t]*(?://+|/\*+|\*+/|[*#]+(?:[ \t]|$))|\*+/[ \t]*$`)
	joinedMarkRe = regexp.MustCompile(`(?:\s(?:/+|#+))+\s`)
	blockMarkRe  = regexp.MustCompile(`\s\*+\s`)
	spaceRe      = regexp.MustCompile(`;(?:\s|$)|\s`)
	wordRe       = regexp.MustCompile(`[A-Za-z_]{3,}`)
)

func parseQuotes(text string) []quote {
	var out []quote
	text = evidence(text)
	for _, m := range codeSpanRe.FindAllStringSubmatchIndex(text, -1) {
		s := strings.ReplaceAll(group(text, m, 1)+group(text, m, 2), `\|`, "|")
		q := quote{raw: s, comment: commentRe.MatchString(s), opens: leadRe.MatchString(text[:m[0]]), line: atoi(group(text, m, 3))}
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

func group(text string, m []int, i int) string {
	if m[2*i] < 0 {
		return ""
	}
	return text[m[2*i]:m[2*i+1]]
}

// evidence cuts a finding to the part that describes the code as it is. The
// columns of a finding are anchor, evidence, fix and effort, and a sentence
// that proposes a change does so from its first proposal word on.
func evidence(text string) string {
	cells := splitCells(text)
	if n := len(cells); n > 2 && effortRe.MatchString(cells[n-1]) {
		cells = cells[:n-1]
	}
	if n := len(cells); n > 2 {
		cells = cells[:n-1]
	}
	if i := slices.IndexFunc(cells, trimRe.MatchString); i >= 0 {
		cells = cells[:i+1] // the next column holds the shorter comment
	}
	text = strings.Join(cells, " | ")
	if loc := proposalRe.FindStringIndex(prose(text)); loc != nil {
		text = text[:loc[0]]
	}
	return text
}

// prose blanks the code and the paths of a text and keeps every offset, so a
// word such as "should" in a quote or "helper" in a path proposes nothing.
func prose(text string) string {
	blank := func(s string) string { return strings.Repeat(" ", len(s)) }
	return pathRe.ReplaceAllStringFunc(codeSpanRe.ReplaceAllStringFunc(text, blank), blank)
}

// splitCells splits a line at each "|" that is not escaped and not in backticks.
func splitCells(text string) []string {
	text = strings.Trim(strings.TrimSpace(text), "|")
	var cells []string
	start, inCode := 0, false
	for i := range len(text) {
		switch {
		case text[i] == '`':
			inCode = !inCode
		case text[i] == '|' && !inCode && (i == 0 || text[i-1] != '\\'):
			cells = append(cells, strings.TrimSpace(text[start:i]))
			start = i + 1
		}
	}
	return append(cells, strings.TrimSpace(text[start:]))
}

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

// squash drops what a report changes when it puts code on one line: white
// space, the semicolons that end statements and the markers of a comment. It
// keeps operators, so `a * b` is not a quote of `a / b`. The text of the file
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
	return spaceRe.ReplaceAllString(s, "")
}
