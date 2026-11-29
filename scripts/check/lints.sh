#!/usr/bin/env bash
# The check's lints step: lint-context and lint-references at the repository root. Both lints run
# even when one fails, and the step fails if either fails.
# See architecture/standards/go-elemental/principles/release-and-ci.md
set -u
cd "$(dirname "$0")/../.." || exit
fail=0
for lint in lint-context lint-references; do
  if ! command -v "$lint" >/dev/null; then
    echo "FAIL: $lint is not on PATH; run mise install" >&2
    fail=1
    continue
  fi
  "$lint" || fail=1
done
exit "$fail"
