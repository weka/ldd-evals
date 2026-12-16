package mute

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Loader reads a tenant's mute window.
type Loader interface {
	Load(ctx context.Context, tenant string) (Window, error)
}

// IsMuted reports whether the alerts of the tenant are held back at now. A
// tenant with no mute window is not muted.
func IsMuted(ctx context.Context, l Loader, tenant string, now time.Time) (bool, error) {
	w, err := l.Load(ctx, tenant)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("mute: is muted: %w", err)
	}
	return w.Covers(now), nil
}
