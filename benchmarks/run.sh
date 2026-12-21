#!/bin/sh
# Table benchmark: ownframe against MyGo, one process per measurement.
#
# Builds both headless harnesses, runs each at 100, 1000 and 4000 rows
# (REPS times each, default 5), takes peak RSS from /usr/bin/time, then prints
# markdown tables with the median of every metric. No display needed.
#
# Usage: sh benchmarks/run.sh [reps]
set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
REPS=${1:-5}
OUT=$HERE/out
mkdir -p "$OUT"
: > "$OUT/results.tsv"

(cd "$HERE/.." && go build -o "$OUT/ownframe-bench" ./benchmarks/ownframe)
(cd "$HERE/mygo" && GOWORK=off GOTOOLCHAIN=auto go build -o "$OUT/mygo-bench" .)

for rows in 100 1000 4000; do
  for tk in ownframe ownframe-patch mygo; do
    i=0
    while [ "$i" -lt "$REPS" ]; do
      case $tk in
      ownframe) cmd="$OUT/ownframe-bench -rows $rows -clicks 50" ;;
      ownframe-patch) cmd="$OUT/ownframe-bench -rows $rows -clicks 50 -patch" ;;
      mygo) cmd="$OUT/mygo-bench -rows $rows -clicks 50" ;;
      esac
      # shellcheck disable=SC2086
      /usr/bin/time -f 'rss_kb=%M' -o "$OUT/time.txt" $cmd > "$OUT/line.txt"
      printf '%s %s\n' "$(cat "$OUT/line.txt")" "$(cat "$OUT/time.txt")" >> "$OUT/results.tsv"
      i=$((i + 1))
    done
    echo "done $tk rows=$rows" >&2
  done
done

(cd "$HERE/.." && go run ./benchmarks/report "$OUT/results.tsv" | tee "$OUT/report.md")
