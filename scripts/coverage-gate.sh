#!/usr/bin/env bash
set -euo pipefail

profile="${1:-coverage.out}"
threshold="${2:-80}"

if [ ! -f "$profile" ]; then
  echo "usage: $0 <coverage-profile> [threshold]" >&2
  exit 2
fi

awk -v threshold="$threshold" '
/^mode:/ { next }
NF == 3 {
  split($1, location, ":")
  if (location[1] ~ /\/mocks\// || location[1] ~ /\/billingtest\//) next
  total += $2
  if ($3 + 0 > 0) covered += $2
}
END {
  if (total == 0) { print "no statements in the profile"; exit 2 }
  percent = covered * 100 / total
  printf "backend coverage: %d/%d statements = %.1f%% (threshold %.0f%%)\n", covered, total, percent, threshold
  if (percent < threshold) exit 1
}' "$profile"
