# goal · go-maintenance

- **State:** building
- **Task:** libraries-l2
- **Branch:** libraries-l2

## Tasks

1. [x] foundations
2. [x] sqlate
3. [x] go-core
4. [x] go-storage
5. [x] data-messaging
6. [x] libraries-l1
7. [x] sqlate-requirements
8. [ ] libraries-l2
9. [ ] docproc
10. [ ] libraries-l3
11. [ ] go-web-service
12. [ ] webappgen
13. [ ] capstones
14. [ ] ai-hosting

## Task brief · libraries-l2

**Problem**

sqlate v0.9.0 counts a page's total with a one-row count joined beside the page, so a page past
the last, and an empty continued page, now report the total. blobfs still expects the old window
count in its tests, its conformance suite, and its docs. blobfs and go-ai carry the shared currency
script from before its fix. The two Go templates carry an older script, and their `upgrade` leaves
action pins behind. go-ai's `infer` integration suite reads the root module's media across the
module boundary and fails when that directory is absent, where tests-and-docs.md's unit-tier rule
says it should skip. go-messaging, web-icons, and web-app-sdk trail their currency. None of these
seven repositories requires another.

**Behaviors**
1. go-messaging's PostgreSQL module requires sqlint v0.5.1. Its changelog names the requirement
   under Unreleased, and go-messaging tags nothing.
2. blobfs's base module requires sqlate v0.9.0, with no exported API change.
   - A counted page past the last, and an empty continued page, report the listing's total.
     `NoTotal` means only that the request declined the count.
   - The unit tests, the exported conformance suite, and the docs say the same.
   - The base changelog carries a dated v0.9.0 entry that marks the new total as breaking and has
     a "Requires" line.
3. After `v0.9.0` releases, blobfs's PostgreSQL module requires blobfs v0.9.0, sqlate v0.9.0, the
   PostgreSQL dialect v0.10.0, and sqlint v0.5.1.
   - Its cost proof expects the key's index scan under a limit beside one aggregate count, with no
     window.
   - Its unit and integration suites pass.
   - Its changelog carries a dated v0.7.0 entry that marks the requirements as breaking.
4. After `postgres/v0.7.0` releases, blobfs's examples module requires blobfs v0.9.0, its
   PostgreSQL module v0.7.0, go-storage v0.9.0, azureblob v0.8.0, and sqlate's current releases.
   The examples still run.
5. blobfs and go-ai run the shared currency script as sqlate has it, which reports the toolchain
   line and Go tool modules.
6. Each Go template's `currency` and `upgrade` run the shared script through `bash`, in its
   `report` and `upgrade` modes, with an empty `HOLDS` list, and the old upgrade script is gone.
   - `upgrade` moves the action pins in the template's workflows and in the repository's.
   - The template's README lists the tasks as they now run.
   - The template takes its currency: go-core v0.15.0, and go-web-sdk v0.22.0 (web) or go-cli-sdk
     v0.5.0 (CLI).
7. Each template's changelog carries a dated entry: v0.18.0 for the web template, v0.5.0 for the
   CLI template.
   - Each entry has a "Migrating" note for a generated project that takes the release: the new
     task modes, the `HOLDS` list, and the removed upgrade script.
   - The web template's note also names go-web-sdk v0.22.0's 400 from `web.DecodeJSON` on a body
     with invalid UTF-8 or an unpaired surrogate escape.
8. go-ai's `infer` takes go-cli-sdk v0.5.0.
   - Its integration suite's media lookup skips when the root module's media directory is absent,
     and names that directory. A medium missing while the directory is present still fails.
   - Its changelog carries a dated v0.4.2 entry. go-ai's base module tags nothing.
9. web-icons takes its currency. The octicon set stays held at its pin, and web-icons tags nothing.
10. web-app-sdk takes its currency, and its test server takes go-core v0.15.0 and go-web-sdk
    v0.22.0. web-app-sdk tags nothing.
    - go-web-sdk now accepts an upload creation with no type. The upload test showing that a
      server's problem document keeps every member now gets its 415 from a `Content-Type` that
      isn't `type/subtype`.
11. On each repository's main after its last merge, its currency exits 0 (for web-icons, it
    reports only the held octicon set), and its check passes.

**Test seams**
- Each repository's check, with `GOWORK=off` for the Go modules, and its currency command.
- blobfs's integration run of its PostgreSQL module, against the compose database.
- web-app-sdk's browser tier, against its test server.
- go-ai's `infer` integration suite, run once without the root media to show the skip.

**Slices**
1. **Upgrade go-messaging:** the PostgreSQL module moves to sqlint v0.5.1, with its Unreleased
   entry. Done when currency exits 0 and the check passes.
2. **Upgrade blobfs's base module:**
   - the fixed shared script, the mise tools, and the action pin;
   - sqlate v0.9.0 and the text module;
   - the unit tests, the conformance suite, and the docs on the new total;
   - the dated v0.9.0 entry.

   SHIP releases `v0.9.0` from this merge. Done when currency reports only the PostgreSQL and
   examples items that wait on tags, with the check passing.
3. **blobfs PostgreSQL requirement PR, after `v0.9.0`:** blobfs v0.9.0, sqlate v0.9.0, the dialect
   v0.10.0, and sqlint v0.5.1; the cost proof without a window; the dated v0.7.0 entry. SHIP
   releases `postgres/v0.7.0` from this merge. Done when the integration run passes, with the
   check passing.
4. **blobfs examples requirement PR, after `postgres/v0.7.0`:** the examples module's
   requirements. Done when blobfs's currency exits 0 on main, with the check passing.
5. **Upgrade go-web-sdk-template:** the shared script replaces the old two; the tasks and the
   README follow; the template runs its new `upgrade`; the dated v0.18.0 entry carries its
   Migrating note. Done when currency exits 0 and the check passes.
6. **Upgrade go-cli-sdk-template:** the same changes, with the dated v0.5.0 entry. Done when
   currency exits 0 and the check passes.
7. **Upgrade go-ai:** the fixed shared script, the mise tools, `infer`'s go-cli-sdk v0.5.0, the
   media skip, and `infer`'s dated v0.4.2 entry. Done when currency exits 0, the check passes, and
   the suite skips with the root media absent.
8. **Upgrade web-icons.** Done when currency reports only the held octicon set and the check
   passes.
9. **Upgrade web-app-sdk:** its currency, the test server's requirements, and the upload test's
   new trigger. Done when currency exits 0 and the check passes.

**Out of scope**
- Releases of go-messaging, go-ai's base module, web-icons, and web-app-sdk.
- Copying go-ai's media into `infer`.
- docinfer's identical fix, which libraries-l3 takes.
- webappgen's template pin and go-web-service's blobfs upgrade, which their own tasks take.
- Making the shared script run under bash 3.2.
- Adopting mise-action's `cache_tasks`.

**Door**

The tags are one-way, as are the template releases that generated projects port. The requirement
moves, the scripts, and the test changes are two-way.

**Release**
- blobfs: `v0.9.0`, `postgres/v0.7.0`
- go-ai: `tools/infer/v0.4.2`
- go-web-sdk-template: `template/v0.18.0`
- go-cli-sdk-template: `template/v0.5.0`

## Progress

slices 0/9 committed · standards — · spec — · editor —
- slices 3 and 4 (blobfs requirement PRs) run at SHIP, after `v0.9.0` and `postgres/v0.7.0` tag.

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
- libraries-l2: an integration suite in a nested module that reads the root module's test data
  skips when that data is absent and names it; a medium missing while the data is present fails.
  docinfer's `cmd/docinfer` follows in libraries-l3.
- libraries-l2: webappgen pins the web template in its source (`TemplatePin`, `v0.17.0`), which
  currency doesn't report; webappgen's task moves it to `template/v0.18.0` and adapts to the new
  task modes.
- libraries-l2: go-web-sdk v0.21.0's upload handler accepts a creation with no `Content-Type`; a
  test needing a 415 sends one that isn't `type/subtype`. go-web-service's task takes this.
- libraries-l2: go-web-service's task takes blobfs v0.9.0 and its PostgreSQL module v0.7.0.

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
- standards-lab · `roadmap/go-maintenance.toml`, the libraries-l2 summary: "go-ai's `tools/infer`
  tests stop reading test data across modules" becomes "go-ai's `tools/infer` integration suite
  skips when the root's test data is absent".
- standards-lab · `roadmap/go-maintenance.toml`, the libraries-l3 summary: the docinfer clause
  becomes "docinfer's `cmd/docinfer` tests skip when the root's test data is absent".
- standards-lab · `roadmap/go-maintenance.toml`, the webappgen summary: add "its
  go-web-sdk-template pin moved to `template/v0.18.0`".
- standards-lab · `context/agent-layout.md`, "Defects": drop go-ai from the item on test data read
  across modules; keep docinfer until libraries-l3.
