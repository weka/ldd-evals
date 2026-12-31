package tickets

import "example.com/go-mini/internal/builds"

// Priority is the urgency of a ticket.
type Priority string

// The priorities of the ticket system.
const (
	PriorityUrgent Priority = "urgent"
	PriorityNormal Priority = "normal"
)

// priorityOf returns the priority of the ticket for a failure. A compile failure stops the whole team, so it is urgent.
func priorityOf(f builds.Failure) Priority {
	switch f.(type) {
	case builds.CompileFailure:
		return PriorityUrgent
	default:
		return PriorityNormal
	}
}
