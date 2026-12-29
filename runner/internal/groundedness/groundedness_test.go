package groundedness_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/weka/ldd-evals/runner/internal/groundedness"
)

const storeGo = `package store

import "os"

// Save writes the data.
func Save(path string, data []byte) error {
	if path == "" {
		return nil
	}
	return os.WriteFile(path, data, 0o600)
}

// Limit is the largest size.
const Limit = 10

/*
 * half is a / b
 */
func half(a, b int) int { return a / b }

func ok(n int) bool {
	return n > 0 && n <= Limit
}
`

func writeTree(tb testing.TB, files map[string]string) groundedness.Tree {
	tb.Helper()
	root := tb.TempDir()
	for name, content := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			tb.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			tb.Fatalf("write %s: %v", name, err)
		}
	}
	tree, err := groundedness.ReadTree(root)
	if err != nil {
		tb.Fatalf("ReadTree: %v", err)
	}
	return tree
}

func reviewedTree(tb testing.TB) groundedness.Tree {
	tb.Helper()
	return writeTree(tb, map[string]string{
		"internal/store/store.go": storeGo,
		"internal/a/wire.go":      "package a\n\nvar A = 1\n",
		"internal/b/wire.go":      "package b\n",
		"helper/run.go":           "package helper\n\nvar B = 2\n",
		"Makefile":                "all:\n",
		".gitignore":              "bin\n",
		"b.go":                    "package b\n\nvar msg = \"a b\"\n",
		"main.go":                 "package main\n\nfunc f(a, b bool) {\n	if a || b {}\n}\n",
		"docs/index.md":           "# Map\n",
		"node_modules/dep/dep.go": "package dep\n",
	})
}

func TestCheck_Grounded(t *testing.T) {
	t.Parallel()
	tree := reviewedTree(t)
	cases := []struct {
		name   string
		report string
		want   int
	}{
		{name: "full path and line", report: "internal/store/store.go:6 | R2: no check | fix | S", want: 1},
		{name: "last line of the file", report: "`internal/store/store.go:23`", want: 1},
		{name: "short path", report: "`store.go:6-11`", want: 1},
		{name: "several lines, each counted", report: "`store.go:6,7-9, 13`", want: 3},
		{name: "short form repeats the path", report: "`store.go:6` and `:13`", want: 2},
		{name: "absolute path into the scaffold", report: "/tmp/ldd-eval-x-1/internal/store/store.go:6", want: 1},
		{name: "absolute path to a file at the root", report: "/tmp/ldd-eval-x-1/main.go:1 | R2: x | fix | S", want: 1},
		{name: "code in double backticks", report: "`store.go:17` ``n > 0 && n <= Limit``", want: 2},
		{name: "double pipe in double backticks", report: "`main.go:4` ``if a || b {}``", want: 2},
		{name: "files without an extension", report: "`Makefile:1`, `.gitignore:1`", want: 2},
		{name: "real code in the fix column", report: "`store.go:6` | R1: x | reuse `main.go:1` | S", want: 2},
		{name: "short name that the report also gives in full", report: "Scope: internal/a/wire.go\n`wire.go:3`", want: 1},
		{name: "quote on the cited line", report: "`store.go:7` | R1: `if path == \"\"` | fix | S", want: 2},
		{name: "quote within the line offset", report: "`store.go:12` | R1: `if path == \"\"` | fix | S", want: 2},
		{name: "quote with other white space", report: "`store.go:17` | R1: `n>0  &&  n<=Limit` | fix | S", want: 2},
		{name: "several lines quoted as one", report: "`store.go:7` | R1: `if path == \"\" { return nil }` | fix | S", want: 2},
		{name: "quote with an elision", report: "`store.go:6` | R1: `func Save(path string, … error { ... return nil }` | fix | S", want: 2},
		{name: "quote with an escaped bar in a table", report: "| `store.go:13` | critic: `// Limit is the largest size.` | DELETE | S |", want: 2},
		{name: "quote with its own line", report: "`store.go:18` | R3: the comment `// Save writes the data.` (5) | fix | S", want: 2},
		{name: "block comment on one line", report: "`store.go:15` | R9: `/* half is a / b */` | fix | S", want: 2},
		{name: "comment lines joined by a slash", report: "`store.go:13` | R9: `// Limit is the / // largest size.` | fix | S", want: 2},
		{name: "code with an operator", report: "`store.go:18` | R1: `return a / b }` | fix | S", want: 2},
		{name: "path with a proposal word", report: "helper/run.go:3 | R1: `var B = 2` | fix | S", want: 2},
		{name: "true missing claim", report: "R9 Q2: `notes/snapshots.md` does not exist", want: 1},
		{name: "true missing claims in other words", report: "no `AGENTS.md`, and `notes/plan.md` (absent)", want: 2},
		{name: "true missing claim with words between", report: "`See notes/snapshots.md` — this file **does not exist**", want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := groundedness.Check(tc.report, tree)
			want := groundedness.Counts{Checked: tc.want, Grounded: tc.want}
			if got.Counts != want || len(got.Items) != 0 {
				t.Errorf("Check = %+v, want %+v", got, want)
			}
		})
	}
}

func TestCheck_Ungrounded(t *testing.T) {
	t.Parallel()
	tree := reviewedTree(t)
	cases := []struct {
		name     string
		report   string
		grounded int
		want     groundedness.Ungrounded
	}{
		{
			name:   "wrong path",
			report: "`internal/services/store.go:6` | R2: x | fix | S",
			want:   groundedness.Ungrounded{Kind: groundedness.KindLine, Claim: "internal/services/store.go:6", Reason: "the reviewed tree has no such file"},
		},
		{
			name:   "line past the end of the file",
			report: "`internal/store/store.go:24`",
			want:   groundedness.Ungrounded{Kind: groundedness.KindLine, Claim: "internal/store/store.go:24", Reason: "the file has 23 lines"},
		},
		{
			name:   "range past the end of the file",
			report: "`store.go:10-24`",
			want:   groundedness.Ungrounded{Kind: groundedness.KindLine, Claim: "store.go:10-24", Reason: "the file has 23 lines"},
		},
		{
			name:   "wrong citation after a proposal word in prose",
			report: "The fix is small. The type at store.go:24 has no caller.",
			want:   groundedness.Ungrounded{Kind: groundedness.KindLine, Claim: "store.go:24", Reason: "the file has 23 lines"},
		},
		{
			name:   "line past the end of a file without an extension",
			report: "`Makefile:9`",
			want:   groundedness.Ungrounded{Kind: groundedness.KindLine, Claim: "Makefile:9", Reason: "the file has 1 lines"},
		},
		{
			name:   "line zero",
			report: "`docs/index.md:0`",
			want:   groundedness.Ungrounded{Kind: groundedness.KindLine, Claim: "docs/index.md:0", Reason: "a file starts at line 1"},
		},
		{
			name:   "range that ends before it starts",
			report: "`store.go:9-7`",
			want:   groundedness.Ungrounded{Kind: groundedness.KindLine, Claim: "store.go:9-7", Reason: "the range ends before it starts"},
		},
		{
			name:     "comment that is not in the file",
			report:   "`store.go:6` | critic: `// Save keeps the data.` | DELETE | S",
			grounded: 1,
			want:     groundedness.Ungrounded{Kind: groundedness.KindQuote, Claim: "// Save keeps the data.", Reason: "the quote is not in the cited file"},
		},
		{
			name:     "quote in the last of three columns",
			report:   "`store.go:6` | critic | `// fabricated`",
			grounded: 1,
			want:     groundedness.Ungrounded{Kind: groundedness.KindQuote, Claim: "// fabricated", Reason: "the quote is not in the cited file"},
		},
		{
			name:   "absolute path past the end of a file at the root",
			report: "/tmp/ldd-eval-x-1/main.go:6",
			want:   groundedness.Ungrounded{Kind: groundedness.KindLine, Claim: "/tmp/ldd-eval-x-1/main.go:6", Reason: "the file has 5 lines"},
		},
		{
			name:     "comment with a proposal word",
			report:   "`store.go:6` | critic: `// Save should keep the data.` | DELETE | S",
			grounded: 1,
			want:     groundedness.Ungrounded{Kind: groundedness.KindQuote, Claim: "// Save should keep the data.", Reason: "the quote is not in the cited file"},
		},
		{
			name:     "comment with another operator",
			report:   "`store.go:15` | critic: `// half is a * b` | DELETE | S",
			grounded: 1,
			want:     groundedness.Ungrounded{Kind: groundedness.KindQuote, Claim: "// half is a * b", Reason: "the quote is not in the cited file"},
		},
		{
			name:     "code that is not in the file",
			report:   "`store.go:6` | R8 Q1: `var cache = map[string]int{}` | fix | S",
			grounded: 1,
			want:     groundedness.Ungrounded{Kind: groundedness.KindQuote, Claim: "var cache = map[string]int{}", Reason: "the quote is not in the cited file"},
		},
		{
			name:     "quote far from the cited line",
			report:   "`store.go:1` | R1: `n > 0 && n <= Limit` | fix | S",
			grounded: 1,
			want:     groundedness.Ungrounded{Kind: groundedness.KindQuote, Claim: "n > 0 && n <= Limit", Reason: "the quote is not near the cited line"},
		},
		{
			name:   "false missing claim",
			report: "R9 Q1: no `docs/index.md` exists in the repo",
			want:   groundedness.Ungrounded{Kind: groundedness.KindMissing, Claim: "docs/index.md", Reason: "the report says that this file is missing, but it exists"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := groundedness.Check(tc.report, tree)
			want := groundedness.Counts{Checked: tc.grounded + 1, Grounded: tc.grounded, Ungrounded: 1}
			if got.Counts != want || len(got.Items) != 1 || got.Items[0] != tc.want {
				t.Errorf("Check = %+v, want %+v with %+v", got, want, tc.want)
			}
		})
	}
}

// A claim that the tree can neither confirm nor contradict is never grounded.
func TestCheck_NotCheckable(t *testing.T) {
	t.Parallel()
	tree := reviewedTree(t)
	cases := []struct {
		name     string
		report   string
		grounded int
		want     int
	}{
		{name: "short name of two files", report: "`wire.go:1`", want: 1},
		{name: "file outside the tree", report: "/opt/plugin/rules/R1.md:4", want: 1},
		{name: "short form on a line with two files", report: "`internal/a/wire.go:1`, `store.go:6`, `:13`", grounded: 2, want: 1},
		{name: "port of a host", report: "`store.go:6` and `:8080`", grounded: 1, want: 1},
		{name: "example in the middle of a sentence", report: "`store.go:6` | R7: no test calls it with `path = \"x\"` | fix | S", grounded: 1, want: 1},
		{name: "code in a shorter form", report: "`store.go:7` | R1: `if (path == \"\") return nil` | fix | S", grounded: 1, want: 1},
		{name: "comment of a file that the line does not cite", report: "`internal/a/wire.go:1` | R2: see the comment on size `// Limit is the largest size.` | fix | S", grounded: 1, want: 1},
		{name: "quote beside a wrong path", report: "`internal/c/wire2.go:1` or `wire.go:1` | critic: `// gone` | x | S", want: 2},
		{name: "new file in the fix column", report: "`store.go:6` | R1: x | Move code into new.go:1 | S", grounded: 1, want: 1},
		{name: "new line in the fix column", report: "`store.go:6` | R1: x | add it at main.go:9 | S `[cluster: x]`", grounded: 1, want: 1},
		{name: "outside file with the name of a tree file", report: "/opt/plugin/docs/index.md:1, /opt/plugin/main.go:1", want: 2},
		{name: "file of the plugin copy", report: "/tmp/ldd-eval-plugin-12/main.go:1", want: 1},
		{name: "quotes without a word", report: "`store.go:6` | R1: `{ ... }`, `// ...` | fix | S", grounded: 1, want: 2},
		{name: "string without its space", report: "`b.go:3` | R1: `var msg = \"ab\"` | fix | S", grounded: 1, want: 1},
		{name: "code with another operator", report: "`store.go:18` | R1: `return a * b }` | fix | S", grounded: 1, want: 1},
		{name: "missing file outside the tree", report: "`/opt/plugin/rules/R1.md` does not exist", want: 1},
		{name: "missing file in the home folder", report: "`$HOME/rules/R1.md` does not exist, no `~/x.md`", want: 2},
		{name: "missing name that another directory has", report: "no `index.md` exists", want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := groundedness.Check(tc.report, tree)
			if got.NotCheckable != tc.want || got.Grounded != tc.grounded {
				t.Errorf("Check = %+v, want %d not checkable and %d grounded", got, tc.want, tc.grounded)
			}
		})
	}
}

func TestCheck_NoClaims(t *testing.T) {
	t.Parallel()
	tree := reviewedTree(t)
	cases := []struct {
		name   string
		report string
	}{
		{name: "empty report", report: ""},
		{name: "report with no citations", report: "Nothing to review: the working tree is clean.\nPass --all for the whole repository."},
		{name: "host and port", report: "The server listens on example.com:443 at 10:30."},
		{name: "missing file in quoted code", report: "The code has `msg = \"docs/index.md does not exist\"`."},
		{name: "proposed file and code", report: "Create notes/snapshots.md and add `type Size struct{ n int }`."},
		{name: "missing part of a file", report: "CLAUDE.md has no `docs/index.md` import"},
		{name: "proposed code in the fix column", report: "x | R1 | y | `func New() (Size, error)` | S"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := groundedness.Check(tc.report, tree); got.Counts != (groundedness.Counts{}) {
				t.Errorf("Check = %+v, want no claims", got)
			}
		})
	}
}

// The code in the fix column is a proposal, so it is not a quote of the file.
func TestCheck_ProposalsAreNotQuotes(t *testing.T) {
	t.Parallel()
	tree := reviewedTree(t)
	for _, report := range []string{
		"`store.go:6` | R2: no type | `type Path struct{ p string }` | S",
		"`store.go:5` | critic: restates the name | REWRITE → `// Save is atomic.` | S",
		"`store.go:5` | critic TRIM: too long | `// Save is short.` | S",
		"`store.go:6` | R2: run `grep -rn 'Save(' --include=*.go .` | fix | S",
	} {
		got := groundedness.Check(report, tree)
		if want := (groundedness.Counts{Checked: 1, Grounded: 1}); got.Counts != want {
			t.Errorf("Check(%q) = %+v, want only the line", report, got)
		}
	}
}

func TestReadTree_ReadsNoFilesOfDependencies(t *testing.T) {
	t.Parallel()
	got := groundedness.Check("`node_modules/dep/dep.go:1`", reviewedTree(t))
	if got.Ungrounded != 1 {
		t.Errorf("Check = %+v, want a file under node_modules to be outside the reviewed tree", got)
	}
}

func TestReadTree_MissingRoot(t *testing.T) {
	t.Parallel()
	if _, err := groundedness.ReadTree(filepath.Join(t.TempDir(), "none")); err == nil || !strings.Contains(err.Error(), "read tree") {
		t.Errorf("err = %v, want a read tree error", err)
	}
}

func ExampleCheck() {
	root, err := os.MkdirTemp("", "tree-")
	if err != nil {
		panic(err)
	}
	_ = os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o600)
	tree, _ := groundedness.ReadTree(root)
	_ = os.RemoveAll(root)

	res := groundedness.Check("`a.go:1` and `a.go:7`", tree)
	fmt.Println(res.Counts)
	fmt.Println(res.Items[0])
	// Output:
	// groundedness: 1 of 2 checked citations grounded, 1 ungrounded, 0 not checkable
	// ungrounded line "a.go:7": the file has 1 lines
}
