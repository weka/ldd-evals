// Package quota holds the per-tenant send quota: the rule that decides whether
// one more alert may go out, the store that keeps the counters, and nothing
// else.
package quota

import "errors"

// ErrNotFound reports that the store holds no quota for the tenant.
var ErrNotFound = errors.New("quota not found")

// Quota is the number of alerts a tenant may send in one window, and the
// number it has sent.
type Quota struct {
	Tenant string
	Limit  int
	Used   int
}

// Allows reports whether the tenant may send n more alerts in this window.
func (q Quota) Allows(n int) bool {
	return q.Used+n <= q.Limit
}
