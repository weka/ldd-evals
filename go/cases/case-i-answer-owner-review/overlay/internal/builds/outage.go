package builds

import (
	"errors"
	"strings"
)

// OutageKey identifies the outage behind a failed build.
type OutageKey struct {
	host string
}

// Host returns the host that is down.
func (k OutageKey) Host() string { return k.host }

// OutageKeyOf returns the outage key of a failure, and false for a failure that is not an outage.
func OutageKeyOf(f Failure) (OutageKey, bool) {
	var cache CacheFailure
	if !errors.As(f, &cache) {
		return OutageKey{}, false
	}
	return OutageKey{host: strings.ToLower(cache.Host)}, true
}
