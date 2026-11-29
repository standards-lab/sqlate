#!/usr/bin/env bash
# The check's sqlint step: sqlint holds the repository's SQL files to sqlint.toml under the
# committed go.work, through which it resolves the modules sqlint.toml names, writing nothing.
# See docs/features.md
set -eu
cd "$(dirname "$0")/../.."
unset GOWORK
echo "check: sqlint"
go run github.com/standards-lab/sqlate/sqlint/cmd/sqlint .
