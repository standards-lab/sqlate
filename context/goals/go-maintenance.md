# goal · go-maintenance

- **State:** brief ready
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

slices 3/3 committed · standards ✓ · spec ✓ no gaps · editor ✓

## Decisions

None still binds. The merged code, its documentation, and the pending edits below hold what outlasts
the goal.

## Pending edits

- standards-lab · `context/agent-layout.md`: in the opening paragraph, "These items remain, for
  go-maintenance's tasks and v1.harness.layout-lint." becomes "These defects remain." Drop the
  "Second mise profiles" section, which agent-separation.md now settles. `context/README.md`'s entry
  for the note then says "the agent-separation layout's defects", not "open question and defects".
- standards-lab · `context/agent-layout.md`, "Defects": drop the items that no longer hold:
  - go-core and sqlate waiting on CI inside `[remote] merge`.
  - `up` and `down` taking no group in go-storage and go-messaging.
  - go-ai's and docinfer's tests reading test data across modules; both skip when it is absent.
  - docproc's tooltest stand-ins under `go test -cover`, and `tools/ooxml`'s currency.
  - go-web-service's stale branches.
  - docs-corpus's two: the `fixtures` note in `email/generated/manifest.json`, and the probe
    minimums that copy the mise pins.
- standards-lab · `context/agent-layout.md`, "Defects": replace the bash 3.2 item with "The shared
  `scripts/currency.sh` fails in every mode under macOS's bash 3.2, which lacks `mapfile`: in
  sqlate, each copy, and docs-corpus's and capstone-mikoshi's variants. Their `upgrade` mode, docproc's
  `scripts/currency.sh` and `tools/currency.sh`, and capstone-bunrei's
  `scripts/currency-dockerfile.sh` run `sed -i -E`, which BSD sed is expected to reject, untested.
  The fix starts in sqlate's script, and each copy takes it. Check bash 3.2 behavior in the
  `bash:3.2.57-alpine3.25` container. A plain `"$@"` under `set -u` forwards no arguments correctly
  there, so a task needs no `${1+"$@"}`."
- standards-lab · `context/agent-layout.md`, "Defects": add these items:
  - docproc's `tools/currency.sh` and `tools/mail`'s `currency` and `upgrade` tasks match a hold's
    name as a regular expression; `scripts/currency.sh` matches it literally.
  - The web repositories' currency says nothing when the chrome-headless-shell pin is ahead of the
    Stable channel, since `mise outdated` reports only older pins.
  - go-web-service's slab prints the NATS URL whole in its connection errors
    (`tools/slab/events/broker.go`), any credentials in it included, and has no flags for the
    credentials go-messaging/nats v0.11.0 takes.
  - go-web-service's Grafana, for local development, gives anonymous users the Admin role
    (`compose/grafana/Dockerfile`). The fix is a sign-in: Grafana is ending every anonymous role but
    Viewer, Viewer can't use Explore, and `viewers_can_edit` is deprecated too.
  - webappgen's `inject service-app` anchors on go-web-sdk-template's exact tool versions
    (`internal/serviceapp/config.go`), so it refuses a service that has run `mise run upgrade`.
  - webappgen's starter `scripts/currency.sh`, which every written project gets, ignores a failed
    lookup of typescript-eslint's peer range or vite's rolldown range, each nested in another
    lookup.
  - capstone-bunrei's check runs no shellcheck and no shell tests, though it has
    `scripts/currency-dockerfile.sh` of its own.
- standards-lab · `roadmap/v1.harness.toml`, `layout-lint`: replace "Until the linked note's
  question on second mise profiles is settled, the lint allows …" with: the lint allows a profile
  that holds only tools and is named for its `MISE_ENV`, as agent-separation.md allows, and a
  tool's `.state/` beside `.agent/state/`.
- standards-lab · `roadmap/hosting-backlog.toml`, `summary`: add "Two small fixes wait for a session
  in ai-hosting: `hosting gateway status` exits 1 without naming a missing Torii or Grafana
  container; and mounting the Foundry key's directory, as the UI's password file's is, might remove
  the Torii restart from `docs/gateway.md`'s "Replacing the Foundry key"."
- standards-lab · `docs/ai-hosting.md`, "The host behaviours": "`docker network connect bridge
  <container>` fixes a container already stranded" becomes "`docker network connect bridge
  <container>` fixes a row already stranded, and `hosting gateway up` fixes Torii or Grafana".
- standards-lab · `context/blobfs-composition.md`, "An exact total reads the whole directory":
  "The window count that produces an exact total" becomes "The count that produces an exact
  total"; blobfs v0.9.0 counts with sqlate v0.9.0's one-row count.
- standards-lab · `context/sqlate-library-support.md`: cull "A cheaper counted page on
  PostgreSQL"; sqlate v0.9.0 built it as the counted pattern itself, not an overlay.
- standards-lab · `roadmap/capstone-graduation.toml`, `mikoshi-web-graduation`: add that Mikoshi's
  `sl-call-decisions` gives way to web-components' (from spike-go-harness), which first gains the
  calls a paused sub-agent waits on, the count across every agent, and the link to an agent still
  waiting; that ends the two elements' tag clash, and Mikoshi's local `CodeLines` copy goes with it.
- standards-lab · `roadmap/bunrei-backlog.toml`: drop the summary's last item, capstone-bunrei's
  `upgrade` moving action and Dockerfile pins; its two currency scripts do.
- standards-lab · `references.md`, capstone-mikoshi: add "Lineage: web-components e5c86d6
  (v0.11.0), its `CodeLines`, copied to `web/src/components/code-lines.ts`."
- architecture · `principles/agent-separation.md`, "Tasks and the agent profile", the paragraph on
  `MISE_ENV=agent`: add "Under it, `mise config get` with no file reads `mise.agent.toml`, so a
  script that reads a pin names the file: `mise config get -f mise.toml`."
- architecture · `principles/rolling-currency.md`, "Which versions the principle covers", the
  paragraph on indirect dependencies: add a second exception, that an indirect package in a lock
  moves when a published advisory reaches it, to a release its dependents' ranges admit, though the
  currency report doesn't name it. The architect agreed at libraries-l3's brief.
- architecture · `standards/go-elemental/principles/release-and-ci.md`, "Releases": add "An update
  that changes nothing a consumer builds, such as tooling, CI, or tests, tags no release. A
  dependency bump or a fix is a patch, and before v1 a feature or a break is a minor."
- architecture · `standards/go-elemental/principles/release-and-ci.md`, "Containers for tests and
  development": "A test-only harness" becomes "A test-only stack", and "A harness's tasks"
  becomes "A stack's tasks". Add that the tasks' group names what the stack runs, such as `blob:`
  or `db:`.
- architecture · `standards/go-elemental/principles/tests-and-docs.md`, "The unit tier:
  black-box and hermetic": add "A test that shows nothing else happens runs inside a
  `testing/synctest` bubble, never with an exported hook or a fixed sleep."
- architecture · `standards/go-elemental/principles/tests-and-docs.md`, "Integration toolkits and
  harness rules": add that "harness" there means a test harness a suite builds on a toolkit; an
  agent harness is the other meaning, and prose qualifies the word where both could apply.
