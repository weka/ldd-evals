package groundedness

import (
	"regexp"
	"slices"
)

// The patterns take a file name and the words that call that file missing.
// "No `docs/index.md` import" is about a line in another file, so after "no" the
// name must end the phrase or stand before a word such as "exists".
const (
	fileName    = "`?@?([\\w./~$-]*\\w\\.(?:md|go|py|tsx?|jsx?|json|ya?ml|toml|mod))`?"
	notExisting = fileName + `(?:[\s,()*—–-]|\b(?:which|that|this|file|target)\b)*(?:does not|doesn['’]t|do not|don['’]t) exist`
	isAbsent    = fileName + `\s*\(?(?:is |was )?(?:absent|missing|never created)\s*(?:$|[).,;|—])`
	noFile      = `\b[Nn]o ` + fileName + `(?: file)?\s*(?:$|[).,;|—]|exists?\b|anywhere|in the repo|at the)`
)

var missingRe = regexp.MustCompile(notExisting + "|" + isAbsent + "|" + noFile)

// parseMissing reads the claims of the report itself. Words in quoted code, such
// as an error message, are not a claim.
func parseMissing(text string) []string {
	code := codeSpans(text)
	var out []string
	for _, m := range missingRe.FindAllStringSubmatchIndex(text, -1) {
		quoted := func(s span) bool { return s.holds(span{m[0], m[1]}) }
		name := group(text, m, 1) + group(text, m, 2) + group(text, m, 3) // one alternative matched, the others are empty
		if !slices.ContainsFunc(code, quoted) && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// group returns the text of one group of a match, or "" when it took no part.
func group(text string, m []int, i int) string {
	if m[2*i] < 0 {
		return ""
	}
	return text[m[2*i]:m[2*i+1]]
}
