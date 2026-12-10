# goal · go-maintenance

- **State:** idle
- **Task:** none
- **Branch:** none

## Tasks

1. [x] foundations
2. [x] sqlate
3. [x] go-core
4. [x] go-storage
5. [x] data-messaging
6. [x] libraries-l1
7. [ ] libraries-l2
8. [ ] docproc
9. [ ] libraries-l3
10. [ ] go-web-service
11. [ ] webappgen
12. [ ] capstones
13. [ ] ai-hosting

## Decisions

- goal: a task groups only repositories that don't depend on each other, heavy repositories alone;
  each repository releases at its task's SHIP, with no `go.work` or `replace`.
- goal: a repository whose update changes nothing a consumer builds (tooling, CI, tests) tags no
  release; otherwise a patch for dependency bumps and fixes, a minor for features or breaks.
- goal: the shared `scripts/currency.sh` is fixed in sqlate to report the go.mod `toolchain` line
  and Go tool modules, not every indirect requirement (rolling-currency.md); each later Go
  repository copies it, the templates replace their old copy and `upgrade.sh` with it, and
  docproc and capstone-mikoshi patch their variants by hand.
- goal: pgvector 1.0.0 everywhere, the capstones included, with Mikoshi's HNSW scan mode
  rechecked; Mikoshi's own pgvector-upgrade task is dropped.
- sqlate: the counted page writes the base and filters twice, sharing each `$n`, not once in a
  CTE: PostgreSQL materializes a twice-read CTE, and `NOT MATERIALIZED` needs an overlay.
- sqlate: a reserved `sqlate_row`, non-null on real rows, marks the empty page's placeholder row;
  a nullable key field can't.
- foundations: under `MISE_ENV=agent`, `mise config get` without `-f` reads `mise.agent.toml`, so a
  script that reads a pin names its file with `-f`.
- go-core: tests show "nothing else happens" with `testing/synctest` bubbles, never an exported
  hook or a fixed sleep; later Go repositories' event-wait fixes follow it.
- go-core: tags no release; its consumer-built code is unchanged from v0.15.0.
- goal: "test harness" and "agent harness" are both allowed, and prose qualifies "harness" where
  both meanings could apply; a container stack's task group names what runs (`blob:`, `db:`).
- go-storage: the providers tag after a requirement PR moves them to the new base's tag.
- data-messaging: `nats.Config` and `nats.QueueConfig` take one credential form: user and
  password, a token, or a creds file; a bare nkey seed and an inline JWT wait for a deployment.
- data-messaging: a NATS URL carrying credentials keeps working; connect errors name servers as
  `scheme://host:port`, never with userinfo.
- libraries-l1: go-web-sdk v0.22.0's `web.DecodeJSON` answers 400 to invalid UTF-8 or an unpaired
  surrogate escape; go-web-service's task takes it with that upgrade.
- libraries-l1: go-observability's `Config` gains no field for otelhttp options; a consumer
  turns on body-size metrics through otelhttp's `OTEL_GO_X_HTTP_METRICS_OPTIN`.

## Pending edits

- standards-lab · `context/agent-layout.md`: drop the "Second mise profiles" section and the two
  docs-corpus defects (the `fixtures` note in `email/generated/manifest.json`, and the probe
  minimums that copy the mise pins).
- standards-lab · `roadmap/v1.harness.toml`, `layout-lint`: replace "Until the linked note's
  question on second mise profiles is settled, the lint allows …" with: the lint allows a profile
  that holds only tools and is named for its `MISE_ENV`, as agent-separation.md allows, and a
  tool's `.state/` beside `.agent/state/`.
- standards-lab · `roadmap/go-maintenance.toml`, `data-messaging`: replace ", gains a CI
  integration job, and fixes its `text` helper's lost Scan error" with "and gains a CI integration
  job" (go-database's helper already reports the error), and replace "Both take sqlate v0.9.0
  and their currency." with "Both take the shared currency script, sqlate v0.9.0, and their
  currency."
- standards-lab · `roadmap/go-maintenance.toml`, `go-web-service`: add that its organization
  database test, which asserts `COUNT(*) OVER () AS sqlate_total`, changes with sqlate v0.9.0.
- standards-lab · `roadmap/go-maintenance.toml`, `sqlate`: replace "a scalar-subquery count" with
  "a one-row count joined to the page", and "the live `text` helper's lost Scan error" with "the
  test helpers' lost Scan errors".
- standards-lab · `context/agent-layout.md`, "Defects": drop the item on go-core and sqlate
  waiting on CI inside `[remote] merge`; both now wait through `[remote] checks`.
- standards-lab · `context/agent-layout.md`, "Defects", the bash 3.2 item: replace "which
  capstone-mikoshi `web/`'s shell step uses, if Mikoshi supports macOS" with "which the shared
  `scripts/currency.sh` uses, in sqlate, go-core, and each Go repository that copies it, as does
  capstone-mikoshi `web/`'s shell step if Mikoshi supports macOS".
- architecture · `standards/go-elemental/principles/release-and-ci.md`, "Containers for tests and
  development": "A test-only harness" becomes "A test-only stack", and "A harness's tasks"
  becomes "A stack's tasks".
- standards-lab · `roadmap/go-maintenance.toml`, `go-storage`: replace "transfermanager's log
  output goes through the application's logger" with "transfermanager writes nothing to the
  standard logger".
- standards-lab · `context/agent-layout.md`, "Defects": drop the item on `up` and `down` taking no
  group; go-storage's container tasks are now `blob:`, and go-messaging's `db:`, `nats:`, and
  `stack:`.
- architecture · `standards/go-elemental/principles/tests-and-docs.md`, "Integration toolkits and
  harness rules": add that "harness" there means a test harness a suite builds on a toolkit; an
  agent harness is the other meaning, and prose qualifies the word where both could apply.
- standards-lab · `context/agent-layout.md`, "Defects": add that web-tooling and web-components
  pin chrome-headless-shell 160.0.8195.19, a Beta build taken as Stable from a stale mise
  version-list cache; they return to the Stable channel's version (159.0.8154.59 today).
- standards-lab · `roadmap/go-maintenance.toml`, `go-web-service`: add that it takes go-web-sdk
  v0.22.0, whose `web.DecodeJSON` answers 400 to a body with invalid UTF-8 or an unpaired
  surrogate escape.
