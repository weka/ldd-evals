// Package mute holds the per-tenant mute window: the rule that decides whether
// alerts of a tenant are held back now, and the store that keeps the windows.
package mute

import (
	"errors"
	"time"
)

// ErrNotFound reports that the store holds no mute window for the tenant.
var ErrNotFound = errors.New("mute window not found")

// Window is the time span in which a tenant receives no alerts.
type Window struct {
	Tenant string
	From   time.Time
	Until  time.Time
}

// Covers reports whether t falls inside the window.
func (w Window) Covers(t time.Time) bool {
	return !t.Before(w.From) && t.Before(w.Until)
}
