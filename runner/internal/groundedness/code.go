package groundedness

import "strings"

// span is a part of a text, from start up to end.
type span struct{ start, end int }

func (s span) holds(o span) bool { return s.start <= o.start && o.end <= s.end }

// codeSpans finds the code in backticks. As in Markdown, a run of backticks
// closes only at a run of the same length, so "“ a ` b “" is one span.
func codeSpans(text string) []span {
	var out []span
	for i := 0; i < len(text); {
		n := backticks(text[i:])
		if n == 0 {
			i++
			continue
		}
		end := closing(text, i+n, n)
		if end > 0 {
			out = append(out, span{i, end})
		}
		i = max(end, i+n)
	}
	return out
}

func backticks(s string) int { return len(s) - len(strings.TrimLeft(s, "`")) }

// closing returns the end of the next run of n backticks, or 0 for none.
func closing(text string, from, n int) int {
	for i := from; i < len(text); i++ {
		run := backticks(text[i:])
		if run == n {
			return i + n
		}
		i += run
	}
	return 0
}

// code returns the text between the backticks.
func (s span) code(text string) string {
	text = text[s.start:s.end]
	n := backticks(text)
	text = text[n : len(text)-n]
	if n > 1 {
		text = strings.TrimSuffix(strings.TrimPrefix(text, " "), " ")
	}
	return text
}
