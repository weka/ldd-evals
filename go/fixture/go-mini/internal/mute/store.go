package mute

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Store keeps the mute windows in a SQL table.
type Store struct {
	db *sql.DB
}

// NewStore returns a store over db.
func NewStore(db *sql.DB) Store {
	return Store{db: db}
}

// Load returns the tenant's mute window, or ErrNotFound when the table has no
// row for the tenant.
func (s Store) Load(ctx context.Context, tenant string) (Window, error) {
	w := Window{Tenant: tenant}
	row := s.db.QueryRowContext(ctx, `SELECT muted_from, muted_until FROM mute WHERE tenant = ?`, tenant)
	err := row.Scan(&w.From, &w.Until)
	if errors.Is(err, sql.ErrNoRows) {
		return Window{}, ErrNotFound
	}
	if err != nil {
		return Window{}, fmt.Errorf("mute: load %s: %w", tenant, err)
	}
	return w, nil
}
