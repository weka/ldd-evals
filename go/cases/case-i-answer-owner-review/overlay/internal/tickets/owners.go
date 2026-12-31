package tickets

import (
	"fmt"
	"maps"
)

// OwnerBook holds the owner of each build target.
type OwnerBook struct {
	byTarget map[string]string
}

// NewOwnerBook builds a book from target names and their owners.
func NewOwnerBook(byTarget map[string]string) OwnerBook {
	return OwnerBook{byTarget: maps.Clone(byTarget)}
}

// OwnerOf looks up the owner of a target, and returns false when the book has no entry for it.
func (b OwnerBook) OwnerOf(target string) (string, bool) {
	owner, ok := b.byTarget[target]
	return owner, ok
}

// Mentions returns the owners of the targets. A target without an entry is left out.
func (b OwnerBook) Mentions(targets []string) []string {
	var owners []string
	for _, target := range targets {
		if owner, ok := b.OwnerOf(target); ok {
			owners = append(owners, owner)
		}
	}
	return owners
}

// Assignee returns the owner of a target that must have one.
func (b OwnerBook) Assignee(target string) (string, error) {
	owner, ok := b.OwnerOf(target)
	if !ok {
		return "", fmt.Errorf("assign %s: the target has no owner", target)
	}
	return owner, nil
}
