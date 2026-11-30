#!/usr/bin/env bash
# Exercises .githooks/pre-commit: a missing gitleaks must fail the commit with
# the pinned install hint, and an installed gitleaks lets the format checks run.
# Run by `make hooks-test` and the CI go-lint job.
set -uo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
hook=$(cd "$script_dir/../.." && pwd)/.githooks/pre-commit

if [[ ! -x $hook ]]; then
  printf 'pre-commit_test: %s is not executable\n' "$hook" >&2
  exit 1
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

repo=$work/repo
bin=$work/bin
mkdir -p "$repo" "$bin"
printf 'notes\n' > "$repo/README.md"
git -C "$repo" init -q
git -C "$repo" config user.email pre-commit@example.com
git -C "$repo" config user.name pre-commit
git -C "$repo" add README.md
ln -s "$(command -v bash)" "$bin/bash"
ln -s "$(command -v git)" "$bin/git"

checks=0
failures=0

pass() {
  checks=$((checks + 1))
  printf 'ok: %s\n' "$1"
}

fail() {
  checks=$((checks + 1))
  printf 'not ok: %s\n' "$1" >&2
}

status=0
(cd "$repo" && env -u GITLEAKS_CONFIG PATH="$bin" "$hook") >"$work/stdout" 2>"$work/stderr" || status=$?
if [[ $status -eq 1 ]] && grep -qF 'go install github.com/zricethezav/gitleaks/v8@v8.30.1' "$work/stderr"; then
  pass "Error: a missing gitleaks fails with the install hint"
else
  fail "Error: a missing gitleaks must fail with the install hint (exit $status)"
fi

cat > "$bin/gitleaks" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "$bin/gitleaks"

status=0
(cd "$repo" && env -u GITLEAKS_CONFIG PATH="$bin" "$hook") >"$work/stdout" 2>"$work/stderr" || status=$?
if [[ $status -eq 0 ]]; then
  pass "Happy path: an installed gitleaks lets the hook continue"
else
  fail "Happy path: an installed gitleaks must let the hook continue (exit $status)"
fi

if ((failures > 0)); then
  printf '%d of %d checks failed\n' "$failures" "$checks" >&2
  exit 1
fi

printf '%d checks passed\n' "$checks"
