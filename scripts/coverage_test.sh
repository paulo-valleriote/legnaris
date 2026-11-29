#!/usr/bin/env bash
set -euo pipefail

dir="$(mktemp -d)"
trap 'rm -rf "$dir"' EXIT

cat > "$dir/pass.out" <<'PROFILE'
mode: count
legnaris/backend/internal/sheet/service.go:1.1,1.2 10 1
legnaris/backend/internal/sheet/service.go:2.1,2.2 10 1
PROFILE
scripts/coverage-gate.sh "$dir/pass.out" 80 >/dev/null

cat > "$dir/fail.out" <<'PROFILE'
mode: count
legnaris/backend/internal/sheet/service.go:1.1,1.2 10 1
legnaris/backend/internal/sheet/service.go:2.1,2.2 10 0
PROFILE
if scripts/coverage-gate.sh "$dir/fail.out" 80 >/dev/null; then
  echo "a profile below the threshold must fail" >&2
  exit 1
fi

cat > "$dir/mocks.out" <<'PROFILE'
mode: count
legnaris/backend/internal/sheet/mocks/mock_Service.go:1.1,1.2 100 0
legnaris/backend/internal/sheet/service.go:1.1,1.2 10 1
PROFILE
scripts/coverage-gate.sh "$dir/mocks.out" 80 >/dev/null

echo "coverage gate script: ok"
