// Package tickets opens and routes the tickets of the operations team.
package tickets

import (
	"errors"

	"example.com/go-mini/internal/builds"
)

const summaryMax = 255

// Ticket is one item of work in a queue of the ticket system.
type Ticket struct {
	queue    string
	summary  string
	priority Priority
}

// New builds a ticket. It fails without a queue or a summary, and cuts a summary that is too long.
func New(queue, summary string, priority Priority) (Ticket, error) {
	if queue == "" || summary == "" {
		return Ticket{}, errors.New("ticket: queue and summary are required")
	}
	line := []rune(summary)
	if len(line) > summaryMax {
		line = line[:summaryMax]
	}
	return Ticket{queue: queue, summary: string(line), priority: priority}, nil
}

// ForFailure builds the ticket of one failed build.
func ForFailure(f builds.Failure) (Ticket, error) {
	return New(f.TicketQueue(), builds.TicketSummary(f), priorityOf(f))
}

// Queue returns the name of the queue that holds the ticket.
func (t Ticket) Queue() string { return t.queue }

// Summary returns the summary line.
func (t Ticket) Summary() string { return t.summary }

// Priority returns the priority.
func (t Ticket) Priority() Priority { return t.priority }
