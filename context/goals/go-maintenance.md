# goal · go-maintenance

- **State:** idle
- **Task:** none
- **Branch:** none

## Tasks

1. [x] foundations
2. [ ] sqlate
3. [ ] go-core
4. [ ] go-storage
5. [ ] data-messaging
6. [ ] libraries-l1
7. [ ] libraries-l2
8. [ ] docproc
9. [ ] libraries-l3
10. [ ] go-web-service
11. [ ] webappgen
12. [ ] capstones
13. [ ] ai-hosting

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
- sqlate: a counted page's total comes from a scalar-subquery count left-joined to the page,
  replacing `COUNT(*) OVER ()`; an empty page returns a placeholder row the library skips.
- sqlate: an empty `Continue` page reports the total; `query.NoTotal` means only `TotalNone`.
- sqlate: pgvector 0.8.7 → 1.0.0 in the upgrade slice, with the pgvector live tier run.
- sqlate: releases `v0.9.0` and `postgres/v0.10.0`, the total change marked Breaking.
- sqlate: the live racing-writes proof extends to pages past the last.
- sqlate: its plan asks whether the base and filters are written twice (`$n` repeated) or once
  through a CTE.
- foundations: under `MISE_ENV=agent`, `mise config get` without `-f` reads `mise.agent.toml`, so a
  script that reads a pin names its file with `-f`.

## Pending edits

- standards-lab · `context/agent-layout.md`: drop the "Second mise profiles" section and the two
  docs-corpus defects (the `fixtures` note in `email/generated/manifest.json`, and the probe
  minimums that copy the mise pins).
- standards-lab · `roadmap/v1.harness.toml`, `layout-lint`: replace "Until the linked note's
  question on second mise profiles is settled, the lint allows …" with: the lint allows a profile
  that holds only tools and is named for its `MISE_ENV`, as agent-separation.md allows, and a
  tool's `.state/` beside `.agent/state/`.
