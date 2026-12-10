# Changelog

All notable changes to the pgvector extension module
(`github.com/standards-lab/sqlate/postgres/pgvector`) are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the module adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html). This changelog covers this
sub-module only; the base module and the PostgreSQL dialect keep their own.

## [Unreleased]

### Changed

- The unit and integration tests sit in `test/` as an external test package, the integration
  ones still behind the `integration` build tag; `mise run integration` runs them there. The
  repository's check vets, fixes, and lints them with `-tags integration`. No exported API
  changes.
- The native-forms tests run `sqlint.Lint` on the samples, with pgvector as an extension of a
  stand-in engine, instead of decoding `sqlint.toml` and stripping comments and strings
  themselves. The module requires `github.com/standards-lab/sqlate/sqlint v0.5.1`, for the
  tests only; `github.com/BurntSushi/toml` is now indirect. No exported API changes.
- The `sqlate` requirement is v0.9.0, the `postgres` requirement is v0.10.0, and the `sqlint`
  requirement is v0.5.1.

## [v0.1.0] - 2026-11-24

The first release of the pgvector extension module. It imports only the standard library.

### Added

- `Extension`, pgvector's catalog name, `vector`.
- `Metric`, with `Name`, `Operator`, and `OpClass`, and the metric table of the `vector` type:
  `L2` (`l2`: `<->`, `vector_l2_ops`), `Cosine` (`cosine`: `<=>`, `vector_cosine_ops`), and
  `InnerProduct` (`inner product`: `<#>`, `vector_ip_ops`), returned in that order by `Metrics()`.
- `sqlint.toml` exporting pgvector's native forms for sqlint's `extensions` key: the six
  distance operators, the `vector` type where a type goes and `halfvec` and `sparsevec`
  anywhere, `USING hnsw` and `USING ivfflat`, fifteen functions called by name, and the
  `hnsw.*` and `ivfflat.*` settings.

Requires `github.com/standards-lab/sqlate v0.8.0` and
`github.com/standards-lab/sqlate/postgres v0.9.0` for the integration tier only; the package
imports neither.

[Unreleased]: https://github.com/standards-lab/sqlate/compare/postgres/pgvector/v0.1.0...HEAD
[v0.1.0]: https://github.com/standards-lab/sqlate/releases/tag/postgres/pgvector/v0.1.0
