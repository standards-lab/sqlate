# Changelog

All notable changes to the PostgreSQL dialect (`github.com/standards-lab/sqlate/postgres`) are
documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and the module adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). This
changelog covers this sub-module only; the base module keeps its own.

## [Unreleased]

## [v0.10.0] - 2026-12-09

### Changed

- **Breaking:** a counted collection page runs sqlate's new counted statement, a one-row
  aggregate count over the filtered base with the page joined beside it, in place of a window.
  The tests follow it. The plan proof expects the key's index scan under a limit beside one
  aggregate count, with no window. The racing-writes proof reads the page past the last by offset
  and by cursor, and each reports the count its statement saw. The concurrent-writer stress
  expects an empty page to carry its total. The cursor proof checks that each continued page
  carries both the row-value predicate and the count.
- The unit and integration tests of `postgres` and `pgtest` sit in each package's `test/`
  directory as external test packages, the integration ones still behind the `integration` build
  tag; `mise run integration` runs them there. The repository's check vets, fixes, and lints them
  with `-tags integration`. No exported API changes.
- The `sqlate` requirement is v0.9.0, whose counted statement the dialect's pages now run.

Requires `github.com/standards-lab/sqlate v0.9.0`.

## [v0.9.0] - 2026-11-24

### Added

- `Dialect.ExtensionState`, `Dialect.ActivateExtension`, and `Dialect.RemoveExtension`, the
  statements of the `migrate.ExtensionCatalog` capability. The state read joins
  `pg_available_extensions`, for the installed and default versions, to
  `pg_extension_update_paths`, for whether a path leads from one to the other. Activation is
  `CREATE EXTENSION IF NOT EXISTS` then `ALTER EXTENSION ... UPDATE`; removal is
  `DROP EXTENSION IF EXISTS ... RESTRICT`. Each quotes the name as an identifier.
- `pgtest.MigratedWith(t, env, prefix, opts, sets...)`, which is `Migrated` under the caller's
  `migrate.Options`; `Migrated` is `MigratedWith` under empty options.
- Live proofs of the extension stage against PostgreSQL 19: an extension installed behind its
  default is pending until `Up` updates it, one the image lacks refuses `Up` before any set, a
  removal waits for a set migration to drop the column depending on it, `Reset` leaves an
  extension installed, and two concurrent `Up` runs activate an extension once.

### Changed

- The `sqlate` requirement is v0.8.0, whose `migrate.ExtensionCatalog` the dialect implements.

Requires `github.com/standards-lab/sqlate v0.8.0`.

## [v0.8.0] - 2026-11-17

### Added

- Package `pgtest`, an integration test's throwaway database over pgx's `database/sql` driver.
  `Create(t, env, prefix)` creates `<prefix>_test_<hex>` on the server whose admin DSN the
  environment variable `env` holds, failing the test when it is unset, and returns a
  `*Database` holding the pool and the DSN pointed at the new database; `Migrated` is `Create`
  with `migrate.Set`s applied under the PostgreSQL dialect, and `Database.Session` wraps the
  pool under `Dialect`. When the test ends the pool is closed and the database dropped
  `WITH (FORCE)`, retried while the server reports a closing session, so a session still open on
  it does not hold the drop back; a `CREATE` that timed out is dropped too.
- Live proof that a migrated `pgtest` database is dropped at its test's cleanup with another
  pool's session still open on it.

## [v0.7.0] - 2026-11-11

### Changed

- **Breaking:** The `sqlate` requirement is v0.7.0, whose `DB.Begin`, `DB.Transact`, and
  `Transact` take a `*sql.TxOptions` (nil for a default transaction) in place of the variadic
  `TxOption`, and whose `Beginner` has `DB.Begin`'s signature. A module that requires this
  release builds against it, so code calling those methods moves to the new form: drop
  `sqlate.Isolation(level)` and `sqlate.ReadOnly()`, pass
  `&sql.TxOptions{Isolation: level, ReadOnly: true}` or nil instead, and give `Transact` that
  trailing argument. The dialect's own API is unchanged.
- The live proofs' counting session implements the new `Beginner`.

Requires `github.com/standards-lab/sqlate v0.7.0`.

## [v0.6.0] - 2026-10-15

### Added

- `Dialect.TryLock`, implementing `sqlate.TryLocker` over `pg_try_advisory_lock(hashtext(name))`,
  the key space `Lock` uses. It takes the session-level lock without waiting and reports false,
  with no error, while another session holds the name through `Lock` or `TryLock`; `Unlock`
  releases a lock it takes, as does the end of the holding connection's session.
- Live proof that a name held through `Lock` or `TryLock` on one session is refused to
  `TryLock` on another, and is granted again after `Unlock` and after the holding connection
  closes.

### Changed

- Requires sqlate v0.6.0, whose `TryLocker` the dialect now asserts at compile time.

## [v0.5.0] - 2026-10-09

### Added

- `Dialect.HistoryOutdated` and `Dialect.UpgradeHistory`, implementing
  `migrate.HistoryUpgrader`. A history table created by an earlier release has `applied_at`
  as `timestamp` without time zone. On the next locked run, the column is altered in place to
  `timestamp with time zone`, reading each stored wall clock as UTC and restating the default.
  A table already current is checked and left alone. A row written under a session zone other
  than UTC shifts by that zone's offset, since the stored value carries no zone.

### Changed

- **Breaking:** `Dialect.CreateHistory` creates `applied_at` as `timestamp with time zone`
  instead of `migrate.StandardCatalog`'s `timestamp`, so each row records an instant whatever
  zone the session runs in.
- **Breaking:** The `sqlate` requirement is v0.5.0, whose `query.Scanner` and `query.Scalar`
  return every `time.Time` in `time.UTC`, whatever `time.Local` is.
- Live proofs added. A `timestamp with time zone` read through `query.Scanner` and
  `query.Scalar` with `time.Local` in Europe/London is in `time.UTC`. An old-style history
  table is upgraded once, under a session in `Asia/Tokyo`, keeping each row's instant. A new
  history is created time-zone-aware.

## [v0.4.0] - 2026-09-23

### Changed

- The live proofs cover the total counted in the page's own statement. A page agrees with its
  total while writes commit between the statement and the caller, where a count read as its own
  statement does not. It agrees under concurrent writers on the pool. The counted page plans one
  window over one scan of its base, while the uncounted page reads the key's index in order.
  The page-past-the-end assertion expects `NoTotal`, and the cursor proof checks that each
  continued page carries both the row-value predicate and the window count.

Requires `github.com/standards-lab/sqlate v0.4.0`.

## [v0.3.0] - 2026-09-23

### Added

- `Dialect.Returning`, implementing `query.Returner`: a returning `INSERT` or `UPDATE` compiles
  with `RETURNING` and its read's columns appended, so the command itself returns the changed
  row in one statement. The method declines every other verb.

### Changed

- The live row-guard proof runs on the returning handle, `Returning(scan).Guarded(version,
  current)`, in place of the removed `GuardedRow`, and covers both forms of the command. A new
  live proof shows that both forms return the same row in every outcome.

Requires `github.com/standards-lab/sqlate v0.3.0`.

## [v0.2.0] - 2026-09-22

### Added

- `Dialect.CreateHistory` and `HistoryExists`, implementing `migrate.Catalog`. `HistoryExists`
  is qualified by the session's current schema, closing a defect in `migrate.StandardCatalog`'s
  own form: a same-named history table in an unrelated schema satisfied the check even though
  the current schema's own table did not exist.
- `Patterns()`, the library's own patterns with the keyset predicate overlaid as the engine's
  row-value comparison in place of the standard tier's expanded chain of disjuncts.
- `MapError` fills `ConstraintError.Table` and `.Column` from the driver, and maps SQLSTATE
  `2BP01` (dependent objects still exist) and `40001` (serialization failure) to
  `sqlate.ErrDependentObjects` and `sqlate.ErrSerializationFailure`.

Requires `github.com/standards-lab/sqlate v0.2.0`.

## [v0.1.1] - 2026-09-04

### Added

- `Dialect.ServerVersion`, the statement an administrative layer runs to read the engine's
  version (`SELECT version()`), carried as a capability beside `Lock` and `Unlock`.

## [v0.1.0] - 2026-09-04

The first release of the PostgreSQL dialect, against `github.com/standards-lab/sqlate v0.1.0`.

### Added

- `Dialect`: `$n` placeholders; `MapError` over pgx's error, SQLSTATE class 22 to
  `sqlate.ErrInvalidValue` and the four class-23 constraint violations to a
  `sqlate.ConstraintError` with the constraint name; `Lock` and `Unlock` over session-level
  advisory locks, with `ErrLockNotHeld`.
- `sqlint.toml` exporting the engine's native forms.
- The integration tier: the migrate and query proofs against a live engine, behind the
  `integration` build tag.

[Unreleased]: https://github.com/standards-lab/sqlate/compare/postgres/v0.10.0...HEAD
[v0.10.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.9.0...postgres/v0.10.0
[v0.9.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.8.0...postgres/v0.9.0
[v0.8.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.7.0...postgres/v0.8.0
[v0.7.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.6.0...postgres/v0.7.0
[v0.6.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.5.0...postgres/v0.6.0
[v0.5.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.4.0...postgres/v0.5.0
[v0.4.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.3.0...postgres/v0.4.0
[v0.3.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.2.0...postgres/v0.3.0
[v0.2.0]: https://github.com/standards-lab/sqlate/compare/postgres/v0.1.1...postgres/v0.2.0
[v0.1.1]: https://github.com/standards-lab/sqlate/compare/postgres/v0.1.0...postgres/v0.1.1
[v0.1.0]: https://github.com/standards-lab/sqlate/releases/tag/postgres/v0.1.0
