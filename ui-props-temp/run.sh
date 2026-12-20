#!/usr/bin/env bash
# TEMPORARY. Runs against the LOCAL ownframe and blinkless trees through the
# repo's go.work (which is gitignored here). For ebitenmobile bind (Android),
# do not export GOWORK; use go.mod replace lines instead.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)/.."
go run ./ui-props-temp
