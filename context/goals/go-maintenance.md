# goal · go-maintenance

- **State:** building
- **Task:** docproc
- **Branch:** docproc

## Tasks

1. [x] foundations
2. [x] sqlate
3. [x] go-core
4. [x] go-storage
5. [x] data-messaging
6. [x] libraries-l1
7. [x] sqlate-requirements
8. [x] libraries-l2
9. [ ] docproc
10. [ ] libraries-l3
11. [ ] go-web-service
12. [ ] webappgen
13. [ ] capstones
14. [ ] ai-hosting

## Task brief · docproc

**Problem**

docproc trails its currency. Two advisories reach its system tools:
- onenote_parser 2.1.0 panics on a OneStore chunk reference that overflows (GHSA-m4pm-6wqh-gmjr).
- serde_json 1.0.154 is affected by RUSTSEC-2026-0649/-0650/-0659, and its serde is yanked.

Under `go test -cover`, a tooltest stand-in prints "GOCOVERDIR not set" to stderr. That breaks every
test that reads a stand-in's stderr or version. `tools/ooxml`'s currency reports the root's pins as
its own. The currency script misses a go.mod `toolchain` line and matches a hold's name as a regex.
The storage and postgres modules require go-storage v0.8.0 and sqlate v0.8.0. Eight fully merged
branches remain on origin, and one of them, `docproc`, has this task's branch name.

**Behaviors**
1. The root module builds with Go 1.27.5 and requires x/text v0.45.0.
   - Its exported images move to ffmpeg `9.0.2-cli-ls92` and gotenberg `9.13.0-libreoffice`.
   - The ffprobe test image and seaweedfs 4.57 move too.
   - Its changelog carries a dated v0.14.1 entry.
2. docproc-onenote locks onenote_parser at exactly 2.1.1.
   - A file whose chunk reference end overflows is refused with exit 3 and 2.1.1's message
     "Malformed OneStore data: file chunk reference end overflows". It is no longer a caught panic.
   - The envelope's guard tests still show a parser panic becoming a refusal.
   - The README and notices name 2.1.1.
   - typed-path stays held at 0.12.4, and the hold's reason names 2.1.1.
3. docproc-mail, docproc-onenote, and their shared envelope lock serde 1.0.230 and serde_json
   1.0.157. No advisory or yanked crate remains.
   - docproc-mail takes cfb 0.17.0 and mail-parser 1.0.4, with its output unchanged.
   - MimeKit and MsgKit stay held.
4. Each tool's changelog folds its Unreleased entries into a dated entry: docproc-mail v0.2.1,
   docproc-onenote v0.1.3. Each binary reports that version.
5. The mise tools move to golangci-lint 2.16.0, shellcheck 0.12.0, claude-plugins 0.27.0, and
   cargo-deny 0.22.3.
   - The legacy and ODF test-data generators pass shellcheck 0.12.0's SC2337.
   - Both workflows pin mise-action v5.6.0, without `cache_tasks`.
6. The currency script reports and upgrades a go.mod `toolchain` line, and it matches a hold's name
   literally.
7. Under `go test -cover`, a stand-in reached through a tooltest link adds nothing to stderr, and
   its coverage joins the test's.
   - The link records the test binary's `-test.gocoverdir` value.
   - The stand-in sets `GOCOVERDIR` from that value before it exits.
8. The check guards behavior 7.
   - tooltest's own package has a test that runs a stand-in through a link and expects empty stderr.
   - The check runs that package under `go test -cover`.
   - Without behavior 7, the check fails.
9. `tools/ooxml`'s currency reports only its own pins.
   - It filters out the root's pins by their source path.
   - It uses mise's `--no-global` in place of the deprecated `--local`.
   - It takes uv 0.13.14 and xunit.v3 4.0.4.
   - `tools/ooxml` tags nothing.
10. After `v0.14.1` releases, the storage module requires docproc v0.14.1, go-storage v0.9.0, and
    go-storage's S3 module v0.4.0.
    - Its unit and integration suites pass.
    - Its changelog folds Unreleased into a dated v0.2.0 entry.
    - That entry marks the requirements as breaking: go-storage v0.9.0 carries go-core v0.15.0's
      `EventKind.Raise`.
11. After `v0.14.1` releases, the postgres module requires docproc v0.14.1, sqlate v0.9.0, the
    PostgreSQL dialect v0.10.0, and sqlint v0.5.1.
    - Its unit and integration suites pass.
    - Its dated v0.2.0 entry marks the requirements as breaking.
12. After `v0.14.1` releases, `cmd/docproc` requires docproc v0.14.1, go-cli-sdk v0.5.0, and x/sys
    v0.51.0.
    - Its built-binary tier passes: the command line, run directory, and exit codes are unchanged.
    - Its changelog folds Unreleased into a dated v0.2.10 entry.
13. Before the task's branch is pushed, origin keeps none of `upload-types`, `ingest-fixes`,
    `tool-packaging`, `docproc`, `docproc-settings`, `docproc-settings-require`, or the two
    `sync-capstone.data-intelligence.*` branches.
14. On main after the last merge, docproc's currency reports only the held typed-path, MimeKit, and
    MsgKit, and the check passes.

**Test seams**
- docproc's check with `GOWORK=off`, and its currency command, which runs each tool's currency.
- Each Rust tool's test suite, including docproc-onenote's CLI refusal test.
- tooltest's package under `go test -cover`, and the root's suites under `-cover`.
- The storage and postgres integration suites, against the compose stack.
- `cmd/docproc`'s built-binary tier.

**Slices**
1. **Upgrade docproc:**
   - the patched currency script;
   - the mise tools and the generator fixes;
   - the action pins;
   - the images;
   - the root's x/text;
   - both Rust tools' locks, onenote_parser `=2.1.1`, and the CLI test, README, notices, and hold
     reason that follow;
   - the dated root v0.14.1, docproc-mail v0.2.1, and docproc-onenote v0.1.3 entries.

   Done when currency reports only the held items, `tools/ooxml`'s foreign pins, and the nested
   modules' items that wait on `v0.14.1`, with the check passing.
2. **Stand-ins under coverage:**
   - the link records `-test.gocoverdir`, and the stand-in sets `GOCOVERDIR` from it;
   - the stand-in test in tooltest's package;
   - the check's `-cover` run of that package.

   Done when the root's suites pass under `go test -cover` and the check passes.
3. **`tools/ooxml`'s own currency:** the source-path filter, `--no-global`, uv, and xunit.v3. Done
   when its currency exits 0 alone and the check passes.

   SHIP releases `v0.14.1`, `tools/mail/v0.2.1`, and `tools/onenote/v0.1.3` from the merge of
   slices 1-3, and confirms the tool tags' binary builds succeed.
4. **Requirement PR after `v0.14.1`:** storage, postgres, and `cmd/docproc` take their requirements
   and dated entries, as behaviors 10-12 say. SHIP releases `storage/v0.2.0`, `postgres/v0.2.0`,
   and `cmd/docproc/v0.2.10` from this merge. Done when docproc's currency on main reports only the
   held items, with the check and both integration suites passing.

**Out of scope**
- A release of `tools/ooxml`.
- Moving typed-path, MimeKit, or MsgKit.
- Adopting mise-action's `cache_tasks`.
- Changing the go directive.
- Taking these releases in docinfer or the capstones; libraries-l3 and capstones take them.

**Door**

The six tags are one-way, and the two tool tags publish binaries. Deleting the merged branches loses
only their names. The requirement moves, scripts, and tests are two-way.

**Release**
- docproc: `v0.14.1`, `tools/mail/v0.2.1`, `tools/onenote/v0.1.3`, `storage/v0.2.0`,
  `postgres/v0.2.0`, `cmd/docproc/v0.2.10`

## Progress

slices 3/4 committed · slice 4 runs at SHIP after `v0.14.1`, on `docproc-fix` · standards ✓ · spec
✓ (round 2) · editor ✓
- origin's eight merged branches were already gone when BUILD began; behavior 13 holds.
- spec round 1: behavior 7 failed for a test-only package run alone under `-cover`; adc77f1 fixed
  it, and round 2 passed.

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
- libraries-l2: an integration suite in a nested module that reads the root module's test data
  skips when that data is absent and names it; a file missing while the data is present fails.
  docinfer's `cmd/docinfer` follows in libraries-l3.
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
- libraries-l3: docinfer moves to docproc v0.14.1. Its root, `cmd/docinfer`, and acceptance
  modules require v0.14.0, and its postgres module requires v0.13.0 indirectly.
- capstones: capstone-bunrei takes docproc v0.14.1, `storage/v0.2.0`, and `postgres/v0.2.0`
  (go-storage v0.9.0, sqlate v0.9.0, dialect v0.10.0), and its docproc-mail pin moves to 0.2.1;
  capstone-mikoshi and capstone-data-intelligence take docproc v0.14.1.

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
