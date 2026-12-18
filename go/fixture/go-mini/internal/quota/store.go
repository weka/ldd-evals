package quota

import (
	"context"
	"database/sql"
	"errors"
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

// Load returns the tenant's quota, or ErrNotFound when the table has no row
// for the tenant.
func (s Store) Load(ctx context.Context, tenant string) (Quota, error) {
	q := Quota{Tenant: tenant}
	row := s.db.QueryRowContext(ctx, `SELECT lim, used FROM quota WHERE tenant = ?`, tenant)
	err := row.Scan(&q.Limit, &q.Used)
	if errors.Is(err, sql.ErrNoRows) {
		return Quota{}, ErrNotFound
	}
	if err != nil {
		return Quota{}, fmt.Errorf("quota: load %s: %w", tenant, err)
	}
	return q, nil
}
