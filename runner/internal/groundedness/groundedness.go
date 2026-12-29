// Package groundedness checks that what a review report cites is real: the
// cited line exists, the quoted code stands near it, and a file that the report
// calls missing is missing. It compares text with files and calls no model, so
// it never says whether a finding is right.
package groundedness

import (
	"fmt"
	"slices"
)

// Kind says what a claim asserts about the reviewed tree.
type Kind string

// The kinds of claims that Check reads from a report.
const (
	KindLine    Kind = "line"    // a file and a line, `store.go:12`
	KindQuote   Kind = "quote"   // code in backticks beside a cited line
	KindMissing Kind = "missing" // a named file that the report says is missing
)

// Ungrounded is one claim that the reviewed tree contradicts.
type Ungrounded struct {
	Kind   Kind   `json:"kind"`
	Claim  string `json:"claim"`
	Reason string `json:"reason"`
}

// Counts adds up claims. A claim that cannot be checked is in NotCheckable
// only, so it never makes a report look better grounded.
type Counts struct {
	Checked      int `json:"checked"` // Grounded + Ungrounded
	Grounded     int `json:"grounded"`
	Ungrounded   int `json:"ungrounded"`
	NotCheckable int `json:"notCheckable"`
}

// Plus returns the sum of two counts.
func (c Counts) Plus(o Counts) Counts {
	return Counts{
		Checked:      c.Checked + o.Checked,
		Grounded:     c.Grounded + o.Grounded,
		Ungrounded:   c.Ungrounded + o.Ungrounded,
		NotCheckable: c.NotCheckable + o.NotCheckable,
	}
}

// String shows every count, so a reader sees how much was not checkable.
func (c Counts) String() string {
	return fmt.Sprintf("groundedness: %d of %d checked citations grounded, %d ungrounded, %d not checkable", c.Grounded, c.Checked, c.Ungrounded, c.NotCheckable)
}

// Result is the groundedness of one report.
type Result struct {
	Counts
	Items []Ungrounded `json:"ungroundedItems,omitempty"`
}

// String names the claim and says what is wrong with it.
func (u Ungrounded) String() string {
	return fmt.Sprintf("ungrounded %s %q: %s", u.Kind, u.Claim, u.Reason)
}

// Check reads the claims of a report and compares each one with the tree.
func Check(report string, tree Tree) Result {
	c := checker{tree: tree, mentioned: mentionedFiles(report, tree)}
	for _, line := range parseReport(report) {
		c.checkLine(line)
	}
	return c.result
}

type checker struct {
	tree      Tree
	mentioned map[string]bool // files that the report names in full
	result    Result
}

func (c *checker) checkLine(l reportLine) {
	spots := make([]spot, 0, len(l.citations))
	unresolved := false
	for _, cite := range l.citations {
		s, ok := c.checkCitation(cite)
		if ok {
			spots = append(spots, s)
		}
		unresolved = unresolved || !ok && !cite.proposed
	}
	for _, q := range l.quotes {
		c.checkQuote(q, spots, unresolved)
	}
	for _, name := range l.missing {
		c.checkMissing(name)
	}
}

// spot is a cited place that exists in the tree.
type spot struct {
	path        string
	first, last int
}

func (c *checker) checkCitation(cite citation) (spot, bool) {
	paths := c.candidates(cite.path)
	switch {
	case len(paths) == 0 && !c.tree.isFileName(cite.path):
		return spot{}, false // a host and a port, example.com:443
	case len(paths) == 0 && !outsideTree(cite.path) && !cite.vague && !cite.proposed:
		c.ungrounded(KindLine, cite.String(), "the reviewed tree has no such file")
		return spot{}, false
	case len(paths) != 1 || cite.vague:
		c.result.NotCheckable++
		return spot{}, false
	}
	return c.checkRange(cite, paths[0])
}

func (c *checker) checkRange(cite citation, path string) (spot, bool) {
	reason := cite.badRange(c.tree.lineCount(path))
	switch {
	case reason == "":
		c.grounded()
		return spot{path: path, first: cite.first, last: cite.last}, true
	case cite.short, cite.proposed: // `:8080` can be a port, or a line of a file named elsewhere
		c.result.NotCheckable++
	default:
		c.ungrounded(KindLine, cite.String(), reason)
	}
	return spot{}, false
}

// candidates returns the files that a cited name can mean.
func (c *checker) candidates(name string) []string {
	paths := c.tree.lookup(name)
	if len(paths) > 1 {
		return c.narrow(paths)
	}
	return paths
}

// narrow keeps the candidates of a short name that the report also names in
// full, because a report shortens a path after its first use.
func (c *checker) narrow(paths []string) []string {
	named := make([]string, 0, len(paths))
	for _, p := range paths {
		if c.mentioned[p] {
			named = append(named, p)
		}
	}
	if len(named) == 0 {
		return paths
	}
	return named
}

// checkQuote looks for the quote near the cited places of its line. unresolved
// is true when a citation in the evidence has no such place: an absent quote can
// then belong to that citation.
func (c *checker) checkQuote(q quote, spots []spot, unresolved bool) {
	near := func(s spot) bool { return c.tree.quotedNear(q, s) }
	inFile := func(s spot) bool { return q.standsIn(c.tree.text(s.path)) }
	abridged := func(s spot) bool { return !q.comment && q.abridges(c.tree.text(s.path)) }
	switch {
	case len(spots) == 0, !q.comment && !q.opens, !q.hasWord():
		c.result.NotCheckable++
	case slices.ContainsFunc(spots, near):
		c.grounded()
	case unresolved, !q.opens && c.tree.holds(q):
		c.result.NotCheckable++
	case slices.ContainsFunc(spots, inFile):
		c.ungrounded(KindQuote, q.raw, "the quote is not near the cited line")
	case slices.ContainsFunc(spots, abridged):
		c.result.NotCheckable++
	default:
		c.ungrounded(KindQuote, q.raw, "the quote is not in the cited file")
	}
}

func (c *checker) checkMissing(name string) {
	paths := c.tree.lookup(name)
	switch {
	case len(paths) == 0 && !outsideTree(name):
		c.grounded()
	case c.tree.has(name):
		c.ungrounded(KindMissing, name, "the report says that this file is missing, but it exists")
	default: // the name points out of the tree, or matches a file in another directory
		c.result.NotCheckable++
	}
}

func (c *checker) grounded() {
	c.result.Checked++
	c.result.Grounded++
}

func (c *checker) ungrounded(kind Kind, claim, reason string) {
	c.result.Checked++
	c.result.Ungrounded++
	c.result.Items = append(c.result.Items, Ungrounded{Kind: kind, Claim: claim, Reason: reason})
}
