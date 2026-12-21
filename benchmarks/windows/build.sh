#!/bin/sh
# Build the self-contained Windows benchmark executable.
#
# Cross-compiles the two headless harnesses from the pinned ownframe and
# blinkless releases (GOWORK=off), embeds them in the runner, and writes
# benchmarks/windows/out/ownframe-mygo-bench.exe. Run that file on Windows: it
# writes one report to the Downloads folder and nothing anywhere else.
#
# Usage: sh benchmarks/windows/build.sh
set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$HERE/../..
mkdir -p "$HERE/embed" "$HERE/out"

export GOOS=windows GOARCH=amd64 CGO_ENABLED=0

(cd "$ROOT" && GOWORK=off go build -trimpath -o "$HERE/embed/ownframe-bench.exe" ./benchmarks/ownframe)
(cd "$ROOT/benchmarks/mygo" && GOWORK=off GOTOOLCHAIN=auto go build -trimpath -o "$HERE/embed/mygo-bench.exe" .)
(cd "$ROOT" && GOWORK=off go build -trimpath -o "$HERE/out/ownframe-mygo-bench.exe" ./benchmarks/windows)

ls -l "$HERE/out/ownframe-mygo-bench.exe"
