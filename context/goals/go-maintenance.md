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
7. [x] sqlate-requirements
8. [x] libraries-l2
9. [x] docproc
10. [x] libraries-l3
11. [x] go-web-service
12. [x] webappgen
13. [x] capstones
14. [ ] ai-hosting

## Task brief · capstones

**Problem**

The three capstones trail the libraries this goal released. Bunrei holds docproc at v0.13.0, but every newer docproc and docinfer module requires v0.14.1. So Bunrei reads as text some content that Mikoshi already types as binary. Mikoshi and capstone-data-intelligence build pgvector 0.8.7, held for a task that no longer exists, and their existing databases must reach 1.0.0 without losing data. Bunrei and Mikoshi decode request bodies with go-web-sdk v0.21.0, so nothing tests the new 400 on invalid UTF-8 where callers send bodies. Mikoshi `web/` has three problems:
- its lock holds cross-spawn and minimatch versions with published advisories;
- its shell check step fails under macOS's bash 3.2;
- two of its own code blocks would ignore the Code lines preference that the new layers add.

No capstone runs the shared currency script, and Mikoshi's variant doesn't report its sqlint tool. Mikoshi and the integration root pin Bunrei's client and image, so Bunrei's release has to reach them.

**Behaviors**
1. Every pin each capstone's currency reports is at its latest release, and no capstone keeps a hold:
   - Bunrei, root and client: docproc v0.14.1, docinfer v0.9.0, go-web-sdk v0.22.0, and the storage, database, messaging, and sqlate modules; its docproc-mail pins at 0.2.1 and docproc-onenote at 0.1.3;
   - Mikoshi: the same Go modules, its sqlint tool at v0.5.1, node 26.15.0, pnpm 12.29.0, web-components v0.11.0, and web-foundation v0.6.0;
   - every capstone: the marathon plugin at 0.27.0, golangci-lint at 2.16.0, and uv at 0.13.14 where pinned.
2. Bunrei's image changelog records docproc v0.14's narrower text routing as a break. Content that holds a control byte, or is neither UTF-8 nor windows-1252, now yields no text output.
3. Shared currency script:
   - Bunrei and capstone-data-intelligence run sqlate's shared currency script, byte-identical, in report and upgrade modes.
   - Each also has a second script for its extra scans: Bunrei's image and tool release pins, and capstone-data-intelligence's PEP 723 script pins.
   - Currency fails when either script reports a trailing pin or fails.
   - Bunrei's upgrade also moves action and Dockerfile pins, and its separate upgrade task is gone.
   - Mikoshi's variant also reports tool modules and a toolchain line.
4. Mikoshi and capstone-data-intelligence build PostgreSQL with pgvector 1.0.0. Take a database created at 0.8.7, holding embeddings and their index. After Mikoshi starts against the rebuilt server, the database reports extension version 1.0.0, its rows are intact, and a search returns the same hits as before the update.
5. Mikoshi's search keeps its relaxed iterative scan, set in each search transaction. Its documentation says why the explicit setting stays: the nearest-neighbour read re-sorts its candidates by exact distance, so pgvector 1.0.0's strict default would cost time and gain nothing.
6. At least one of Bunrei's handlers and one of Mikoshi's refuse a JSON command body that holds invalid UTF-8 or an unpaired surrogate escape. The refusal is a 400 and changes nothing. Valid bodies decode as before.
7. Mikoshi `web/`'s lock holds no cross-spawn below 7.1.2 and no minimatch below 11.0.12. An OSV query of every package in the lock names no advisory.
8. Mikoshi `web/`'s shell check step runs under bash 3.2.57 and finds the same scripts as before.
9. Code lines in Mikoshi's client:
   - The Settings dialog shows a fifth row, Code lines, with wrap and scroll.
   - The analysis origin's schema and a pending call's arguments follow that choice, as the chat thread's code blocks do.
   - At 1280px and 390px wide, under each choice, nothing scrolls the page sideways: a wrapped block breaks its lines, and a scrolled block scrolls in its own box.
   - The client's documentation describes the row and the two blocks.
10. Mikoshi's marathon configuration waits on CI through its checks command, not inside merge.
11. After Bunrei releases, Mikoshi requires client v0.4.1, and both stacks run Bunrei's image 0.2.0.
12. The context states what the task changed:
    - Mikoshi's goal record drops its pending edits on the older template currency script and on the dataset loader's docproc v0.14.0.
    - Pending edits for the coordinator:
      - narrow the agent-layout note's bash 3.2 item so it no longer names Mikoshi `web/`;
      - update the capstones summary;
      - settle bunrei-backlog's docproc v0.14.0 item and its upgrade-pins item;
      - settle Mikoshi's backlog item on Bunrei's next image taking nats v0.10.1.
    - No HOLDS line names the dropped pgvector-upgrade task.
13. Bunrei's client changelog records v0.4.1. Its image changelog records v0.2.0, which carries Go 1.27.5, nats v0.10.1, the 400 on invalid UTF-8, the narrower routing, docproc-mail 0.2.1, and onenote's fix for GHSA-m4pm-6wqh-gmjr.
14. Otherwise each service's API, events, and client screens are unchanged.

**Test seams**
- Each capstone's check and currency command, with `GOWORK=off`.
- Bunrei's and Mikoshi's integration tiers, and Bunrei's image tier.
- The handlers' unit tests, through HTTP.
- A development stack started at pgvector 0.8.7, loaded and searched, then rebuilt at 1.0.0.
- Mikoshi `web/`'s browser tier, and its screenshots at 1280px and 390px.
- The `bash:3.2.57-alpine3.25` container, running the shell step.
- OSV's batch query, over the regenerated lock.

**Slices**
1. **Upgrade Bunrei**: behaviors 1–3 and 6 for Bunrei, with changelog entries under Unreleased. Done when currency exits 0 and the check, integration tier, and image tier pass.
2. **Upgrade Mikoshi**: behaviors 1, 3–7, and 10 for Mikoshi. Done when:
   - currency exits 0;
   - OSV names no advisory in the lock;
   - the check and the integration tier pass;
   - the stack proof of behavior 4 is recorded: the extension version before and after, the row counts, and the search's hits.
3. **Upgrade capstone-data-intelligence**: behaviors 1, 3, and 4 there. Done when currency exits 0, the check passes, and the stack's Mikoshi 0.2.0 starts on the rebuilt server with its extension at 1.0.0.
4. **Code lines and bash 3.2 in Mikoshi's client**: behaviors 8 and 9. Done when:
   - the container run passes;
   - the check passes;
   - captures of the two blocks, with an over-long schema line and an over-long argument, at 1280px and 390px in wrap and in scroll, show nothing scrolling sideways;
   - captures of the Settings dialog at both widths on a 200px-tall screen show its header in view, its body scrolling, and nothing scrolling sideways.
5. **Context and Bunrei's release prep**: behaviors 12 and 13. Done when the check passes in each repository.
6. **Pins**: behavior 11. It runs at SHIP, after Bunrei merges and releases, on Mikoshi's and capstone-data-intelligence's still-open branches.
   - Checkpoint 1, before the slice starts: `client/v0.4.1` and `image/v0.2.0` are released, and the image the release workflow published can be pulled.
   - Checkpoint 2, at its end: both repositories' checks pass and Mikoshi's currency exits 0. The two repositories then merge.

**Out of scope**
- The `sl-call-decisions` tag that Mikoshi's own component and web-components' both register.
- CI for capstone-data-intelligence.
- Bash 4 constructs in capstone-data-intelligence's scripts and in the shared script's copies.
- pgvector 1.0.0's build on aarch64 musl.
- A Mikoshi image release.

**Door**

One-way for Bunrei's `client/v0.4.1` and `image/v0.2.0`, which publish a module version and an image. An updated development database is also one-way, because pgvector ships no downgrade path: going back means resetting its volume. Mikoshi and capstone-data-intelligence merge without tags, and their changes are two-way.

**Release**

- capstone-bunrei: `client/v0.4.1`, then `image/v0.2.0`.

## Decisions

- goal: a task groups only repositories that don't depend on each other, heavy repositories alone;
  each repository releases at its task's SHIP, with no `go.work` or `replace`.
- goal: a repository whose update changes nothing a consumer builds (tooling, CI, tests) tags no
  release; otherwise a patch for dependency bumps and fixes, a minor for features or breaks.
- goal: the shared `scripts/currency.sh` is fixed in sqlate to report the go.mod `toolchain` line
  and Go tool modules, not every indirect requirement (rolling-currency.md); each later Go
  repository copies it.
- foundations: under `MISE_ENV=agent`, `mise config get` without `-f` reads `mise.agent.toml`, so a
  script that reads a pin names its file with `-f`.
- go-core: tests show "nothing else happens" with `testing/synctest` bubbles, never an exported
  hook or a fixed sleep; later Go repositories' event-wait fixes follow it.
- goal: "test harness" and "agent harness" are both allowed, and prose qualifies "harness" where
  both meanings could apply; a container stack's task group names what runs (`blob:`, `db:`).
- docproc: under `go test -cover`, a tooltest stand-in sets `GOCOVERDIR` from the
  `-test.gocoverdir` value its link records. In a binary built with `-cover` but no counters
  (`testing.Coverage() == 0`), it exits through `syscall.Exit`, since Go's exit hook would print
  "program not built with -cover". A repository whose tests re-execute the test binary as a
  stand-in follows this pattern.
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
  probe was.
- webappgen: released on the Linux check without waiting on the macOS workflow, whose runner queue
  can hold it indefinitely; a macOS failure after the tag gets a patch release.
- capstones: capstone-bunrei's docproc hold ended; it takes docproc v0.14.1 and records the
  narrower text routing as a break in its image changelog.
- capstones: Mikoshi keeps `hnsw.iterative_scan = relaxed_order`, set per search transaction, under
  pgvector 1.0.0; its nearest-neighbour read re-sorts by exact distance.
- capstones: capstone-bunrei and capstone-data-intelligence copy sqlate's shared currency script
  byte-identical, each with a second script for its own scans.
- capstones: a consumer's pin on a release this task tags moves in the same task, as a last slice
  at SHIP after the release, rather than in a later task.

## Pending edits

- standards-lab · `context/agent-layout.md`: drop the "Second mise profiles" section and the two
  docs-corpus defects (the `fixtures` note in `email/generated/manifest.json`, and the probe
  minimums that copy the mise pins). `context/README.md`'s entry for the note then says "the
  agent-separation layout's defects", not "open question and defects".
- standards-lab · `context/agent-layout.md`, "Defects": drop the items that no longer hold:
  - go-core and sqlate waiting on CI inside `[remote] merge`; both wait through `[remote] checks`.
  - `up` and `down` taking no group; go-storage's container tasks are now `blob:`, and
    go-messaging's `db:`, `nats:`, and `stack:`.
  - docproc's tooltest stand-ins under `go test -cover`, and `tools/ooxml`'s currency reporting
    the root's pin.
  - test data read across modules; go-ai and docinfer both skip when it is absent.
  - go-web-service's stale branches; they are gone from GitHub.
- standards-lab · `roadmap/v1.harness.toml`, `layout-lint`: replace "Until the linked note's
  question on second mise profiles is settled, the lint allows …" with: the lint allows a profile
  that holds only tools and is named for its `MISE_ENV`, as agent-separation.md allows, and a
  tool's `.state/` beside `.agent/state/`.
- standards-lab · `context/agent-layout.md`, "Defects": replace the bash 3.2 item with "macOS's
  bash 3.2 lacks `mapfile`, which the shared `scripts/currency.sh` runs in every mode, in sqlate,
  each copy, and capstone-mikoshi's variant. Their `upgrade` mode and capstone-bunrei's
  `scripts/currency-dockerfile.sh` also run `sed -i -E`, which BSD sed is expected to reject,
  untested. A later task fixes both in sqlate's script and every copy." The webappgen task showed
  the `"$@"` half wrong, and Mikoshi `web/`'s shell step dropped `mapfile`.
- architecture · `standards/go-elemental/principles/release-and-ci.md`, "Containers for tests and
  development": "A test-only harness" becomes "A test-only stack", and "A harness's tasks"
  becomes "A stack's tasks".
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
- standards-lab · `roadmap/go-maintenance.toml`, the docproc summary: name onenote_parser 2.1.1's
  fix for GHSA-m4pm-6wqh-gmjr beside the RUSTSEC patches.
- standards-lab · `roadmap/go-maintenance.toml`, libraries-l3: `repos` becomes docinfer,
  web-tooling, web-foundation, web-icons, web-components, and web-app-sdk; `name` becomes "The
  third-layer libraries and the web repositories current"; `summary` becomes "docinfer's
  `cmd/docinfer` integration suite skips when the root's test data is absent; docinfer takes its
  currency. The five web repositories lock cross-spawn and minimatch past their advisories and take
  their currency, and web-tooling and web-components return chrome-headless-shell to the Stable
  channel."
- standards-lab · `roadmap/go-maintenance.toml`, the capstones summary becomes "capstone-bunrei's
  docproc hold ended; it takes docproc v0.14.1 and records the narrower text routing as a break.
  capstone-mikoshi and capstone-data-intelligence build pgvector 1.0.0, updating existing
  databases, and Mikoshi keeps its relaxed HNSW scan. capstone-bunrei and
  capstone-data-intelligence run the shared currency script. Mikoshi `web/`'s lock moved past the
  cross-spawn and minimatch advisories, its shell step runs under bash 3.2, and its Settings dialog
  has the Code lines row. Bunrei released `client/v0.4.1` and `image/v0.2.0`, which Mikoshi and
  both stacks take. Each capstone took its currency."
- architecture · `principles/rolling-currency.md`, "Which versions the principle covers", the
  paragraph on indirect dependencies: add a second exception, that an indirect package in a lock
  moves when a published advisory reaches it, to a release its dependents' ranges admit, though the
  currency report doesn't name it. The architect agreed at libraries-l3's brief.
- standards-lab · `roadmap/go-maintenance.toml`, the go-web-service summary: drop "the stale
  `origin/adopt` and `origin/architecture` branches removed".
- standards-lab · `roadmap/capstone-graduation.toml`, `mikoshi-web-graduation`: add that Mikoshi's
  `sl-call-decisions` gives way to web-components' (from spike-go-harness), which first gains the
  calls a paused sub-agent waits on, the count across every agent, and the link to an agent still
  waiting; that ends the two elements' tag clash, and Mikoshi's local `CodeLines` copy goes with it.
- standards-lab · `roadmap/bunrei-backlog.toml`: drop the summary's last item, capstone-bunrei's
  `upgrade` moving action and Dockerfile pins; the shared currency script's `upgrade` does.
- standards-lab · `references.md`, capstone-mikoshi: add "Lineage: web-components e5c86d6
  (v0.11.0), its `CodeLines`, copied to `web/src/components/code-lines.ts`."
- standards-lab · `context/agent-layout.md`, "Defects": add these items:
  - docproc's `tools/currency.sh` and `tools/mail`'s `currency` and `upgrade` tasks match a hold's
    name as a regular expression; `scripts/currency.sh` matches it literally since the docproc
    task.
  - The web repositories' currency says nothing when the chrome-headless-shell pin is ahead of the
    Stable channel, since `mise outdated` reports only older pins.
  - go-web-service's slab prints the NATS URL whole in its connection errors
    (`tools/slab/events/broker.go`), any credentials in it included, and has no flags for the
    credentials go-messaging/nats v0.11.0 takes.
  - The development Grafana in go-web-service and ai-hosting gives anonymous users the Admin role
    (`compose/grafana/Dockerfile`), and Grafana 13.3.2 and 13.4.0 warn that anonymous access will
    support only the viewer role.
  - webappgen's `inject service-app` anchors on go-web-sdk-template's exact tool versions
    (`internal/serviceapp/config.go`), so it refuses a service that has run `mise run upgrade`.
  - webappgen's starter `scripts/currency.sh`, which every written project gets, ignores a failed
    lookup of typescript-eslint's peer range or vite's rolldown range, each nested in another
    lookup.
  - capstone-bunrei's check runs no shellcheck and no shell tests, though
    `scripts/currency-dockerfile.sh` is new.
  - capstone-mikoshi's currency skips `compose/bunrei/Dockerfile`'s `FROM` pin.
