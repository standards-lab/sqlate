# goal · go-maintenance

- **State:** building
- **Task:** ai-hosting
- **Branch:** ai-hosting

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

## Task brief · ai-hosting

**Problem**

ai-hosting trails its tools, its Collector and Tempo images, and its audio image's decoder. Its
Collector uses a processor the new release deprecates. The agentgateway UI and Grafana can be
reached only through an SSH tunnel. Grafana gives anonymous visitors the Admin role, which Grafana
is ending and which would be unsafe on the tailnet.

**Behaviors**
1. Every pin ai-hosting's currency reports is at its latest release, with no holds. At planning:
   Collector contrib 0.167.0, Tempo 3.1.2, av 19.1.0, marathon 0.27.0, huggingface_hub 2.7.0, uv
   0.13.15, yq 4.55.1, mteb 2.28.6, and mise-action v5.6.1.
2. The Collector batches traces, metrics, and logs with `queue_batch` and logs no deprecation
   warning for `batch`.
3. From another tailnet device, `http://gb10-2:3001/ui` serves the agentgateway UI and
   `http://gb10-2:3002` serves Grafana. Like the consumer port, both are published on gb10-2's
   tailnet address, and on loopback only when the stack runs without the rendered address.
4. The agentgateway UI and its API answer 401 without the right user and password, and stay
   read-only with them. Consumer keys and aliases work as before.
5. Grafana has no anonymous access. `admin` signs in with the stored password and can use Explore
   over traces, metrics, and logs. The old default password is refused, on the existing volume too.
6. Both passwords live encrypted in ai-hosting's fnox configuration, each with a description.
   `hosting gateway up` reads and applies them, and refuses to start when one is missing. No
   password appears in a command line, a log, or a rendered config.
7. After a password changes, one `hosting gateway up` applies it: the new one works and the old one
   is refused.
8. `hosting gateway status` flags Grafana, as it does the gateway, when it has lost its tailnet
   binding, with the command that recovers it.
9. The documentation says how to open each UI, including the Logs and Analytics pages the sidebar
   doesn't link, and how to set, read, and change each password. It no longer tells readers to use
   a tunnel.
10. gb10-2 runs the new stack, and framework's audio row runs the rebuilt audio image.

**Test seams**
- ai-hosting's check and currency commands.
- The `hosting gateway` commands, through the existing shell tests with Docker and fnox stubbed.
- The local containers, over HTTP.
- The live hosts: the gateway smoke, requests from the laptop, and the audio row's short level.

**Slices**
1. **Upgrade ai-hosting**: behaviors 1 and 2. Done when currency exits 0, the check passes, and a
   span, a metric, and a log sent to the local Collector arrive in Tempo, Mimir, and Loki.
2. **UIs on the tailnet, behind a login**: behaviors 3–9. Done when the check passes, and local
   containers show each UI refusing no password and a wrong one, accepting the right one, and
   taking a changed one. Grafana is also shown moving off its default password on an existing
   volume.
3. **Deploy**: behavior 10, with the branch sent to each host over SSH, not published.
   - gb10-2: `hosting gateway render`, then `up`. Done when the smoke passes, a gateway trace is
     found in Tempo, and the laptop gets behaviors 3–5 from the live URLs.
   - framework: `hosting engine update audio`. Done when the row holds its short level.
   - A failure returns that host to `main`. After the merge, both hosts return to `main`.

**Out of scope**
- go-web-service's anonymous Grafana Admin. Its recorded defect stays, narrowed to that repository.
- HTTPS, Tailscale Serve, single sign-on, and per-person accounts.
- Provisioned Grafana dashboards.
- frontier-models' remaining architecture sync.

**Door**

Two-way. Both hosts can return to `main`, though Grafana keeps its new admin password. Deploying has
live effects:
- Every alias behind the gateway drops briefly while its container is recreated.
- Audio requests overflow to Azure while that row restarts, spending a little credit. The smoke
  spends under $0.0001.

There is no Release line: ai-hosting has no tags, and no consumer builds against it.

## Progress

slices 2/3 committed · standards — · spec — · editor —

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
- ai-hosting: the agentgateway UI and Grafana are published on gb10-2's tailnet address behind
  separate passwords in ai-hosting's fnox, which `hosting gateway up` applies. Rejected: Tailscale
  identity, which needs Tailscale Serve and ties access to the tailnet; and anonymous Viewer, which
  can't use Explore.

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
