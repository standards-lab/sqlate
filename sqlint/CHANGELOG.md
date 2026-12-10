# Changelog

All notable changes to the conventions linter (`github.com/standards-lab/sqlate/sqlint`) are
documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and the module adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). This
changelog covers this sub-module only; the base module keeps its own.

## [Unreleased]

## [v0.5.1] - 2026-12-10

### Changed

- The tests sit in `test/` as an external test package. The two tests that read the `postgres`
  module's `overlay/keyset.sql` and `sqlint.toml` skip with a message naming the missing tree when
  `postgres` is absent, as it is in this module's zip. With the tree present, a missing file
  still fails them. No exported API changes.
- The `sqlate` requirement is v0.9.0, whose pattern catalog the command lints against.

Requires `github.com/standards-lab/sqlate v0.9.0`.

## [v0.5.0] - 2026-11-24

### Added

- An `extensions` key in `sqlint.toml` lists the modules whose exported native forms join the
  engine's, read into `Config.Extensions`. Each entry is found as the engine is, a module path
  through the `Resolver` or a directory of the tree. `Load` refuses an `extensions` that is not a
  list of strings, an empty entry, an entry listed twice, and any `extensions` without an `engine`.
- `[export] reason`, read into `Export.Reason`: an extension module that names no forms declares
  `native_forms = {}` beside a reason saying why.
- `Lint` reports against `sqlint.toml` an entry that does not resolve or has no `sqlint.toml`
  (`extensions: <entry>: …`), a module that exports neither native forms nor a reason
  (`extensions: <entry> exports neither native forms nor a reason`), and a form whose
  expression does not compile (`extensions: <entry>: native_forms.<name>: …`).
- A finding from an extension's form names the entry beside the form:
  `"<=>" (cosine_distance, from <entry>) in a standard-tier file; declare the tier native and
  name the port`. Findings from the engine's forms are unchanged.

### Changed

- The `sqlate` requirement is v0.8.0.

Requires `github.com/standards-lab/sqlate v0.8.0`.

## [v0.4.0] - 2026-11-11

### Changed

- **Breaking:** The `sqlate` requirement is v0.7.0, whose `DB.Begin`, `DB.Transact`, and
  `Transact` take a `*sql.TxOptions` (nil for a default transaction) in place of the variadic
  `TxOption`, and whose `Beginner` has `DB.Begin`'s signature. A module that requires the
  linter, through a `tool` directive included, builds against that release. The linter's API
  and findings are unchanged.

Requires `github.com/standards-lab/sqlate v0.7.0`.

## [v0.3.0] - 2026-10-09

### Changed

- **Breaking:** The `sqlate` requirement is v0.5.0, whose `query.Scanner` and `query.Scalar`
  return every `time.Time` in `time.UTC`, whatever `time.Local` is. A module that requires the
  linter, through a `tool` directive included, builds against that release. The linter's
  findings are unchanged.

Requires `github.com/standards-lab/sqlate v0.5.0`.

## [v0.2.1] - 2026-09-23

### Fixed

- A field declaration with a misspelled `not null` suffix is a compile finding against its
  directory, reported by the base module's own check. It was taken as part of the field's type.

Requires `github.com/standards-lab/sqlate v0.4.0`.

## [v0.2.0] - 2026-09-23

### Added

- Lint of the `returning` header key. A statement directory compiles against a base module
  that knows the key, so a returning command whose read is missing, whose verb is not
  `INSERT INTO` or `UPDATE`, or whose read is not a plain column list is a compile finding
  against its directory. `RETURNING` written directly into a standard file is still a native
  form.

Requires `github.com/standards-lab/sqlate v0.3.0`; a linter pinned to an earlier base reports
the key as an unknown declaration.

## [v0.1.2] - 2026-09-22

### Fixed

- The library's own namespace, `sql`, resolves to the patterns the library embeds, whatever
  path a `[sources] sql = ...` entry names. Before, the linter published that path under `sql`,
  the catalog refused it as a namespace only the library may register, and every statement
  directory went unchecked behind that one finding. The entry's path is now not read, so an
  existing entry can stay as it is; its `overlay`, when declared, still applies to the
  library's patterns.

Requires `github.com/standards-lab/sqlate v0.2.0`, whose reservation of the `sql` namespace this
fix accounts for; the defect does not arise against an earlier base version.

## [v0.1.1] - 2026-09-10

### Added

- The `guard` check of the statements role, on by default: a statement with a `SET` list that
  includes `guard_where` also includes `guard_set`, and a statement that includes `guard_set`
  also includes `guard_where`. The guard's check and a guarded delete include `guard_where`
  alone and pass. The include is matched by pattern name under any namespace, so an overlay or
  another source that publishes the guard patterns is recognized.

## [v0.1.0] - 2026-09-04

The first release of the linter, against `github.com/standards-lab/sqlate v0.1.0`.

### Added

- `sqlint`, the package: `Config` and `Load` for `sqlint.toml`, one file per module at its
  root; `Resolver` with `GoList` over `go list -m`; `Lint` returning `Finding` values; the
  checks per role: statements compile against the catalog, patterns validate as a source, a
  file is named for its operation, the delimiter stays out of comments and literals, a
  standard-tier file uses no native form, and a non-transactional migration contains exactly
  one statement.
- `cmd/sqlint`, the command: one root argument, findings as `path:line: message`, exit 1 on
  any finding.

[Unreleased]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.5.1...HEAD
[v0.5.1]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.5.0...sqlint/v0.5.1
[v0.5.0]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.4.0...sqlint/v0.5.0
[v0.4.0]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.3.0...sqlint/v0.4.0
[v0.3.0]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.2.1...sqlint/v0.3.0
[v0.2.1]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.2.0...sqlint/v0.2.1
[v0.2.0]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.1.2...sqlint/v0.2.0
[v0.1.2]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.1.1...sqlint/v0.1.2
[v0.1.1]: https://github.com/standards-lab/sqlate/compare/sqlint/v0.1.0...sqlint/v0.1.1
[v0.1.0]: https://github.com/standards-lab/sqlate/releases/tag/sqlint/v0.1.0
