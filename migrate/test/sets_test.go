package migrate_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/standards-lab/sqlate"
	"github.com/standards-lab/sqlate/internal/migratetest"
	"github.com/standards-lab/sqlate/migrate"
	"github.com/standards-lab/sqlate/sqltest"
)

var (
	library = migrate.Set{
		Name:  "lib",
		Table: "lib_schema_version",
		Migrations: []migrate.Migration{
			{Version: 1, Name: "lib_one", Up: "CREATE TABLE lib_one ()", Down: "DROP TABLE lib_one", Transactional: true},
		},
	}
	app = migrate.Set{
		Name: "app",
		Migrations: []migrate.Migration{
			{Version: 1, Name: "app_one", Up: "CREATE TABLE app_one ()", Down: "DROP TABLE app_one", Transactional: true},
		},
	}
	two = migrate.Set{Name: "two", Table: "two_schema_version", Migrations: migratetest.Migrations}

	libApplied = [][]driver.Value{{int64(1), "lib_one", false}}
	appApplied = [][]driver.Value{{int64(1), "app_one", false}}

	step = sqltest.Response{}
)

var migrationTexts = []string{
	"CREATE TABLE lib_one ()", "DROP TABLE lib_one",
	"CREATE TABLE app_one ()", "DROP TABLE app_one",
}

func newSets(t *testing.T, sets []migrate.Set, responses ...sqltest.Response) (*migrate.Migrator, *sqltest.Recorder) {
	t.Helper()
	pool, rec := sqltest.Open(t, responses...)
	m, err := migrate.New(sqlate.Wrap(pool, migratetest.LockingDialect{}), sets, migrate.Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return m, rec
}

func script(parts ...[]sqltest.Response) []sqltest.Response {
	var out []sqltest.Response
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func one(r ...sqltest.Response) []sqltest.Response { return r }

func checked(applied ...[]driver.Value) []sqltest.Response {
	return []sqltest.Response{migratetest.Created, migratetest.History(applied...)}
}

func assertPrefixes(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("exec texts:\n%s\nwant %d texts", strings.Join(got, "\n"), len(want))
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) {
			t.Errorf("exec %d = %q, want prefix %q", i, got[i], want[i])
		}
	}
}

func assertOneLock(t *testing.T, rec *sqltest.Recorder, name string) {
	t.Helper()
	calls := rec.Calls()
	var locks []sqltest.Call
	for _, c := range calls {
		if strings.HasPrefix(c.SQL, "SELECT lock(") {
			locks = append(locks, c)
		}
	}
	if len(locks) != 1 || len(locks[0].Args) != 1 || locks[0].Args[0] != name {
		t.Fatalf("lock calls = %+v, want one under %q", locks, name)
	}
	if calls[0].SQL != "SELECT lock($1)" {
		t.Errorf("the first call is %q, want the lock", calls[0].SQL)
	}
	if last := calls[len(calls)-1]; last.SQL != "SELECT unlock($1)" || last.Args[0] != name {
		t.Errorf("the last call is %+v, want the unlock of %q", last, name)
	}
}

func assertNoMigrationText(t *testing.T, rec *sqltest.Recorder) {
	t.Helper()
	for _, text := range rec.SQL(sqltest.OpExec) {
		if slices.Contains(migrationTexts, text) {
			t.Errorf("the run executed %q", text)
		}
	}
}

func TestNewValidation(t *testing.T) {
	pool, _ := sqltest.Open(t)
	db := sqlate.Wrap(pool, migratetest.LockingDialect{})
	cases := []struct {
		name string
		sets []migrate.Set
		want string
	}{
		{"no sets", nil, "no sets"},
		{"unnamed", []migrate.Set{{Table: "t"}}, "a set has no name"},
		{"repeated name", []migrate.Set{library, {Name: "lib", Table: "other"}}, `set "lib" is declared twice`},
		{"shared table", []migrate.Set{app, {Name: "other", Table: "schema_version"}}, `share the history table "schema_version"`},
		{"both default", []migrate.Set{app, {Name: "other"}}, `share the history table "schema_version"`},
		{"bad table name", []migrate.Set{{Name: "x", Table: "bad name; drop"}}, `is not a plain identifier`},
		{
			"bad migrations",
			[]migrate.Set{{Name: "x", Migrations: []migrate.Migration{{Version: 0, Name: "z", Up: "u"}}}},
			`set "x": version 0 must be positive`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := migrate.New(db, c.sets, migrate.Options{})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("New = %v, want an error containing %q", err, c.want)
			}
		})
	}
	if _, err := migrate.New(db, []migrate.Set{library, app}, migrate.Options{}); err != nil {
		t.Fatalf("New(valid sets) = %v", err)
	}
	if _, err := migrate.New(nil, []migrate.Set{library}, migrate.Options{}); err == nil {
		t.Fatal("New(nil db) succeeded")
	}
}

func TestUpOrder(t *testing.T) {
	responses := script(one(migratetest.Locked), checked(), checked(), one(step, step, step, step), one(migratetest.Unlocked))
	m, rec := newSets(t, []migrate.Set{library, app}, responses...)
	if err := m.Up(context.Background()); err != nil {
		t.Fatalf("Up: %v", err)
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
	assertPrefixes(t, rec.SQL(sqltest.OpExec), []string{
		"SELECT lock($1)",
		"CREATE TABLE IF NOT EXISTS lib_schema_version",
		"CREATE TABLE IF NOT EXISTS schema_version",
		"CREATE TABLE lib_one ()", "INSERT INTO lib_schema_version",
		"CREATE TABLE app_one ()", "INSERT INTO schema_version",
	})
	assertPrefixes(t, rec.SQL(sqltest.OpQuery), []string{
		"SELECT version, name, dirty FROM lib_schema_version",
		"SELECT version, name, dirty FROM schema_version",
		"SELECT unlock($1)",
	})
	assertOneLock(t, rec, "migrate.schema_version")
}

func TestLockName(t *testing.T) {
	responses := script(one(migratetest.Locked), checked(), checked(), one(step, step, step, step), one(migratetest.Unlocked))
	m, rec := newSets(t, []migrate.Set{app, library}, responses...)
	if err := m.Up(context.Background()); err != nil {
		t.Fatalf("Up: %v", err)
	}
	assertOneLock(t, rec, "migrate.lib_schema_version")

	pool, rec := sqltest.Open(t, script(one(migratetest.Locked), checked(), one(step, step), one(migratetest.Unlocked))...)
	m, err := migrate.New(sqlate.Wrap(pool, migratetest.LockingDialect{}), []migrate.Set{library}, migrate.Options{LockName: "acme.schema"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := m.Up(context.Background()); err != nil {
		t.Fatalf("Up: %v", err)
	}
	assertOneLock(t, rec, "acme.schema")
}

func TestNoLocker(t *testing.T) {
	pool, rec := sqltest.Open(t)
	m, err := migrate.New(sqlate.Wrap(pool, sqltest.Dialect{}), []migrate.Set{library, app}, migrate.Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := m.Up(context.Background()); !errors.Is(err, migrate.ErrNoLocker) {
		t.Fatalf("Up on a dialect without a locker = %v, want ErrNoLocker", err)
	}
	if len(rec.Calls()) != 0 {
		t.Errorf("calls made before refusing: %v", rec.Ops())
	}

	pool, rec = sqltest.Open(t, script(checked(), one(step, step))...)
	m, err = migrate.New(sqlate.Wrap(pool, sqltest.Dialect{}), []migrate.Set{library}, migrate.Options{Unlocked: true})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := m.Up(context.Background()); err != nil {
		t.Fatalf("unlocked Up: %v", err)
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
	for _, text := range rec.SQL(sqltest.OpExec) {
		if strings.HasPrefix(text, "SELECT lock") {
			t.Errorf("an unlocked run took a lock: %s", text)
		}
	}
}

func TestDown_RevertsTheTopSetOnly(t *testing.T) {
	responses := script(one(migratetest.Locked), checked(libApplied...), checked(appApplied...), one(step, step), one(migratetest.Unlocked))
	m, rec := newSets(t, []migrate.Set{library, app}, responses...)
	if err := m.Down(context.Background(), 1); err != nil {
		t.Fatalf("Down: %v", err)
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
	assertPrefixes(t, rec.SQL(sqltest.OpExec), []string{
		"SELECT lock($1)",
		"CREATE TABLE IF NOT EXISTS lib_schema_version",
		"CREATE TABLE IF NOT EXISTS schema_version",
		"DROP TABLE app_one", "DELETE FROM schema_version WHERE version =",
	})
}

func TestDown_RefusesALayerBelowAnAppliedOne(t *testing.T) {
	responses := script(one(migratetest.Locked), checked(libApplied...), checked(appApplied...), one(migratetest.Unlocked))
	m, rec := newSets(t, []migrate.Set{library, app}, responses...)
	lib, ok := m.Layer("lib")
	if !ok {
		t.Fatal(`Layer("lib") not found`)
	}
	err := lib.Down(context.Background(), 1)
	if !errors.Is(err, migrate.ErrAboveApplied) {
		t.Fatalf("Down = %v, want ErrAboveApplied", err)
	}
	if msg := err.Error(); !strings.Contains(msg, `"app" above "lib"`) {
		t.Errorf("Down = %q, want it to name both layers", msg)
	}
	assertNoMigrationText(t, rec)
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
}

func TestSteps_RefusesALayerAboveAPendingOne(t *testing.T) {
	responses := script(one(migratetest.Locked), checked(), checked(), one(migratetest.Unlocked))
	m, rec := newSets(t, []migrate.Set{library, app}, responses...)
	top, ok := m.Layer("app")
	if !ok {
		t.Fatal(`Layer("app") not found`)
	}
	err := top.Steps(context.Background(), 1)
	if !errors.Is(err, migrate.ErrBelowPending) {
		t.Fatalf("Steps = %v, want ErrBelowPending", err)
	}
	if msg := err.Error(); !strings.Contains(msg, `"lib" below "app"`) {
		t.Errorf("Steps = %q, want it to name both layers", msg)
	}
	assertNoMigrationText(t, rec)
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
}

func TestResetOrder(t *testing.T) {
	responses := script(
		one(migratetest.Locked), checked(libApplied...), checked(appApplied...),
		one(step, step, step), one(step, step, step), one(migratetest.Unlocked),
	)
	m, rec := newSets(t, []migrate.Set{library, app}, responses...)
	if err := m.Reset(context.Background()); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
	assertPrefixes(t, rec.SQL(sqltest.OpExec), []string{
		"SELECT lock($1)",
		"CREATE TABLE IF NOT EXISTS lib_schema_version",
		"CREATE TABLE IF NOT EXISTS schema_version",
		"DROP TABLE app_one", "DELETE FROM schema_version WHERE version =", "DROP TABLE schema_version",
		"DROP TABLE lib_one", "DELETE FROM lib_schema_version WHERE version =", "DROP TABLE lib_schema_version",
	})
	assertOneLock(t, rec, "migrate.schema_version")
}

func TestUpStopsAtFailure(t *testing.T) {
	responses := script(
		one(migratetest.Locked), checked(), checked(),
		one(sqltest.Response{Err: migratetest.ErrDriver}), one(migratetest.Unlocked),
	)
	m, rec := newSets(t, []migrate.Set{library, app}, responses...)
	err := m.Up(context.Background())
	se, ok := errors.AsType[*migrate.SetError](err)
	if !ok || se.Set != "lib" {
		t.Fatalf("Up = %v, want a SetError naming set lib", err)
	}
	if !errors.Is(err, migratetest.ErrDriver) {
		t.Errorf("Up = %v, want it to wrap the engine error", err)
	}
	if texts := rec.SQL(sqltest.OpExec); slices.Contains(texts, "CREATE TABLE app_one ()") {
		t.Errorf("the app set ran after the library set failed: %v", texts)
	}
	if slices.Contains(rec.Ops(), sqltest.OpCommit) {
		t.Error("the failed transaction committed")
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed; the unlock did not run", rec.Pending())
	}
}

func TestDirtyRefusal(t *testing.T) {
	dirty := [][]driver.Value{{int64(1), "app_one", true}}
	for _, op := range []struct {
		name string
		run  func(*migrate.Migrator, context.Context) error
	}{
		{"Up", (*migrate.Migrator).Up},
		{"Reset", (*migrate.Migrator).Reset},
		{"Down", func(m *migrate.Migrator, ctx context.Context) error { return m.Down(ctx, 1) }},
		{"Steps forward", func(m *migrate.Migrator, ctx context.Context) error { return m.Steps(ctx, 1) }},
		{"Steps back", func(m *migrate.Migrator, ctx context.Context) error { return m.Steps(ctx, -1) }},
	} {
		t.Run(op.name, func(t *testing.T) {
			responses := script(one(migratetest.Locked), checked(), checked(dirty...), one(migratetest.Unlocked))
			m, rec := newSets(t, []migrate.Set{library, app}, responses...)
			err := op.run(m, context.Background())
			if !errors.Is(err, migrate.ErrDirty) {
				t.Fatalf("%s = %v, want ErrDirty", op.name, err)
			}
			se, ok := errors.AsType[*migrate.SetError](err)
			if !ok || se.Set != "app" {
				t.Errorf("%s = %v, want a SetError naming set app", op.name, err)
			}
			de, ok := errors.AsType[*migrate.DirtyError](err)
			if !ok || de.Version != 1 {
				t.Errorf("%s = %v, want the dirty version 1", op.name, err)
			}
			assertNoMigrationText(t, rec)
			for _, text := range rec.SQL(sqltest.OpExec) {
				if strings.HasPrefix(text, "DROP TABLE") {
					t.Errorf("%s dropped %q after the dirty check", op.name, text)
				}
			}
			if rec.Pending() != 0 {
				t.Errorf("%d scripted responses unconsumed", rec.Pending())
			}
		})
	}
}

func TestUnknownHistoryRefusal(t *testing.T) {
	responses := script(one(migratetest.Locked), checked([]driver.Value{int64(1), "someone_elses", false}), one(migratetest.Unlocked))
	m, rec := newSets(t, []migrate.Set{library}, responses...)
	err := m.Up(context.Background())
	se, ok := errors.AsType[*migrate.SetError](err)
	if !errors.Is(err, migrate.ErrUnknownVersion) || !ok || se.Set != "lib" {
		t.Fatalf("Up = %v, want a SetError for lib classified as ErrUnknownVersion", err)
	}
	assertNoMigrationText(t, rec)
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
}

func TestStatus(t *testing.T) {
	ctx := context.Background()

	m, rec := newSets(t, []migrate.Set{library, app},
		exists(true), migratetest.History(libApplied...), exists(false))
	got, err := m.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("Status returned %d sets, want 2", len(got))
	}
	lib, ap := got[0], got[1]
	if lib.Name != "lib" || lib.Table != "lib_schema_version" || lib.Version != 1 || lib.Latest != 1 || len(lib.Pending) != 0 || lib.Dirty {
		t.Errorf("lib status = %+v", lib)
	}
	if ap.Name != "app" || ap.Table != "schema_version" || ap.Version != 0 || ap.Latest != 1 || len(ap.Pending) != 1 || ap.Pending[0].Name != "app_one" || ap.Dirty {
		t.Errorf("app status = %+v", ap)
	}
	for _, text := range rec.SQL(sqltest.OpExec) {
		if strings.HasPrefix(text, "SELECT lock") {
			t.Errorf("Status took a lock: %s", text)
		}
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}

	m, _ = newSets(t, []migrate.Set{two}, exists(true), migratetest.History([]driver.Value{int64(1), "a", false}))
	got, err = m.Status(ctx)
	if err != nil {
		t.Fatalf("partial Status: %v", err)
	}
	if s := got[0]; s.Version != 1 || s.Latest != 2 || len(s.Pending) != 1 || s.Pending[0].Version != 2 {
		t.Errorf("partial status = %+v, want version 1 of 2 with 2 pending", s)
	}

	m, _ = newSets(t, []migrate.Set{library}, exists(true), migratetest.History([]driver.Value{int64(1), "lib_one", true}))
	got, err = m.Status(ctx)
	if err != nil || len(got) != 1 || !got[0].Dirty || got[0].Version != 1 {
		t.Errorf("dirty Status = %+v, %v; want version 1 dirty", got, err)
	}

	m, _ = newSets(t, []migrate.Set{library}, exists(true), migratetest.History([]driver.Value{int64(1), "other", false}))
	_, err = m.Status(ctx)
	se, ok := errors.AsType[*migrate.SetError](err)
	if !errors.Is(err, migrate.ErrUnknownVersion) || !ok || se.Set != "lib" {
		t.Errorf("Status over a mismatched history = %v, want a SetError for lib", err)
	}
}

func TestForce(t *testing.T) {
	ctx := context.Background()
	m, rec := newSets(t, []migrate.Set{app, library}, script(one(migratetest.Locked), one(migratetest.Created, step), one(migratetest.Unlocked))...)
	top, ok := m.Layer("app")
	if !ok {
		t.Fatal(`Layer("app") not found`)
	}
	if err := top.Force(ctx, 0); err != nil {
		t.Fatalf("Force: %v", err)
	}
	assertPrefixes(t, rec.SQL(sqltest.OpExec), []string{
		"SELECT lock($1)",
		"CREATE TABLE IF NOT EXISTS schema_version",
		"DELETE FROM schema_version WHERE version >",
	})
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
	if _, ok := m.Layer("nope"); ok {
		t.Error(`Layer("nope") reported a set the migrator does not hold`)
	}

	m, rec = newSets(t, []migrate.Set{app, library}, script(one(migratetest.Locked), one(migratetest.Created, step), one(migratetest.Unlocked))...)
	if err := m.Force(ctx, 0); err != nil {
		t.Fatalf("Migrator.Force: %v", err)
	}
	assertPrefixes(t, rec.SQL(sqltest.OpExec), []string{
		"SELECT lock($1)",
		"CREATE TABLE IF NOT EXISTS lib_schema_version",
		"DELETE FROM lib_schema_version WHERE version >",
	})
}

func TestLayers(t *testing.T) {
	head := sqltest.Response{Columns: []string{"version", "dirty"}, Rows: [][]driver.Value{{int64(1), false}}}
	m, rec := newSets(t, []migrate.Set{library, app}, exists(true), head)

	layers := m.Layers()
	if len(layers) != 2 {
		t.Fatalf("Layers returned %d, want 2", len(layers))
	}
	if layers[0].Name() != "lib" || layers[0].Table() != "lib_schema_version" {
		t.Errorf("layer 0 = %q over %q", layers[0].Name(), layers[0].Table())
	}
	if layers[1].Name() != "app" || layers[1].Table() != "schema_version" {
		t.Errorf("layer 1 = %q over %q", layers[1].Name(), layers[1].Table())
	}

	if ms := m.Migrations(); len(ms) != 1 || ms[0].Name != "app_one" {
		t.Errorf("Migrations() = %+v, want the top set's", ms)
	}
	ms := m.Migrations()
	ms[0].Name = "mutated"
	if m.Migrations()[0].Name != "app_one" {
		t.Error("Migrations() exposed the internal slice")
	}

	v, err := m.Version(context.Background())
	if err != nil || v.Version != 1 || v.Dirty {
		t.Errorf("Version = %+v, %v", v, err)
	}
	if arg := rec.Calls()[0].Args[0]; arg != "schema_version" {
		t.Errorf("Version probed table %v, want the top set's", arg)
	}
	if rec.Pending() != 0 {
		t.Errorf("%d scripted responses unconsumed", rec.Pending())
	}
}

func TestVerify_CoversEverySetInOrder(t *testing.T) {
	m, rec := newSets(t, []migrate.Set{library, app}, exists(false))
	err := m.Verify(context.Background())
	se, ok := errors.AsType[*migrate.SetError](err)
	if !ok || se.Set != "lib" {
		t.Fatalf("Verify = %v, want a SetError naming set lib", err)
	}
	pending, ok := errors.AsType[*migrate.PendingError](err)
	if !ok || !slices.Equal(pending.Versions, []int{1}) {
		t.Errorf("Verify = %v, want the library's one pending version", err)
	}
	if rec.Pending() != 0 {
		t.Errorf("Verify read past the first fault: %d responses unconsumed", rec.Pending())
	}
}
