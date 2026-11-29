package migratetest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"slices"
	"testing"

	"github.com/standards-lab/sqlate"
	"github.com/standards-lab/sqlate/migrate"
	"github.com/standards-lab/sqlate/sqltest"
)

// ErrDriver is the error a scripted response returns where the engine fails.
var ErrDriver = errors.New("engine says no")

// Migrations is the migration set the fixtures run as set "app": version 1
// is transactional, version 2 is not.
var Migrations = []migrate.Migration{
	{Version: 1, Name: "a", Up: "CREATE TABLE a (x int)", Down: "DROP TABLE a", Transactional: true},
	{Version: 2, Name: "b", Up: "CREATE INDEX CONCURRENTLY ix ON a (x)", Down: "DROP INDEX CONCURRENTLY ix"},
}

// Locked, Created, and Unlocked are the responses to [LockingDialect]'s
// lock, the history table's creation, and [LockingDialect]'s unlock of a
// held lock.
var (
	Locked   = sqltest.Response{}
	Created  = sqltest.Response{}
	Unlocked = sqltest.Response{Columns: []string{"unlock"}, Rows: [][]driver.Value{{true}}}
)

// History is the response to a read of the history table holding rows, each
// a version, a name, and a dirty flag.
func History(rows ...[]driver.Value) sqltest.Response {
	return sqltest.Response{Columns: []string{"version", "name", "dirty"}, Rows: rows}
}

// LockingDialect is sqltest's dialect with a blocking sqlate.Locker and no
// sqlate.TryLocker: Lock runs "SELECT lock($1)" and Unlock reads a boolean
// from "SELECT unlock($1)", failing when it is false.
type LockingDialect struct{ sqltest.Dialect }

// Lock runs "SELECT lock($1)" with the lock's name on conn.
func (LockingDialect) Lock(ctx context.Context, conn *sql.Conn, name string) error {
	_, err := conn.ExecContext(ctx, "SELECT lock($1)", name)
	return err
}

// Unlock reads "SELECT unlock($1)" with the lock's name on conn and fails
// when the lock was not held.
func (LockingDialect) Unlock(ctx context.Context, conn *sql.Conn, name string) error {
	var held bool
	if err := conn.QueryRowContext(ctx, "SELECT unlock($1)", name).Scan(&held); err != nil {
		return err
	}
	if !held {
		return errors.New("lock not held")
	}
	return nil
}

// NewMigrator builds a migrator of the one set "app" over [Migrations] on a
// [LockingDialect] pool scripted with responses, at the default history
// table.
func NewMigrator(t *testing.T, opts migrate.Options, responses ...sqltest.Response) (*migrate.Migrator, *sqltest.Recorder) {
	t.Helper()
	return NewMigratorTable(t, "", opts, responses...)
}

// NewMigratorTable is [NewMigrator] with the set's history table named
// table; an empty table keeps the default.
func NewMigratorTable(t *testing.T, table string, opts migrate.Options, responses ...sqltest.Response) (*migrate.Migrator, *sqltest.Recorder) {
	t.Helper()
	pool, rec := sqltest.Open(t, responses...)
	db := sqlate.Wrap(pool, LockingDialect{})
	m, err := migrate.New(db, []migrate.Set{{Name: "app", Table: table, Migrations: Migrations}}, opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return m, rec
}

// AssertOps fails t unless rec recorded exactly the operations want, in
// order, and consumed every scripted response.
func AssertOps(t *testing.T, rec *sqltest.Recorder, want ...sqltest.Op) {
	t.Helper()
	if got := rec.Ops(); !slices.Equal(got, want) {
		t.Errorf("ops = %v\nwant  %v", got, want)
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
}
