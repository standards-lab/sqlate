# goal · go-maintenance

- **State:** brief ready
- **Task:** webappgen
- **Branch:** webappgen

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
11. [x] go-web-service
12. [ ] webappgen
13. [ ] capstones
14. [ ] ai-hosting

## Task brief · webappgen

**Problem**

webappgen trails its Go requirements, its tools, its workflow actions, and two of the layers its
written projects pin. Its service-app kind still copies go-web-sdk-template v0.17.0, and the starter
it writes still locks cross-spawn 7.0.6 and minimatch 11.0.9, which have published advisories. Its
currency script isn't the shared one that every other Go repository now runs. Two claims are
unproven: that the agent's argument-forwarding task survives macOS's bash 3.2, and that the browser
pins work on macOS. The goal record and the agent-layout note each state one of these questions
wrongly or too broadly.

**Behaviors**
1. Every pin currency reports is at its latest release:
   - the CLI's Go module: go-core v0.15.0 and go-cli-sdk v0.5.0;
   - the service-app kind: go-web-sdk-template `template/v0.18.0` and gonew's x/tools v0.54.0;
   - every mise tool, with Go at 1.27.5, golangci-lint at 2.16.0, marathon at 0.27.0, and
     chrome-headless-shell at 159.0.8154.59;
   - the workflows' actions;
   - every starter package and layer tag, with web-foundation at v0.6.0 and web-components at
     v0.11.0.
   rolldown moves to the version vite 8.4.2 accepts, and typescript stays inside typescript-eslint's
   peer range. The starter's tool pins and the service-app kind's air pin still equal the CLI's.
   Each Chrome platform's checksum and size match its downloaded archive.
2. `mise run currency` runs sqlate's shared currency script, byte-identical, in its report mode. A
   second script reports the template and gonew pins and the starter's packages and layer tags.
   Currency fails when either script reports a trailing pin or fails. webappgen has no
   `mise run upgrade`. The task's description and the contributor documentation say why: the
   starter copies the CLI's tool pins, and Chrome's checksums are taken by hand.
3. The starter's lock holds no cross-spawn below 7.1.2 and no minimatch below 11.0.12. An OSV query
   of every package in the lock names no advisory.
4. `new service-app` copies go-web-sdk-template v0.18.0 and writes the client into it. The written
   service passes its check and serves the client, as before.
5. `inject service-app` wires a v0.18.0 copy. A v0.17.0 copy is refused:
   - nothing is written, and the run exits 1;
   - every edit is printed;
   - the differences named are the tool table and the check and integration CI jobs.
6. In a written project, of either kind, the Settings dialog shows a fifth theme row, Code lines,
   with wrap and scroll. A choice in it applies to the page and is stored at once, as the other
   rows' choices are. On a short screen, at a wide and at a 390px width, the dialog stays on the
   screen with its header in view, and its body scrolls. Nothing scrolls sideways. The written
   project's own documentation and webappgen's describe the dialog's five rows.
7. The agent's Go-step task, run by bash 3.2.57:
   - runs every gate when given no arguments;
   - runs only the named gates when given some.
   A plain `"$@"` is tried there too, with and without arguments, and the session brief reports
   all three results.
8. The context states what the task proved:
   - webappgen's capability map names template v0.18.0;
   - the goal record drops the libraries-l2 claim that currency doesn't report `TemplatePin`;
   - a pending edit narrows the agent-layout note's bash 3.2 item to what the probe showed;
   - a pending edit records the shared script's macOS defects, `mapfile` and `sed -i -E`, for a
     later task.
9. The changelog's v0.5.0 section records:
   - the upgrades;
   - the Settings row;
   - the template's move, with a migration line for a service copied from v0.17.0: run webappgen
     v0.4.0, or bring its tool table and CI jobs to v0.18.0 first;
   - the lock's advisories;
   - the limit that a written service's `mise run currency` and `mise run upgrade` need bash 4 or
     later on macOS.
10. Otherwise the CLI's commands, flags, output, and the files each kind writes are unchanged.

**Test seams**
- The repository's check and currency command, with `GOWORK=off`.
- The integration tier, offline: `new` and `inject` for each kind, then the written project's check,
  its browser tier included, and the written service's build, tests, and served client.
- The written project's browser tier, at a wide and a 390px width.
- The `bash:3.2.57-alpine3.25` container, running the agent task against a stub step script.
- OSV's batch query, over the regenerated lock.
- Each Chrome archive, downloaded and hashed.

**Slices**
1. **Upgrade webappgen**, covering behaviors 1-6 and the context's capability map:
   - the shared currency script beside webappgen's own, with their documentation;
   - every pin;
   - the template's new anchors, fixtures, goldens, and the tests' version literals;
   - the two layers, with the Settings test and documentation;
   - the regenerated lock, rerunning currency after vite moves so rolldown follows.
   Done when:
   - currency exits 0;
   - OSV names no advisory in the lock;
   - the check and the integration tier pass;
   - the Settings dialog's captures, at 1280px and at 390px wide on a 200px-tall screen, with all
     five rows and the preview overflowing the body, show the header in view, the body scrolling,
     and no sideways scroll.
2. **The macOS proof:** behavior 7, each macOS Chrome archive hashed against its pin, and the record's
   corrections in behavior 8. Done when the container's three runs are recorded, both macOS
   checksums match, and the check passes.
3. **Release prep:** the v0.5.0 section of behavior 9. Done when the check passes, and the release
   workflow's pack script, run against a local tag, builds four binaries stamped v0.5.0. The tag is
   then deleted, unpushed.

Slice 1 adds its changelog entries under Unreleased, and slice 3 turns them into the v0.5.0 section.

**Out of scope**
- Loosening `inject`'s exact-version anchors, so that a service that ran `mise run upgrade` can take
  a client.
- The starter's currency script ignoring a failed typescript-eslint lookup.
- Fixing the shared currency script's `mapfile` and `sed -i -E` on macOS, in sqlate or its copies.
- Adopting web-components' opt-in elements and properties, or a hold list, in the starter.
- Waiting on, or gating the release on, the macOS workflow. The session brief reports its state.

**Door**

One-way for the `v0.5.0` tag, which publishes binaries that `mise use` installs. Everything else
is two-way.

**Release**

`v0.5.0`

## Progress

slices 3/3 committed · standards ✓ · spec ✓ · editor ✓
- slice 2: `.agent/mise-tasks/check/go`'s `${1+"$@"}` and a plain `"$@"` each forward no arguments
  and two arguments correctly under bash 3.2.57, 4.0.44, and 4.1.17 (`bash:<v>` containers, stub
  step script); `mapfile` fails under 3.2 (exit 127). The macOS Chrome archives' sha256 and sizes
  match the pins. BSD sed's `-i -E` wasn't checked: no BSD sed here.
- slice 3: `scripts/pack.sh v0.5.0` on a local, deleted tag built four binaries stamped v0.5.0.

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
  though currency doesn't report it. The capstones task does so for capstone-mikoshi `web/`'s lock,
  which holds cross-spawn 7.0.6 and minimatch 11.0.9; 7.1.2 and 11.0.12 fix them.
- go-web-service: the collector batches with the `queue_batch` processor, not `batch`, which
  opentelemetry-collector-contrib 0.167.0 deprecates; its defaults send a batch at the same 8192
  items or 200 ms. ai-hosting's collector, at 0.166.0, still runs `batch`
  (`compose/otel-collector/otel-collector.yaml`), so ai-hosting's task makes the same change.
- webappgen: the shared `scripts/currency.sh` fails under macOS's bash 3.2 on `mapfile` in every
  mode, and its `upgrade` mode is expected, unverified, to fail on BSD sed's `-i -E`; webappgen and
  template v0.18.0 ship it anyway, and a later task fixes sqlate's script and every copy.
- webappgen: falsified, that `"$@"` under `set -u` fails given no arguments before bash 4.1. A
  plain `"$@"` and `${1+"$@"}` both forward zero and two arguments on bash 3.2.57, 4.0.44, and
  4.1.17, so a task needn't rewrite `"$@"` for macOS.
- webappgen: bash 3.2 behavior is checked in the `bash:3.2.57-alpine3.25` container, as webappgen's
  probe was; the capstones task checks Mikoshi `web/`'s `mapfile` there.
- webappgen: released on the Linux check without waiting on the macOS workflow, whose runner queue
  can hold it indefinitely; a macOS failure after the tag gets a patch release.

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
- standards-lab · `context/agent-layout.md`, "Defects": replace the bash 3.2 item with "macOS's
  bash 3.2 lacks `mapfile`, which the shared `scripts/currency.sh` runs in every mode, in sqlate and
  each repository that copies it, webappgen and go-web-sdk-template included, as does
  capstone-mikoshi `web/`'s shell step if Mikoshi supports macOS. The script's `upgrade` mode also
  runs `sed -i -E`, which BSD sed is expected to reject; no BSD sed has run it. A later task fixes
  both in sqlate's script and every copy." The webappgen task showed the `"$@"` half wrong.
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
- standards-lab · `roadmap/go-maintenance.toml`, the webappgen summary becomes "Its agent task's
  `"$@"` proved under bash 3.2; its go-web-sdk-template pin moved to `template/v0.18.0`; its
  starter took web-foundation v0.6.0 and web-components v0.11.0, with the Settings dialog's Code
  lines row, and its lock moved past the cross-spawn and minimatch advisories; it took the shared
  currency script and its currency."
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
- standards-lab · `context/agent-layout.md`, "Defects": add that webappgen's `inject service-app`
  anchors on go-web-sdk-template's exact tool versions (`internal/serviceapp/config.go`), so it
  refuses a service that has run `mise run upgrade`.
- standards-lab · `context/agent-layout.md`, "Defects": add that webappgen's starter
  `scripts/currency.sh`, which every written project gets, ignores a failed lookup of
  typescript-eslint's peer range or vite's rolldown range, each nested in another lookup.
