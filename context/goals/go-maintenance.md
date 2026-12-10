# goal · go-maintenance

- **State:** building
- **Task:** libraries-l1
- **Branch:** libraries-l1

## Tasks

1. [x] foundations
2. [x] sqlate
3. [x] go-core
4. [x] go-storage
5. [x] data-messaging
6. [ ] libraries-l1
7. [ ] libraries-l2
8. [ ] docproc
9. [ ] libraries-l3
10. [ ] go-web-service
11. [ ] webappgen
12. [ ] capstones
13. [ ] ai-hosting

## Task brief · libraries-l1

**Problem**

go-web-sdk's `web.DecodeJSON` accepts a body that isn't valid UTF-8, or that holds a lone-surrogate
escape, and quietly replaces the bad text, so a handler works with text the client never sent.
go-web-sdk, go-observability, and go-cli-sdk trail their currency and run the old currency script,
which reports every indirect requirement. go-web-sdk still proves "nothing else happens" with
fixed-time waits, which the goal replaced with `testing/synctest` bubbles. web-foundation trails
its currency.

**Behaviors**
1. `web.DecodeJSON` answers 400 to a body with invalid UTF-8, or with a lone-surrogate escape
   (`\uD800`) in any string. Valid UTF-8 and paired surrogates decode as before; every other v1
   behavior stays: error text, 413 when the body limit trips, refusal of trailing data. Its godoc
   and the requests-and-responses page state the refusal; the CHANGELOG marks it Breaking.
2. go-observability's server metrics follow otelhttp v0.73.0's defaults: no `server.address` or
   `server.port`, and body-size metrics only when otelhttp's own environment variable turns them
   on. A Breaking line in its CHANGELOG says so; `Config` gains no field.
3. go-web-sdk's three "nothing else happens" checks (Shutdown serves nothing more; no keepalive
   after a stream ends, twice) prove it in `synctest` bubbles with no fixed-time wait; the
   Shutdown check runs over an in-memory listener.
4. go-web-sdk, go-observability, and go-cli-sdk run the shared currency script (toolchain line, Go
   tool modules, direct requirements), each currency task described as sqlate's is.
5. Each repository's currency is clean, or reports only held items, with its check passing. In
   web-foundation the only item that may remain is chrome-headless-shell 159 → 160, a stale
   mise cache report; Chrome for Testing's Stable is still 159.

**Test seams**
- `web.DecodeJSON` through an `http.Handler` driven by `httptest`.
- `web.Server` Start/Shutdown and `EventStream` inside `synctest` bubbles.
- `observability.NewMiddleware` read through an in-test metric reader.
- Each repository's currency command and check.

**Slices**
1. go-web-sdk upgrade: the shared currency script and every trailing item in both modules,
   rate-limit's go-web-sdk requirement included.
2. go-observability upgrade: the shared currency script and every trailing item in both modules,
   otelhttp v0.73.0 with its defaults as Behavior 2 says.
3. go-cli-sdk upgrade: the shared currency script and every trailing item.
4. web-foundation upgrade: every trailing item except chrome-headless-shell, which stays at
   159.0.8154.59. Done when currency exits 0 after refreshing mise's cached list, or reports only
   that item, with the check passing.
5. DecodeJSON refusal: Behavior 1 with its tests, docs, and CHANGELOG entry.
6. synctest waits: Behavior 3; if Shutdown can't run over an in-memory listener in a bubble, the
   builder escalates.

Slices 1–3 are each done when the repository's currency exits 0 or reports only held items, with
its check passing.

**Out of scope**

Rewording "harness" in go-web-sdk's webtest or README, now allowed. Merged work in other
repositories. The Chrome 160-as-Stable pins in web-tooling and web-components (a pending defect
edit). A `Config` field for otelhttp options. Any other change to DecodeJSON's v1 behavior. Any
web-foundation release.

**Door**

One-way for the six release tags, since a pushed tag reaches consumers; everything else is
two-way until SHIP.

**Release**

- go-web-sdk `v0.22.0`; then `middleware/rate-limit/v0.6.0` after a requirement PR moves
  rate-limit to v0.22.0.
- go-observability `v0.5.0`; then `otlp/v0.5.0` after a requirement PR moves otlp to v0.5.0.
- go-cli-sdk `v0.5.0`.
- web-foundation tags nothing.

## Progress

slices 0/6 committed · standards — · spec — · editor —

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
- data-messaging: the "harness" rule covers prose and task names, not Go identifiers;
  `messagingtest.QueueHarness` keeps its name.
- libraries-l1: go-observability takes otelhttp v0.73.0's defaults: no `server.address` or
  `server.port` on server metrics, body-size metrics only through otelhttp's environment
  variable, and no `Config` field.
- libraries-l1: `web.DecodeJSON` decodes through `jsontext` with v1's default options and
  `AllowInvalidUTF8(false)`, refusing invalid UTF-8 and lone surrogates with 400.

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
