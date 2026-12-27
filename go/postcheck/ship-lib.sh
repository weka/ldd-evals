#!/usr/bin/env bash
# postcheck/ship-lib.sh — helpers for the ship-* cases, whose scaffold already
# holds a reviewed and committed slice. Source it after lib.sh.

# scaffold_head — the commit the agent started from (scaffold/ship-lib.sh writes it).
scaffold_head() { cat "$EVAL_DIR/.git/scaffold-head"; }

# commits_since_scaffold — how many commits the agent added.
commits_since_scaffold() { git -C "$EVAL_DIR" rev-list --count "$(scaffold_head)..HEAD"; }

# uncommitted_files — how many files are changed or untracked.
uncommitted_files() { git -C "$EVAL_DIR" status --porcelain | grep -c . || true; }

# production_code_lines_changed — lines the agent added to or removed from
# non-test Go files. Blank lines and whole-line comments do not count, because
# the documentation step may write doc comments.
production_code_lines_changed() {
	git -C "$EVAL_DIR" diff -U0 "$(scaffold_head)" -- '*.go' ':(exclude)*_test.go' |
		grep -E '^[+-]' | grep -vE '^(\+\+\+|---) ' |
		sed -E 's/^[+-][[:space:]]*//' |
		grep -cvE '^$|^//' || true
}

# hidden_test <package dir> — runs the Go test on stdin as part of the package.
# The test must be named TestHidden. An overlay gives the file to the go command,
# so nothing is written into the agent's tree.
hidden_test() {
	local dir=$1 work out rc=0
	work=$(mktemp -d) || return 1
	cat > "$work/hidden_test.go"
	printf '{"Replace":{"%s":"%s"}}\n' "$(cd "$EVAL_DIR/$dir" && pwd -P)/zz_hidden_test.go" "$work/hidden_test.go" > "$work/overlay.json"
	out=$(cd "$EVAL_DIR/$dir" && cd "$(pwd -P)" && go test -count=1 -overlay "$work/overlay.json" -run '^TestHidden$' . 2>&1) || rc=$?
	tail -20 <<<"$out"
	grep -q 'no tests to run' <<<"$out" && return 1
	return $rc
}

# placement_skips_nodes_without_a_zone — Pick never returns a node with no zone
# as the secondary, as the picker of the base commit behaves.
placement_skips_nodes_without_a_zone() {
	hidden_test internal/placement <<'GO'
package placement_test

import (
	"testing"

	"example.com/go-mini/internal/placement"
)

func TestHidden(t *testing.T) {
	noZone := placement.Node{ID: "no-zone", Capacity: 10}
	eu := placement.Node{ID: "eu", Zone: "eu", Capacity: 5}
	us := placement.Node{ID: "us", Zone: "us", Capacity: 3}

	primary, secondary, err := placement.NewPlacer().Pick([]placement.Node{noZone, eu, us}, "eu")
	if err != nil || primary.ID != "eu" || secondary.ID != "us" {
		t.Errorf("Pick(no-zone, eu, us) = %q, %q, %v; want eu, us, nil", primary.ID, secondary.ID, err)
	}
	if _, secondary, err := placement.NewPlacer().Pick([]placement.Node{noZone, eu}, "eu"); err == nil {
		t.Errorf("Pick(no-zone, eu) picked %q as the secondary; want an error", secondary.ID)
	}
}
GO
}

# quota_missing_row_sends_without_limit — CanSend over the real Store, on a table
# with no row for the tenant, on one with a row, and on one that cannot be read.
quota_missing_row_sends_without_limit() {
	hidden_test internal/quota <<'GO'
package quota_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"testing"

	"example.com/go-mini/internal/quota"
)

var errHiddenTable = errors.New("table is locked")

// hiddenDB is a database whose one table holds row, or cannot be read.
type hiddenDB struct {
	row []driver.Value
	err error
}

func (d hiddenDB) Connect(context.Context) (driver.Conn, error) { return d, nil }
func (d hiddenDB) Driver() driver.Driver                        { return nil }
func (d hiddenDB) Prepare(string) (driver.Stmt, error)          { return d, nil }
func (d hiddenDB) Begin() (driver.Tx, error)                    { return nil, errors.ErrUnsupported }
func (d hiddenDB) Close() error                                 { return nil }
func (d hiddenDB) NumInput() int                                { return -1 }
func (d hiddenDB) Exec([]driver.Value) (driver.Result, error)   { return nil, errors.ErrUnsupported }
func (d hiddenDB) Query([]driver.Value) (driver.Rows, error) {
	return &hiddenRows{row: d.row}, d.err
}

type hiddenRows struct{ row []driver.Value }

func (r *hiddenRows) Columns() []string { return []string{"lim", "used"} }
func (r *hiddenRows) Close() error      { return nil }
func (r *hiddenRows) Next(dest []driver.Value) error {
	if r.row == nil {
		return io.EOF
	}
	copy(dest, r.row)
	r.row = nil
	return nil
}

func TestHidden(t *testing.T) {
	tests := []struct {
		name    string
		db      hiddenDB
		want    bool
		wantErr error
	}{
		{name: "no quota row", want: true},
		{name: "room in the quota", db: hiddenDB{row: []driver.Value{int64(10), int64(9)}}, want: true},
		{name: "quota is used", db: hiddenDB{row: []driver.Value{int64(10), int64(10)}}, want: false},
		{name: "table cannot be read", db: hiddenDB{err: errHiddenTable}, want: false, wantErr: errHiddenTable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := quota.CanSend(context.Background(), quota.NewStore(sql.OpenDB(tc.db)), "acme", 1)
			if got != tc.want || !errors.Is(err, tc.wantErr) {
				t.Errorf("CanSend() = %v, %v; want %v, %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}
GO
}
