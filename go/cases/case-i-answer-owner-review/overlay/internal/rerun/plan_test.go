package rerun_test

import (
	"testing"
	"time"

	"example.com/go-mini/internal/builds"
	"example.com/go-mini/internal/rerun"
)

func TestNextRun(t *testing.T) {
	t.Parallel()
	failedAt := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)

	next, ok := rerun.NextRun(builds.CacheFailure{Name: "fw-a", Host: "cache-1"}, failedAt)
	if !ok || !next.Equal(failedAt.Add(5*time.Minute)) {
		t.Errorf("cache failure: got %v, %v", next, ok)
	}
	if _, ok := rerun.NextRun(builds.CompileFailure{Name: "fw-a", Line: 7}, failedAt); ok {
		t.Error("compile failure: got a next run, want none")
	}
}
