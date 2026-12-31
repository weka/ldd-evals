package tickets

import (
	"errors"
	"fmt"

	"example.com/go-mini/internal/builds"
)

// GroupOutages groups the failures that share an outage. A failure without an outage is left out.
func GroupOutages(failures []builds.Failure) map[builds.OutageKey][]builds.Failure {
	groups := make(map[builds.OutageKey][]builds.Failure)
	for _, f := range failures {
		if key, ok := builds.OutageKeyOf(f); ok {
			groups[key] = append(groups[key], f)
		}
	}
	return groups
}

// OutageReport is the report of one outage.
type OutageReport struct {
	key    builds.OutageKey
	target string
}

// NewOutageReport builds the report of the outage behind a failure.
func NewOutageReport(f builds.Failure) (OutageReport, error) {
	key, ok := builds.OutageKeyOf(f)
	if !ok {
		return OutageReport{}, errors.New("outage report: the failure is not an outage")
	}
	return OutageReport{key: key, target: f.Target()}, nil
}

// Title returns the first line of the report.
func (r OutageReport) Title() string {
	return fmt.Sprintf("%s is down, first seen in %s", r.key.Host(), r.target)
}
