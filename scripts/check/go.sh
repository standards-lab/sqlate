#!/usr/bin/env bash
# The check's Go step: in each module of $GO_MODULES, with GOWORK=off, the gates in order (build,
# vet, gofmt, fix, tidy, test, lint), stopping at the first that fails. Vet, fix, and lint take the
# integration suites too; no gate writes. Gate names given as arguments run only those gates, in
# the order given.
# See architecture/standards/go-elemental/principles/release-and-ci.md
set -eu
root=$(cd "$(dirname "$0")/../.." && pwd)
export GOWORK=off
gates=${*:-build vet gofmt fix tidy test lint}
for mod in $GO_MODULES; do
  echo "check: $mod"
  cd "$root/$mod"
  for gate in $gates; do
    case $gate in
      build) go build ./... ;;
      vet) go vet -tags integration ./... ;;
      gofmt)
        unformatted=$(gofmt -l .)
        if [ -n "$unformatted" ]; then echo "gofmt: unformatted files:"; echo "$unformatted"; exit 1; fi
        ;;
      fix) go fix -tags integration -diff ./... ;;
      tidy) go mod tidy -diff ;;
      test) go test -race ./... ;;
      lint) golangci-lint run --build-tags integration ./... ;;
      *) echo "FAIL: no Go gate named $gate" >&2; exit 2 ;;
    esac
  done
done
