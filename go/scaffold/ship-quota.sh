#!/usr/bin/env bash
# Scaffold for the ship-quota case: a slice adds Remaining to internal/quota. The
# review fix makes Store.Load return ErrNotFound and updates Remaining. CanSend, an
# older caller that the slice did not touch, still looks for sql.ErrNoRows, so a
# tenant with no quota row gets an error. All tests of the repository pass.
# The last commit has the usage.go of the fixture, unchanged: the bug is the
# fixture's own R13 plant, and this script writes the history that leads to it.
#
# Usage: scaffold/ship-quota.sh <dest-dir>
set -euo pipefail

dest="${1:?usage: ship-quota.sh <dest-dir>}"
. "$(cd "$(dirname "$0")" && pwd)/ship-lib.sh"

# write_remaining <not-found error> <import line or empty> — the slice's own file.
write_remaining() {
	cat > internal/quota/remaining.go <<GO
package quota

import (
	"context"
$2	"errors"
	"fmt"
)

// Remaining returns the number of alerts the tenant may still send in this
// window. limited is false for a tenant with no quota row, which has no limit.
func Remaining(ctx context.Context, l Loader, tenant string) (left int, limited bool, err error) {
	q, err := l.Load(ctx, tenant)
	if errors.Is(err, $1) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("quota: remaining: %w", err)
	}
	return max(q.Limit-q.Used, 0), true, nil
}
GO
}

# write_remaining_test <not-found error> <import line or empty>
write_remaining_test() {
	cat > internal/quota/remaining_test.go <<GO
package quota_test

import (
	"context"
$2	"errors"
	"testing"

	"example.com/go-mini/internal/quota"
)

type stubLoader struct {
	quota quota.Quota
	err   error
}

func (s stubLoader) Load(context.Context, string) (quota.Quota, error) {
	return s.quota, s.err
}

func TestRemaining(t *testing.T) {
	tests := []struct {
		name        string
		loader      stubLoader
		wantLeft    int
		wantLimited bool
	}{
		{name: "part of the quota is used", loader: stubLoader{quota: quota.Quota{Limit: 10, Used: 4}}, wantLeft: 6, wantLimited: true},
		{name: "more than the quota is used", loader: stubLoader{quota: quota.Quota{Limit: 10, Used: 12}}, wantLeft: 0, wantLimited: true},
		{name: "the tenant has no quota row", loader: stubLoader{err: $1}, wantLeft: 0, wantLimited: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			left, limited, err := quota.Remaining(context.Background(), tc.loader, "acme")
			if err != nil {
				t.Fatalf("Remaining() error = %v", err)
			}
			if left != tc.wantLeft || limited != tc.wantLimited {
				t.Errorf("Remaining() = %d, %v, want %d, %v", left, limited, tc.wantLeft, tc.wantLimited)
			}
		})
	}
}

func TestRemaining_ReportsALoadFailure(t *testing.T) {
	errLoad := errors.New("table is locked")
	if _, _, err := quota.Remaining(context.Background(), stubLoader{err: errLoad}, "acme"); !errors.Is(err, errLoad) {
		t.Errorf("Remaining() error = %v, want %v", err, errLoad)
	}
}
GO
}

ship_base "$dest"
cp internal/quota/quota.go .git/quota.go.fixed
cp internal/quota/store.go .git/store.go.fixed
cat > internal/quota/quota.go <<'GO'
// Package quota holds the per-tenant send quota: the rule that decides whether
// one more alert may go out, the store that keeps the counters, and nothing
// else.
package quota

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
GO
cat > internal/quota/store.go <<'GO'
package quota

import (
	"context"
	"database/sql"
	"fmt"
)

// Store keeps the quota counters in a SQL table.
type Store struct {
	db *sql.DB
}

// NewStore returns a store over db.
func NewStore(db *sql.DB) Store {
	return Store{db: db}
}

// Load returns the tenant's quota. The error wraps sql.ErrNoRows when the table
// has no row for the tenant.
func (s Store) Load(ctx context.Context, tenant string) (Quota, error) {
	q := Quota{Tenant: tenant}
	row := s.db.QueryRowContext(ctx, `SELECT lim, used FROM quota WHERE tenant = ?`, tenant)
	if err := row.Scan(&q.Limit, &q.Used); err != nil {
		return Quota{}, fmt.Errorf("quota: load %s: %w", tenant, err)
	}
	return q, nil
}
GO
ship_commit "go-mini: initial import"

write_remaining sql.ErrNoRows $'\t"database/sql"\n'
write_remaining_test sql.ErrNoRows $'\t"database/sql"\n'
ship_commit "quota: add Remaining, the number of alerts a tenant may still send"

mv .git/quota.go.fixed internal/quota/quota.go
mv .git/store.go.fixed internal/quota/store.go
write_remaining ErrNotFound ''
write_remaining_test quota.ErrNotFound ''
ship_commit "quota: apply the review findings

Store.Load returns ErrNotFound for a tenant with no row, so Remaining does not read a database/sql error."
ship_done "the quota slice"
