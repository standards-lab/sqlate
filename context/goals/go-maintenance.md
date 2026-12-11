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
11. [ ] go-web-service
12. [ ] webappgen
13. [ ] capstones
14. [ ] ai-hosting

## Task brief · libraries-l3

**Problem**

docinfer trails its currency. Its base and nested modules hold unreleased requirement changes, and
its currency script can't see a go.mod `toolchain` line or a Go tool module. The command's
integration suite fails, rather than skips, when the base module's test data is absent.

All five web repositories lock cross-spawn 7.0.6 and minimatch 11.0.9, which have four published
advisories (one critical, two high, one low). Both arrive through ESLint's tooling and reach no
consumer. web-tooling and web-components pin a test browser ahead of Chrome for Testing's Stable
channel, which currency can't report. Four of the five also trail by a pin or two.

**Behaviors**
1. docinfer's mise tools are marathon 0.27.0 and golangci-lint 2.16.0.
2. docinfer's currency script is byte-identical to sqlate's. It reports and upgrades `toolchain`
   lines and Go tool modules, and the development docs and task descriptions say so.
3. docinfer's base module requires docproc v0.14.1, with its exported API unchanged.
   - Its dated v0.9.0 entry folds in Unreleased and marks the docproc requirement as breaking.
   - The entry says why: since docproc v0.14.0, content with control bytes, or in neither UTF-8 nor
     windows-1252, no longer routes as text.
4. The command's integration suite handles the base module's test data in three cases:
   - the data directory is absent and the run needs a medium: the scenario skips, naming the
     directory, before it sends any request;
   - the directory is present and a file is missing: the scenario fails, naming the file;
   - the run has neither vision nor transcription: it needs no medium, and doesn't skip.
5. After `v0.9.0` releases, the postgres module requires docinfer v0.9.0, sqlate v0.9.0, the
   PostgreSQL dialect v0.10.0, and sqlint v0.5.1.
   - Its unit and integration suites pass.
   - Its dated v0.2.0 entry marks the sqlate and dialect requirements as breaking.
   - Its README's install line names v0.2.0.
6. After `v0.9.0` releases, the command requires docinfer v0.9.0, docproc v0.14.1, and go-cli-sdk
   v0.5.0.
   - Its command line, output directory, and exit codes are unchanged.
   - Its dated v0.5.1 entry keeps the note that each cached transcript misses once and is
     transcribed again.
7. The acceptance module takes docinfer v0.9.0 and docproc v0.14.1, and is never tagged.
8. web-tooling, web-foundation, web-icons, web-components, and web-app-sdk lock cross-spawn 7.1.2
   and minimatch 11.0.12, or later releases their dependents' ranges admit. The OSV database lists
   no advisory for any package in the five locks.
9. web-tooling and web-components pin the chrome-headless-shell version Chrome for Testing's Stable
   channel names, read from the channel list at BUILD (159.0.8154.59 on 2026-12-11).
   - Each platform's checksum and size are those of that version's download.
   - The installed browser reports the pinned version.
10. The trailing web pins move:
    - pnpm 12.29.0 in web-tooling, web-foundation, web-icons, and web-app-sdk;
    - `@types/node` 26.6.12 in web-tooling;
    - eslint-plugin-import-x 4.20.0 in web-foundation, web-icons, and web-app-sdk;
    - web-icons' octicon set stays held at 1.2.40.
11. Each web repository's built package is identical to the one its main builds today. Each records
    the change under Unreleased and tags nothing.
12. On main after the last merge, currency exits 0 in all six repositories, reporting only
    web-icons' held octicon set, and every check passes.

**Test seams**
- Each repository's check and currency command, docinfer's with `GOWORK=off`.
- The command's integration harness: unit tests for the absent directory, the missing file, and the
  present file, run by the check without endpoints.
- The postgres module's integration suite, against the compose PostgreSQL.
- Each web lock, queried against the OSV database.
- Each web repository's build, compared with the build of its main.

**Slices**
1. **Upgrade docinfer:** the mise tools, the shared currency script with its docs, the base's
   docproc v0.14.1, and the base's dated v0.9.0 entry. Done when currency reports only the nested
   modules' items that wait on `v0.9.0`, with the check passing.
2. **Upgrade web-tooling:** the browser pin on all three platforms, pnpm, `@types/node`, and the two
   locked packages. Done when currency exits 0, the browser matches the Stable channel, and the
   check passes.
3. **Upgrade web-foundation:** pnpm, eslint-plugin-import-x, and the two locked packages. Done when
   currency exits 0 with the check passing.
4. **Upgrade web-icons:** the same three changes. Done when currency reports only the held octicon
   set, with the check passing.
5. **Upgrade web-components:** the browser pin and the two locked packages. Done when currency exits
   0, the browser matches the Stable channel, and the check passes.
6. **Upgrade web-app-sdk:** as web-foundation. Done when currency exits 0 with the check passing.
7. **The command's suite skips on absent test data:** behavior 4, its unit tests, the suite's
   documentation, and an Unreleased entry in the command's changelog. Done when the check passes.

   SHIP releases `v0.9.0` from the merge of slices 1 and 7.
8. **Requirement pull request after `v0.9.0`:** the postgres, command, and acceptance modules take
   their requirements, and the first two their dated entries, as behaviors 5-7 say. Done when
   docinfer's currency exits 0, with the check and the postgres integration suite passing. SHIP
   releases `postgres/v0.2.0` and `cmd/docinfer/v0.5.1` from this merge.

**Out of scope**
- A release of any web repository.
- The same two locked packages in webappgen's starter; the webappgen task takes them.
- Making currency report a browser pin that is ahead of the Stable channel.
- Moving the held octicon set, or changing the go directive.
- Aligning the web repositories' currency scripts with one another.

**Door**

The three docinfer tags are one-way. Everything else is two-way.

**Release**
- docinfer: `v0.9.0`, `postgres/v0.2.0`, `cmd/docinfer/v0.5.1`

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
- sqlate: the counted page writes the base and filters twice, sharing each `$n`, not once in a
  CTE: PostgreSQL materializes a twice-read CTE, and `NOT MATERIALIZED` needs an overlay.
- foundations: under `MISE_ENV=agent`, `mise config get` without `-f` reads `mise.agent.toml`, so a
  script that reads a pin names its file with `-f`.
- go-core: tests show "nothing else happens" with `testing/synctest` bubbles, never an exported
  hook or a fixed sleep; later Go repositories' event-wait fixes follow it.
- goal: "test harness" and "agent harness" are both allowed, and prose qualifies "harness" where
  both meanings could apply; a container stack's task group names what runs (`blob:`, `db:`).
- libraries-l1: go-web-sdk v0.22.0's `web.DecodeJSON` answers 400 to invalid UTF-8 or an unpaired
  surrogate escape; go-web-service's task takes it with that upgrade.
- libraries-l2: webappgen pins the web template in its source (`TemplatePin`, `v0.17.0`), which
  currency doesn't report; webappgen's task moves it to `template/v0.18.0` and adapts to the new
  task modes.
- libraries-l2: go-web-sdk v0.21.0's upload handler accepts a creation with no `Content-Type`; a
  test needing a 415 sends one that isn't `type/subtype`. go-web-service's task takes this.
- libraries-l2: go-web-service's task takes blobfs v0.9.0 and its PostgreSQL module v0.7.0.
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
