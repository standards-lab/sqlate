# Changelog

All notable changes to `github.com/standards-lab/sqlate` are documented here. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the module adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). This changelog covers the base
module only; the `postgres`, `postgres/pgvector`, and `sqlint` sub-modules each keep their own.

## [Unreleased]

## [v0.9.0] - 2026-12-09

### Added

- `migrate.ExtensionStatus.Matched()`, whether a declaration needs nothing: a removed declaration
  whose extension is not installed, or an active one installed at a non-empty default. It shares
  its predicate with `Verify`, so `Verify` passes the extensions exactly when every status is
  `Matched`.

### Changed

- **Breaking:** `TotalExact` counts with a one-row `COUNT(*)` over the filtered base, with the
  page joined beside it by `LEFT JOIN ... ON TRUE`, instead of `COUNT(*) OVER ()`. The page
  applies its keyset predicate, order, and paging inside its own half, so it reads along the
  order's index under a limit, and the joined rows are ordered again outside. The base and the
  filters appear in both halves sharing each placeholder, so each value binds once. An empty
  page past the last, and an empty `Continue` page, now report the total; `NoTotal` means only
  that the request declined the count with `TotalNone`. The pattern `sql.collection_counted`
  takes the slots `base`, `where`, `where_after`, `order`, and `paging`, so an overlay of it
  declaring the former `after` slot is refused.
- **Breaking:** `sqlate_row` is reserved beside `sqlate_total`. Every real row of a counted page
  carries it non-null, and an empty page returns one row with every page column null beside the
  count, which the read skips. A field named `sqlate_row` panics at `Project`. The read refuses a
  counted page whose base outputs an undeclared column of that name, in any case, whose last two
  columns are not `sqlate_row` then `sqlate_total`, or that returns no row.
- **Breaking:** `sqltest.WithTotal` appends both reserved columns, the row mark holding 1 and the
  count, and gives an empty response the placeholder row, so an empty counted page scripted
  through it reads as no items with the total.
- `query.Pattern.Slots` lists each slot once, in the order the slots first appear, since a
  pattern may repeat a slot.
- Each package's unit tests sit in its `test/` directory as an external test package
  (`<pkg>/test/*_test.go`); the root package's are in `test/`. `migrate`'s clock-hook tests stay
  beside its `export_test.go`, and the fixtures `migrate`'s two test packages share are in the
  internal package `internal/migratetest`. No exported API changes.
- The repository's check runs as step scripts in `scripts/check/` (`go.sh`, `sqlint.sh`,
  `lints.sh`), which `mise run check` runs in turn. Vet, fix, and lint take `-tags integration`,
  so the integration suites always compile.
- Agent tasks live in the agent area, `.agent/mise-tasks/`, which only the `agent` profile
  (`mise.agent.toml`, under `MISE_ENV=agent`) loads: one task per check step, plus `test`, `vet`,
  and `lint`, which replace the inline tasks of those names.
- `build` builds the sqlint command into the git-ignored `bin/`. It no longer builds each module;
  the check's Go step does.

## [v0.8.0] - 2026-11-24

The migrator manages database extensions: a program declares them by name, and `Up` activates
them at the image's default version before any set and removes the ones declared removed after
every set.

### Added

- `migrate.Extension` and `migrate.Options.Extensions`, the declarations: each a distinct,
  non-empty `Name` with no version, since the version is the default the database offers, and a
  `Removed` flag for an extension the migrator drops instead of activating. `New` refuses an
  empty or repeated name, and any declaration on a dialect without the capability. Deleting a
  declaration only stops the migrator from managing the extension; it is never dropped.
- `migrate.ExtensionCatalog`, the dialect capability that returns the engine's statements as
  text: `ExtensionState(param)`, the query that reads an extension's installed version, the
  default version the database offers, and whether an update path leads from one to the other;
  `ActivateExtension(name)`, the statements that create the extension and update it to its
  default; and `RemoveExtension(name)`, the statement that drops it with `RESTRICT`.
- `Migrator.Extensions(ctx)`, which reads an `ExtensionStatus` per declaration, in declared
  order, on the pool and without the lock: `Name`, `Removed`, `Installed`, `Default`, and
  `Pending`. An active declaration is pending while its extension is missing but offered, or
  installed behind the default with an update path to it; a removed one while it is still
  installed.
- The extension stage in `Up` and a positive `Steps`, on the migrator or on a layer. Inside the
  run's lock, after every set's history is checked, every active declaration is checked before
  any is activated, and each missing or older one is activated in its own transaction, in
  declared order, before any set, logged as `extension activated`. One already at its default
  runs no statement.
- Removal in `Up` alone: after every set, each removed declaration still installed is dropped
  in its own transaction, in declared order, logged as `extension removed`. An object still
  depending on the extension fails the run with the driver's error mapped through the dialect,
  and a later set migration that drops the object lets the next `Up` remove it. `Steps`, `Down`,
  `Reset`, and `Force` never remove, and `Reset` leaves every extension installed.
- `Verify` checks every declaration before any set, without the lock, with the verdicts `Up`
  and `Extensions` reach.
- The error types: `ExtensionError`, naming the extension, over `ErrExtensionUnavailable` (an
  extension the database does not offer), `ErrNoUpdatePath` (`NoUpdatePathError`, an installed
  version with no update path to the default, naming both), or `ErrPending`
  (`ExtensionPendingError`, a declaration the database does not match yet), or over the mapped
  driver error of a failed activation or removal.

## [v0.7.0] - 2026-11-11

A transaction's configuration is the standard library's `*sql.TxOptions`, passed as a trailing
argument, not variadic option functions: `DB.Begin`, `DB.Transact`, and `Transact` take it, and
nil keeps a default transaction.

### Changed

- **Breaking:** `DB.Begin(ctx, opts)` takes a `*sql.TxOptions` in place of variadic `TxOption`
  values. Nil opens a default transaction; a non-nil value's `Isolation` and `ReadOnly` reach
  the driver.
- **Breaking:** `DB.Transact(ctx, fn, opts)` and `Transact(ctx, b, fn, opts)` take a required
  trailing `*sql.TxOptions` in place of variadic `TxOption` values. A call with no option
  passes nil.
- **Breaking:** `Beginner.Begin` has `DB.Begin`'s new signature,
  `Begin(ctx context.Context, opts *sql.TxOptions) (*Tx, error)`, so a type that implements
  `Beginner` with its own `Begin` changes its signature. A type embedding `*DB` is unaffected.

### Removed

- **Breaking:** `TxOption` and the `Isolation` and `ReadOnly` option functions, with no
  aliases. Set `sql.TxOptions.Isolation` and `sql.TxOptions.ReadOnly`.

### Migrating from v0.6.x

- **Options become one `*sql.TxOptions` value.** Pass nil for a default transaction.

  ```go
  // v0.6.x
  tx, err := db.Begin(ctx)
  tx, err := db.Begin(ctx, sqlate.Isolation(sql.LevelSerializable))
  tx, err := db.Begin(ctx, sqlate.Isolation(sql.LevelRepeatableRead), sqlate.ReadOnly())

  // v0.7.0
  tx, err := db.Begin(ctx, nil)
  tx, err := db.Begin(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
  tx, err := db.Begin(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
  ```

- **`Transact` takes the options as its last argument.** A call that passed none passes nil.

  ```go
  // v0.6.x
  n, err := db.Transact(ctx, fn)
  n, err := sqlate.Transact(ctx, b, fn, sqlate.ReadOnly())

  // v0.7.0
  n, err := db.Transact(ctx, fn, nil)
  n, err := sqlate.Transact(ctx, b, fn, &sql.TxOptions{ReadOnly: true})
  ```

- **A `Beginner` implementer's `Begin` takes `*sql.TxOptions`.** Pass the value on unchanged.

  ```go
  // v0.6.x
  func (a *AppDB) Begin(ctx context.Context, opts ...sqlate.TxOption) (*sqlate.Tx, error) {
  	return a.DB.Begin(ctx, opts...)
  }

  // v0.7.0
  func (a *AppDB) Begin(ctx context.Context, opts *sql.TxOptions) (*sqlate.Tx, error) {
  	return a.DB.Begin(ctx, opts)
  }
  ```

## [v0.6.1] - 2026-10-15

### Fixed

- `migrate` no longer deadlocks a starter waiting for the migration lock while the holder runs a
  non-transactional `CREATE INDEX CONCURRENTLY`. The waiter's blocking `Lock` held its statement
  open, the index build waited for that statement, and postgres aborted the waiter with
  `deadlock detected (SQLSTATE 40P01)`. On a dialect with `TryLocker`, a run now waits by polling
  `TryLock` on its pinned connection, backing off from 25ms to a 1s cap, so no statement stays
  open while it waits; the wait ends with the context's error when the context ends. A dialect
  with `Locker` alone keeps the blocking `Lock`.

## [v0.6.0] - 2026-10-15

### Added

- `TryLocker`, the dialect capability beside `Locker` that tries a named session-scoped lock
  without waiting. `TryLock(ctx, conn, name)` reports whether it took the lock, and the
  `Locker`'s `Unlock` releases it. A name another session holds, through `Lock` or `TryLock`,
  reports false and no error. `TryLocker` embeds `Locker`, so one assertion finds both.
- `sqltest.LockingDialect`, the stub dialect with the `TryLocker` capability, so a consumer's
  unit suite scripts a protocol that takes a lock. `Lock`, `TryLock`, and `Unlock` each run one
  statement on the pinned connection (`SELECT lock($1)`, `SELECT try_lock($1)`,
  `SELECT unlock($1)`), and an unlock the script answers false is `sqltest.ErrLockNotHeld`.

## [v0.5.0] - 2026-10-09

Times the library returns no longer depend on the host's zone, and the migration history
records instants.

### Added

- `migrate.HistoryUpgrader`, the `Catalog` capability that brings a history table an earlier
  release created to the current shape. Each locked run (`Up`, `Steps`, `Down`, `Reset`,
  `Force`) runs the upgrader's check after creating the table and before reading it, inside the
  lock. It alters the table only when the check reports it outdated, so a current table is
  never rewritten.

### Changed

- **Breaking:** every `time.Time` that `query.Scanner` and `query.Scalar` return is in
  `time.UTC`, whatever `time.Local` is and whatever location the driver gave it. This
  covers a `time.Time`, a `*time.Time`, and a valid `sql.NullTime` or `sql.Null[time.Time]`,
  including one reached through an embedded struct. The instant is unchanged and a zero time
  stays zero, but a caller that compared locations or formatted the value without a zone now
  sees UTC. A hand-written `ScanFunc` is unaffected.
- A cursor carries a keyed time as UTC text, so the same row issues the same cursor on every
  host. A cursor issued before this release, with a local offset, still reads back as the same
  instant.
- The history's `applied_at` is documented as the instant a row was written: a
  time-zone-aware type where the engine has one. `StandardCatalog` keeps `timestamp`, which
  MySQL and MariaDB store as an instant. The `postgres` dialect creates `timestamp with time
  zone` and, as a `HistoryUpgrader`, alters an existing table in place on the next run.

## [v0.4.1] - 2026-09-24

### Fixed

- `migrate`: `Layer.Force` and `Migrator.Force` to a version above an empty or shorter history
  wrote that version's row alone, a history the set's prefix check refuses, so every later
  `Status`, `Verify`, `Up`, or `Down` on the set failed with `ErrUnknownVersion`. Force now marks
  every migration through the version clean, inserting the rows that are absent, so the history
  is the set's prefix. It surfaced once a set held more than one migration and an operator forced
  it from 0 back to its head. Found by `go-web-service`.

## [v0.4.0] - 2026-09-23

A collection read's total can no longer disagree with its page: the count is a window in the
page's own statement. Found by `blobfs`, whose listings promise that agreement.

### Added

- `query.Row`, the interface a scan reads its row through: `Columns` and `Scan`. `*sql.Rows`
  satisfies it.
- The library pattern `sql.collection_counted`, the collection read with its window count.
- `sqltest.WithTotal`, which scripts the counted read's trailing column.
- `Projection.Verify` prepares a third probe, the counted cursor page.

### Changed

- **Breaking:** `ScanFunc[T]`, `Scalar`, and `Scanner` take a `query.Row` instead of
  `*sql.Rows`. A hand-written scan changes its parameter type only.
- **Breaking:** `TotalExact` counts with `COUNT(*) OVER ()` in the page's own statement instead
  of a separate count before it. An empty page after the first and an empty continued page
  report `NoTotal`; an empty first page reports 0. A scan that never calls `Scan` is an error
  under `TotalExact`, and a field named `sqlate_total` panics at `Project`. A counted page whose
  last column is not `sqlate_total`, or whose base outputs an undeclared column of that name, is
  an error naming the base.
- **Breaking:** the library pattern `sql.count` is removed.

### Fixed

- A misspelled `not null` suffix, which leaves `not` or `null` in a field declaration's type
  once the suffix is cut, or a type ending in `notnull` or `not_null`, is a load error. It was
  taken as part of the type, leaving the field nullable.

## [v0.3.0] - 2026-09-23

The returning command, promoted from the `blobfs` experiment, whose engine kept two copies of
four statements for want of it. A command that returns its changed row is declared once and runs
with `RETURNING` on an engine that has the clause, or as the command and then its read in one
transaction on an engine that does not.

### Added

- The `returning` header key: a standard-tier `INSERT INTO` or `UPDATE` names the statement in
  its directory that reads the changed row back. `Compile` resolves the pair and refuses an
  invalid one, including a read of a table other than the one the command changes.
- `query.Returner` and `query.Verb`: the dialect capability that renders the single-statement
  form at compile time. A command whose dialect lacks it, or declines, runs the fallback.
- `Statement.Returning(scan)`, returning a `query.Returning[T]` whose `One` returns the row as it
  stands afterward and whether the command changed it. `Statement.Reads` and
  `Statement.ReturningText` report the read's name and the single-statement form.
- `query.ErrNotOneRow`: a command that changed more than one row, or whose read does not find
  the row it changed.
- `sqlate.Beginner`, the session capability to open a transaction, satisfied by `*DB` and any
  type embedding it.
- `sqlate.Transact(ctx, b, fn, opts...)`, the unit-of-work runner over any `Beginner`, with
  `DB.Transact`'s semantics; `DB.Transact` now delegates to it.
- `sqltest.ReturningDialect`, a stub dialect with `query.Returner`, so a unit suite covers the
  single-statement form.
- `Statements.Verify` also prepares each returning command's single-statement form.

### Changed

- **Breaking:** `Returning(scan).Guarded(version, current)` builds `RowGuard[T]`, and its `Run`
  returns the changed row instead of the new version. `Statement.GuardedRow` is removed.

## [v0.2.0] - 2026-09-22

The multi-set migrator promoted from the `blobfs` experiment, and six adjustments that
strengthen `sqlate` as a library other packages ship their own schema and patterns over.

### Added

- `migrate.Set`: a `Migrator` now runs one or more sets, each over its own history table, in
  declared order, under one lock on one pinned connection, with every set's history checked
  before any set runs. New: `Migrator.Reset`, `Status`, `Layers`/`Layer` (a named-set handle
  carrying its own ordering refusals, `ErrAboveApplied`/`ErrBelowPending`), and `*SetError`,
  naming the set an error came from. Every method a single-set `Migrator` already had keeps its
  exact signature and now acts on the top (last-declared) set.
- `Projection.Continue`, the cursor-paging counterpart to `List`: a request continues from a
  previous page's `Collection.Next` instead of an offset, composed as a keyset predicate (the
  standard tier's expanded `OR`-chain, or an engine's row-value overlay). `List` and `Continue`
  both return `Collection[T]` (`Items`, `Total`, `More`, `Next`); `Directives.Total` selects
  `TotalExact` (the existing count) or the new `TotalNone`, which skips it.
- `query.With` and a projection base binding its own parameters: `List`, `Continue`, and `One`
  take `base ...Args`, merged left to right, so a base statement may reference a value the
  program supplies rather than the request.
- A composite `--| key: a, b`; `Statement.Keys() []string` for its parts (`Key()` still returns
  them comma-joined, as it always has for a single key).
- `--| field: ... not null` (`Field.NotNull`), matched case-insensitively, marking a field
  eligible for a cursor's keyed ordering.
- An optional `--| port:` declaration, and `--| [key]: more` header continuation, folding a long
  declaration's value across lines.
- `query.RowGuard[T]` and `Statement.GuardedRow`: a guarded command whose own predicate, beyond
  the key and the version, can still refuse a write at the expected version. `ErrRefused` and
  `*RefusedError[T]` (carrying the row) distinguish this from `ErrVersionMismatch`.
- `Projection.Verify` also probes each declared field's type against a cast, so a misspelled or
  mismatched `--| field:` type fails at startup, not just a missing column.
- The struct-tag mapper (`Scanner`, `ArgsOf`) flattens an untagged embedded struct's fields, so a
  read model reusing a shared entity, identity, or audit type restates nothing.
- `sqlate.ConstraintError` gains `Table` and `Column`, filled when the driver exposes them (a
  not-null violation names no constraint at all, so `Column` is the only handle for that case).
  New `ErrDependentObjects` and `ErrSerializationFailure` sentinels.
- The library's own pattern namespace, `sql`, is reserved: `NewCatalog` refuses any other source
  under it and refuses the library's own source under any other name.

### Changed

- **Breaking:** `Projection.List` takes an explicit `Page` argument and returns `Collection[T]`
  in place of `([]T, int, error)`. Cursor paging is the new `Continue` method, not a field on
  `Directives`.
- **Breaking:** `migrate.New` takes `[]migrate.Set` in place of a single migration list;
  `Options.Table` is removed, since each `Set` carries its own table.

## [v0.1.1] - 2026-09-07

### Fixed

- The session classifies a connectivity failure on every call, not only on `Conn` and
  `Begin`: a network error or `driver.ErrBadConn` from exec, query, prepare, or commit wraps
  `ErrConnectionFailed` before the dialect maps it, so a read against an unreachable engine
  classifies the same way a transaction does. A context deadline or cancellation is not a
  connectivity failure and stays the dialect's to map.

## [v0.1.0] - 2026-09-04

The first release of the SQL templating library, created from the `v1.data.sql.prototype`
experiment's library packages.

### Added

- `sqlate`, the session layer: `DB` over a plain `*sql.DB` through `Wrap`, `Tx` with `Begin`
  and the generic `Transact`, the `Session` method set, the `Dialect` interface, the `Locker`
  and `ErrorMapper` capabilities, and the error taxonomy: `ErrConnectionFailed`,
  `ErrInvalidValue`, the four constraint classes, and `ConstraintError`.
- `header`, the declaration grammar: `Parse` reads the `--|` header of an authored file and
  `End` marks where the body the engine receives begins.
- `query`, authored statements: the pattern catalog (`Publish`, `Patterns`, `As`, `Overlay`,
  `NewCatalog`), `Compile` to `Statements`, `Statement` with `Exec` and the typed values
  `Scan`, `Project`, and `Guarded` produce (`Rows[T]`, `Projection[T]`, `Guard`), the
  struct-tag mapping (`Scanner[T]`, `Scalar[T]`, `ArgsOf`, `Args.With`), `Directives`, list
  expansion, and `Verify`.
- `migrate`, schema versioning over authored SQL: `Migration`, `Files`, `Migrator` with `Up`,
  `Down`, `Steps`, `Force`, `Verify`, and `Version`, the `Catalog` interface with
  `StandardCatalog`, and the protocol's error types.
- `sqltest`, the scripted `database/sql` driver every consumer's unit tier runs over: `Open`,
  `Recorder`, `Response`, and the stub `Dialect`.

[Unreleased]: https://github.com/standards-lab/sqlate/compare/v0.9.0...HEAD
[v0.9.0]: https://github.com/standards-lab/sqlate/compare/v0.8.0...v0.9.0
[v0.8.0]: https://github.com/standards-lab/sqlate/compare/v0.7.0...v0.8.0
[v0.7.0]: https://github.com/standards-lab/sqlate/compare/v0.6.1...v0.7.0
[v0.6.1]: https://github.com/standards-lab/sqlate/compare/v0.6.0...v0.6.1
[v0.6.0]: https://github.com/standards-lab/sqlate/compare/v0.5.0...v0.6.0
[v0.5.0]: https://github.com/standards-lab/sqlate/compare/v0.4.1...v0.5.0
[v0.4.1]: https://github.com/standards-lab/sqlate/compare/v0.4.0...v0.4.1
[v0.4.0]: https://github.com/standards-lab/sqlate/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/standards-lab/sqlate/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/standards-lab/sqlate/compare/v0.1.1...v0.2.0
[v0.1.1]: https://github.com/standards-lab/sqlate/compare/v0.1.0...v0.1.1
[v0.1.0]: https://github.com/standards-lab/sqlate/releases/tag/v0.1.0
