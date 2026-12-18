package quota

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Loader reads a tenant's quota.
type Loader interface {
	Load(ctx context.Context, tenant string) (Quota, error)
}

// CanSend reports whether the tenant may send n more alerts. A tenant with no
// quota row may send without a limit.
func CanSend(ctx context.Context, l Loader, tenant string, n int) (bool, error) {
	q, err := l.Load(ctx, tenant)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("quota: can send: %w", err)
	}
	return q.Allows(n), nil
}
