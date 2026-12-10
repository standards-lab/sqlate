# goal · go-maintenance

- **State:** building
- **Task:** sqlate-requirements
- **Branch:** sqlate-requirements

## Tasks

1. [x] foundations
2. [x] sqlate
3. [x] go-core
4. [x] go-storage
5. [x] data-messaging
6. [x] libraries-l1
7. [ ] sqlate-requirements
8. [ ] libraries-l2
9. [ ] docproc
10. [ ] libraries-l3
11. [ ] go-web-service
12. [ ] webappgen
13. [ ] capstones
14. [ ] ai-hosting

## Task brief · sqlate-requirements

**Problem**

sqlate's earlier task released `v0.9.0` and `postgres/v0.10.0` but left its sub-modules behind:
sqlint requires sqlate v0.8.0, and pgvector requires the PostgreSQL dialect v0.9.0, so sqlate's
currency fails. sqlint's command links sqlate's pattern catalog, so sqlint built where nothing
selects sqlate v0.9.0 lints against the counted pattern v0.9.0 replaced. sqlint is a tool in every
later task's repository that runs SQL, so it releases before them.

**Behaviors**
1. sqlint requires sqlate v0.9.0, and its check passes. No exported API changes.
2. sqlint's changelog carries a dated v0.5.1 entry naming the sqlate v0.9.0 requirement, with its
   "Requires" line and link references comparing `sqlint/v0.5.0` with `sqlint/v0.5.1`.
3. pgvector requires the PostgreSQL dialect v0.10.0 and, once `sqlint/v0.5.1` releases, sqlint
   v0.5.1. Its unit and live suites pass. No exported API changes.
4. pgvector's changelog names those requirements under Unreleased; pgvector tags no release.
5. sqlate's root changelog preamble names pgvector among the sub-modules that keep their own.
6. On sqlate's main after the last merge, sqlate's currency exits 0 and its check passes.

**Test seams**
- sqlate's check per module with `GOWORK=off`; its acceptance run for pgvector's live suite; its
  currency command.

**Slices**
1. Upgrade sqlate: sqlint to sqlate v0.9.0, pgvector to the dialect v0.10.0, both changelogs and
   the root preamble. Done when currency reports at most pgvector's sqlint item, with the check
   passing.
2. Date sqlint's v0.5.1 entry, so SHIP releases `sqlint/v0.5.1` from that merge.
3. After `sqlint/v0.5.1` releases, a requirement PR moves pgvector to sqlint v0.5.1 and updates
   its Unreleased entry. Done when currency exits 0 on main with the check passing.

**Out of scope**

A pgvector release. Consumers' upgrades, which later tasks take through their currency.

**Door**

The `sqlint/v0.5.1` tag is one-way; the requirement moves are two-way.

**Release**

`sqlint/v0.5.1`

## Progress

slices 2/2 committed (slice 3 follows the tag) · standards ✓ (no fixes) · spec ✓ (no gaps) · editor ✓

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
- standards-lab · `context/agent-layout.md`, "Defects": drop the item on go-core and sqlate
  waiting on CI inside `[remote] merge`; both now wait through `[remote] checks`.
- standards-lab · `context/agent-layout.md`, "Defects", the bash 3.2 item: replace "which
  capstone-mikoshi `web/`'s shell step uses, if Mikoshi supports macOS" with "which the shared
  `scripts/currency.sh` uses, in sqlate, go-core, and each Go repository that copies it, as does
  capstone-mikoshi `web/`'s shell step if Mikoshi supports macOS".
- architecture · `standards/go-elemental/principles/release-and-ci.md`, "Containers for tests and
  development": "A test-only harness" becomes "A test-only stack", and "A harness's tasks"
  becomes "A stack's tasks".
- standards-lab · `context/agent-layout.md`, "Defects": drop the item on `up` and `down` taking no
  group; go-storage's container tasks are now `blob:`, and go-messaging's `db:`, `nats:`, and
  `stack:`.
- architecture · `standards/go-elemental/principles/tests-and-docs.md`, "Integration toolkits and
  harness rules": add that "harness" there means a test harness a suite builds on a toolkit; an
  agent harness is the other meaning, and prose qualifies the word where both could apply.
- standards-lab · `context/agent-layout.md`, "Defects": add that web-tooling and web-components
  pin chrome-headless-shell 160.0.8195.19, a Beta build taken as Stable from a stale mise
  version-list cache; they return to the Stable channel's version (159.0.8154.59 today).
