package migrate_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/standards-lab/sqlate"
	"github.com/standards-lab/sqlate/internal/migratetest"
	"github.com/standards-lab/sqlate/migrate"
	"github.com/standards-lab/sqlate/sqltest"
)

func tryLockAnswer(granted bool) sqltest.Response {
	return sqltest.Response{Columns: []string{"try_lock"}, Rows: [][]driver.Value{{granted}}}
}

func newTryMigrator(t *testing.T, after func(time.Duration) <-chan time.Time, responses ...sqltest.Response) (*migrate.Migrator, *sqltest.Recorder) {
	t.Helper()
	pool, rec := sqltest.Open(t, responses...)
	m, err := migrate.New(sqlate.Wrap(pool, sqltest.LockingDialect{}), []migrate.Set{{Name: "app", Migrations: migratetest.Migrations[:1]}}, migrate.Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	migrate.SetAfter(m, after)
	return m, rec
}

func fired() <-chan time.Time {
	c := make(chan time.Time, 1)
	c <- time.Time{}
	return c
}

func TestLocked_TryLockerPollsUntilGranted(t *testing.T) {
	const refusals = 8
	responses := make([]sqltest.Response, 0, refusals+6)
	for range refusals {
		responses = append(responses, tryLockAnswer(false))
	}
	responses = append(responses, tryLockAnswer(true), migratetest.Created, migratetest.History(), sqltest.Response{}, sqltest.Response{}, migratetest.Unlocked)
	var pauses []time.Duration
	m, rec := newTryMigrator(t, func(d time.Duration) <-chan time.Time {
		pauses = append(pauses, d)
		return fired()
	}, responses...)
	if err := m.Up(context.Background()); err != nil {
		t.Fatalf("Up: %v", err)
	}
	ms := time.Millisecond
	want := []time.Duration{25 * ms, 50 * ms, 100 * ms, 200 * ms, 400 * ms, 800 * ms, time.Second, time.Second}
	if !slices.Equal(pauses, want) {
		t.Errorf("pauses = %v, want %v", pauses, want)
	}
	calls := rec.Calls()
	for i := range refusals + 1 {
		if calls[i].SQL != "SELECT try_lock($1)" || calls[i].Args[0] != "migrate.schema_version" {
			t.Errorf("call %d = %+v, want the named try-lock", i, calls[i])
		}
	}
	if slices.ContainsFunc(calls, func(c sqltest.Call) bool { return c.SQL == "SELECT lock($1)" }) {
		t.Error("a TryLocker dialect was waited on with the blocking Lock")
	}
	if last := calls[len(calls)-1]; last.SQL != "SELECT unlock($1)" {
		t.Errorf("last call = %q, want the unlock", last.SQL)
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
}

func TestLocked_ContextEndingDuringTheWaitHoldsNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m, rec := newTryMigrator(t, func(time.Duration) <-chan time.Time {
		cancel()
		return nil
	}, tryLockAnswer(false))
	if err := m.Up(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Up = %v, want context.Canceled", err)
	}
	migratetest.AssertOps(t, rec, sqltest.OpQuery)
}

func TestLocked_TryLockErrorIsMapped(t *testing.T) {
	m, rec := newTryMigrator(t, func(time.Duration) <-chan time.Time {
		t.Error("the run paused after a failed try-lock")
		return fired()
	}, sqltest.Response{Err: migratetest.ErrDriver})
	err := m.Up(context.Background())
	if _, mapped := errors.AsType[*sqltest.MappedError](err); !mapped || !errors.Is(err, migratetest.ErrDriver) {
		t.Fatalf("Up = %v, want the driver's error, mapped", err)
	}
	migratetest.AssertOps(t, rec, sqltest.OpQuery)
}

func TestLocked_LockerWithoutTryLockerBlocksOnLock(t *testing.T) {
	m, rec := migratetest.NewMigrator(t, migrate.Options{}, migratetest.Locked, migratetest.Created, sqltest.Response{}, migratetest.Unlocked)
	migrate.SetAfter(m, func(time.Duration) <-chan time.Time {
		t.Error("a dialect without TryLocker polled")
		return fired()
	})
	if err := m.Force(context.Background(), 0); err != nil {
		t.Fatalf("Force: %v", err)
	}
	if calls := rec.Calls(); calls[0].SQL != "SELECT lock($1)" {
		t.Errorf("first call = %q, want the blocking lock", calls[0].SQL)
	}
}
