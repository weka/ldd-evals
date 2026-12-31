// Package builds describes the firmware builds of the fleet and how they fail.
package builds

import "fmt"

const ticketSummaryMax = 255

// Failure is one failed firmware build.
type Failure interface {
	error
	Target() string
	IsTransient() bool
	TicketQueue() string
}

// CacheFailure is a build that lost its connection to the remote cache.
type CacheFailure struct {
	Name string
	Host string
}

func (f CacheFailure) Error() string {
	return fmt.Sprintf("build %s: cache %s is unreachable", f.Name, f.Host)
}

// Target returns the name of the build target.
func (f CacheFailure) Target() string { return f.Name }

// IsTransient returns true: the same source can build when the cache is back.
func (CacheFailure) IsTransient() bool { return true }

// TicketQueue returns the queue that gets the ticket.
func (CacheFailure) TicketQueue() string { return "infra" }

// CompileFailure is a build that the compiler rejected.
type CompileFailure struct {
	Name string
	Line int
}

func (f CompileFailure) Error() string {
	return fmt.Sprintf("build %s: compile error at line %d", f.Name, f.Line)
}

// Target returns the name of the build target.
func (f CompileFailure) Target() string { return f.Name }

// IsTransient returns false: the same source fails again.
func (CompileFailure) IsTransient() bool { return false }

// TicketQueue returns the queue that gets the ticket.
func (CompileFailure) TicketQueue() string { return "firmware" }

// TicketSummary returns the summary line of the ticket for a failed build.
func TicketSummary(f Failure) string {
	line := []rune("[build] " + f.Target() + ": " + f.Error())
	if len(line) > ticketSummaryMax {
		line = line[:ticketSummaryMax]
	}
	return string(line)
}
