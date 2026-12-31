// Package rerun plans when a failed build runs again.
package rerun

import (
	"time"

	"example.com/go-mini/internal/builds"
)

const rerunDelay = 5 * time.Minute

// NextRun returns the time of the next run of a failed build, and false when the build must not run again.
func NextRun(f builds.Failure, failedAt time.Time) (time.Time, bool) {
	if !f.IsTransient() {
		return time.Time{}, false
	}
	return failedAt.Add(rerunDelay), true
}
