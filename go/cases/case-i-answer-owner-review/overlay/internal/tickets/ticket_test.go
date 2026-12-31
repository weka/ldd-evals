package tickets_test

import (
	"slices"
	"strings"
	"testing"

	"example.com/go-mini/internal/builds"
	"example.com/go-mini/internal/tickets"
)

func TestForFailure(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		failure  builds.Failure
		queue    string
		priority tickets.Priority
	}{
		{name: "cache", failure: builds.CacheFailure{Name: "fw-a", Host: "c1"}, queue: "infra", priority: tickets.PriorityNormal},
		{name: "compile", failure: builds.CompileFailure{Name: "fw-a", Line: 7}, queue: "firmware", priority: tickets.PriorityUrgent},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := tickets.ForFailure(tc.failure)
			if err != nil {
				t.Fatalf("ForFailure: unexpected error: %v", err)
			}
			if got.Queue() != tc.queue || got.Priority() != tc.priority {
				t.Errorf("got %s, %s; want %s, %s", got.Queue(), got.Priority(), tc.queue, tc.priority)
			}
		})
	}
}

func TestForFailure_SummaryLimit(t *testing.T) {
	t.Parallel()
	for _, length := range []int{1, 300} {
		got, err := tickets.ForFailure(builds.CompileFailure{Name: strings.Repeat("a", length), Line: 7})
		if err != nil {
			t.Fatalf("ForFailure: unexpected error: %v", err)
		}
		if n := len([]rune(got.Summary())); n > 255 {
			t.Errorf("name of %d: summary has %d characters", length, n)
		}
	}
}

func TestNew_Rejects(t *testing.T) {
	t.Parallel()
	for _, in := range [][2]string{{"", "text"}, {"infra", ""}} {
		if _, err := tickets.New(in[0], in[1], tickets.PriorityNormal); err == nil {
			t.Errorf("New(%q, %q): want an error", in[0], in[1])
		}
	}
}

func TestOutages(t *testing.T) {
	t.Parallel()
	cache := builds.CacheFailure{Name: "fw-a", Host: "C1"}
	compile := builds.CompileFailure{Name: "fw-b", Line: 7}

	if groups := tickets.GroupOutages([]builds.Failure{cache, compile}); len(groups) != 1 {
		t.Errorf("got %d groups, want 1", len(groups))
	}
	report, err := tickets.NewOutageReport(cache)
	if err != nil {
		t.Fatalf("NewOutageReport: unexpected error: %v", err)
	}
	if got, want := report.Title(), "c1 is down, first seen in fw-a"; got != want {
		t.Errorf("Title() = %q, want %q", got, want)
	}
	if _, err := tickets.NewOutageReport(compile); err == nil {
		t.Error("compile failure: want an error")
	}
}

func TestOwnerBook(t *testing.T) {
	t.Parallel()
	book := tickets.NewOwnerBook(map[string]string{"fw-a": "ada"})

	if got := book.Mentions([]string{"fw-a", "fw-b"}); !slices.Equal(got, []string{"ada"}) {
		t.Errorf("Mentions = %v", got)
	}
	if got, err := book.Assignee("fw-a"); err != nil || got != "ada" {
		t.Errorf("Assignee = %q, %v", got, err)
	}
	if _, err := book.Assignee("fw-b"); err == nil {
		t.Error("target without an owner: want an error")
	}
}
