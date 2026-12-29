package groundedness

import "regexp"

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

func parseMissing(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range missingRe.FindAllStringSubmatch(text, -1) {
		name := m[1] + m[2] + m[3] // one alternative matched, the others are empty
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}
