# goal · go-maintenance

- **State:** brief ready
- **Task:** go-web-service
- **Branch:** go-web-service

## Tasks

1. [x] foundations
2. [x] sqlate
3. [x] go-core
4. [x] go-storage
5. [x] data-messaging
6. [x] libraries-l1
7. [x] sqlate-requirements
8. [x] libraries-l2
9. [x] docproc
10. [x] libraries-l3
11. [ ] go-web-service
12. [ ] webappgen
13. [ ] capstones
14. [ ] ai-hosting

## Task brief · go-web-service

**Problem**

go-web-service trails every workspace library this goal has released, along with its toolchain, its
OpenTelemetry modules, and three development images. It builds a retracted indirect lz4 release, and
its currency script can't see a go.mod `toolchain` line or a Go tool module. Two of the upgrades
change what its API answers, which its tests and documentation don't yet say.

**Behaviors**
1. Every pin currency reports is at its latest release, in both the service's module and slab's. The
   Go toolchain is 1.27.5, golangci-lint 2.16.0, and marathon 0.27.0.
2. The currency script is byte-identical to sqlate's. It reports and upgrades `toolchain` lines and
   Go tool modules, and the task descriptions and documentation say so.
3. Neither module's build list holds the retracted lz4 v4.1.28.
4. A listing page past the last reports the collection's `total`, with no items, for organizations
   and for documents. The API documentation says so.
5. A JSON command body with invalid UTF-8 or an unpaired surrogate escape answers 400, on a plain
   command and on an organization transfer, which decodes its own body. The API documentation says
   so, and slab's problems scenario shows it.
6. The configuration documentation lists the NATS `user`, `password`, `token`, and `creds_file`
   settings with their environment overrides. It says that only one form of credentials is allowed,
   and that the password and token belong in the secrets layer.
7. The development collector batches traces, metrics, and logs with the `queue_batch` processor, and
   starts without a deprecation warning for `batch`. Traces, metrics, and logs from the service
   still reach Tempo, Mimir, and Loki.
8. The tests that a state reset waits for a running sweep, and that the relay waits on the gate, use
   `testing/synctest` instead of a fixed sleep. Each fails when its wait is removed. If the relay
   test's connection to a closed port can't run in a bubble, that test keeps its sleep and the
   session brief says why.
9. The changelog's Unreleased section records the upgrades, the two API changes, the request
   metrics' lost attributes and body-size histograms, the NATS settings, and the collector change.
10. Otherwise the service's routes, configuration keys, and schemas are unchanged.

**Test seams**
- The repository's check and currency command, with `GOWORK=off`.
- The service's HTTP handlers, over the scripted database driver.
- The integration tier, against its containers.
- slab's problems scenario, against a running service.
- The observability containers, queried for one trace, one metric, and one log from the service.

**Slices**
1. **Upgrade go-web-service:** the shared currency script with its docs, every pin in both modules,
   the workflow and image pins, the collector's processor, and the unit tests the new counted page
   changes. Done when currency exits 0, lz4 is past v4.1.28, the three signals arrive, and the check
   and the integration tier pass.
2. **The API's changed answers, tested and documented:** behaviors 4-6, at the handlers, in the
   integration tier, and in slab. Done when the check, the integration tier, and the problems
   scenario pass.
3. **The two sleep-based tests:** behavior 8. Done when the check passes, under the race detector
   too.

Each slice adds its own changelog entries.

**Out of scope**
- slab's NATS credential flags, and its connection errors that print the NATS URL whole.
- Accepting a document or logo upload with no `Content-Type`.
- The integration tier's own fixed sleep in the sweep test, which runs against a live service.
- Adopting the CloudEvents JSON format go-core v0.15.0 adds.

**Door**

Two-way. The repository has no tags, and nothing requires it.

## Progress

slices 3/3 committed · standards ✓ · spec ✓ · editor ✓

## Decisions

- goal: a task groups only repositories that don't depend on each other, heavy repositories alone;
  each repository releases at its task's SHIP, with no `go.work` or `replace`.
- goal: a repository whose update changes nothing a consumer builds (tooling, CI, tests) tags no
  release; otherwise a patch for dependency bumps and fixes, a minor for features or breaks.
- goal: the shared `scripts/currency.sh` is fixed in sqlate to report the go.mod `toolchain` line
  and Go tool modules, not every indirect requirement (rolling-currency.md); each later Go
  repository copies it, and capstone-mikoshi patches its variant by hand.
- goal: pgvector 1.0.0 everywhere, the capstones included, with Mikoshi's HNSW scan mode
  rechecked; Mikoshi's own pgvector-upgrade task is dropped.
- foundations: under `MISE_ENV=agent`, `mise config get` without `-f` reads `mise.agent.toml`, so a
  script that reads a pin names its file with `-f`.
- go-core: tests show "nothing else happens" with `testing/synctest` bubbles, never an exported
  hook or a fixed sleep; later Go repositories' event-wait fixes follow it.
- goal: "test harness" and "agent harness" are both allowed, and prose qualifies "harness" where
  both meanings could apply; a container stack's task group names what runs (`blob:`, `db:`).
- libraries-l1: go-web-sdk v0.22.0's `web.DecodeJSON` answers 400 to invalid UTF-8 or an unpaired
  surrogate escape. capstone-bunrei and capstone-mikoshi decode request bodies with it and pin
  v0.21.0, so the capstones task takes the change with that upgrade.
- libraries-l2: webappgen pins the web template in its source (`TemplatePin`, `v0.17.0`), which
  currency doesn't report; webappgen's task moves it to `template/v0.18.0` and adapts to the new
  task modes.
- docproc: under `go test -cover`, a tooltest stand-in sets `GOCOVERDIR` from the
  `-test.gocoverdir` value its link records. In a binary built with `-cover` but no counters
  (`testing.Coverage() == 0`), it exits through `syscall.Exit`, since Go's exit hook would print
  "program not built with -cover". A repository whose tests re-execute the test binary as a
  stand-in follows this pattern.
- capstones: capstone-bunrei takes docproc v0.14.1, its `storage/v0.2.0` and `postgres/v0.2.0`
  (go-storage v0.9.0, sqlate v0.9.0, dialect v0.10.0), and docinfer v0.9.0 with its
  `postgres/v0.2.0`; its docproc-mail pin moves to 0.2.1. It holds docproc at v0.13.0 over
  v0.14.0's narrower text routing, which docinfer v0.9.0 also brings, so the capstones task's round
  asks whether the hold ends.
  capstone-mikoshi takes docproc v0.14.1 and docinfer v0.9.0, and capstone-data-intelligence takes
  docproc v0.14.1.
- libraries-l3: a web repository moves an indirect package in its lock when an advisory reaches it,
  though currency doesn't report it. webappgen's task does the same for its starter's lock, and the
  capstones task for capstone-mikoshi `web/`'s; both lock cross-spawn 7.0.6 and minimatch 11.0.9,
  which 7.1.2 and 11.0.12 fix.
- go-web-service: the collector batches with the `queue_batch` processor, not `batch`, which
  opentelemetry-collector-contrib 0.167.0 deprecates; its defaults send a batch at the same 8192
  items or 200 ms. ai-hosting's collector, at 0.166.0, still runs `batch`
  (`compose/otel-collector/otel-collector.yaml`), so ai-hosting's task makes the same change.

## Pending edits

- standards-lab · `context/agent-layout.md`: drop the "Second mise profiles" section and the two
  docs-corpus defects (the `fixtures` note in `email/generated/manifest.json`, and the probe
  minimums that copy the mise pins). `context/README.md`'s entry for the note then says "the
  agent-separation layout's defects", not "open question and defects".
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
- standards-lab · `roadmap/go-maintenance.toml`, the libraries-l2 summary: "go-ai's `tools/infer`
  tests stop reading test data across modules" becomes "go-ai's `tools/infer` integration suite
  skips when the root's test data is absent".
- standards-lab · `roadmap/go-maintenance.toml`, the webappgen summary: add "its
  go-web-sdk-template pin moved to `template/v0.18.0`".
- standards-lab · `context/blobfs-composition.md`, "An exact total reads the whole directory":
  "The window count that produces an exact total" becomes "The count that produces an exact
  total"; blobfs v0.9.0 counts with sqlate v0.9.0's one-row count.
- standards-lab · `context/sqlate-library-support.md`: cull "A cheaper counted page on
  PostgreSQL"; sqlate v0.9.0 built it as the counted pattern itself, not an overlay.
- standards-lab · `context/agent-layout.md`, "Defects": drop the item on docproc's tooltest
  stand-ins under `go test -cover` and `tools/ooxml`'s currency reporting the root's pin.
- standards-lab · `roadmap/go-maintenance.toml`, the docproc summary: name onenote_parser 2.1.1's
  fix for GHSA-m4pm-6wqh-gmjr beside the RUSTSEC patches.
- standards-lab · `context/agent-layout.md`, "Defects": add that docproc's `tools/currency.sh` and
  `tools/mail`'s `currency` and `upgrade` tasks match a hold's name as a regular expression;
  `scripts/currency.sh` matches it literally since the docproc task.
- standards-lab · `roadmap/go-maintenance.toml`, libraries-l3: `repos` becomes docinfer,
  web-tooling, web-foundation, web-icons, web-components, and web-app-sdk; `name` becomes "The
  third-layer libraries and the web repositories current"; `summary` becomes "docinfer's
  `cmd/docinfer` integration suite skips when the root's test data is absent; docinfer takes its
  currency. The five web repositories lock cross-spawn and minimatch past their advisories and take
  their currency, and web-tooling and web-components return chrome-headless-shell to the Stable
  channel."
- standards-lab · `roadmap/go-maintenance.toml`, the webappgen summary: add "its starter's lock
  moved past the cross-spawn and minimatch advisories".
- standards-lab · `roadmap/go-maintenance.toml`, the capstones summary: add "Mikoshi `web/`'s lock
  moved past the cross-spawn and minimatch advisories".
- standards-lab · `context/agent-layout.md`, "Defects": drop the item on test data read across
  modules; go-ai and docinfer both skip when it is absent.
- standards-lab · `context/agent-layout.md`, "Defects": add that the web repositories' currency
  says nothing when the chrome-headless-shell pin is ahead of the Stable channel, since
  `mise outdated` reports only older pins.
- architecture · `principles/rolling-currency.md`, "Which versions the principle covers", the
  paragraph on indirect dependencies: add a second exception, that an indirect package in a lock
  moves when a published advisory reaches it, to a release its dependents' ranges admit, though the
  currency report doesn't name it. The architect agreed at libraries-l3's brief.
- standards-lab · `context/agent-layout.md`, "Defects": drop go-web-service's stale-branch item; the
  branches are gone from GitHub.
- standards-lab · `roadmap/go-maintenance.toml`, the go-web-service summary: drop "the stale
  `origin/adopt` and `origin/architecture` branches removed".
- standards-lab · `context/agent-layout.md`, "Defects": add that go-web-service's slab prints the
  NATS URL whole in its connection errors (`tools/slab/events/broker.go`), any credentials in it
  included, and has no flags for the credentials go-messaging/nats v0.11.0 takes.
- standards-lab · `context/agent-layout.md`, "Defects": add that the development Grafana in
  go-web-service and ai-hosting gives anonymous users the Admin role
  (`compose/grafana/Dockerfile`), and that Grafana 13.3.2 and 13.4.0 warn that anonymous access
  will support only the viewer role.
