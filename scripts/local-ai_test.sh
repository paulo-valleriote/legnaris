#!/usr/bin/env bash
# Tests scripts/local-ai.sh without Ollama or a GPU: the hardware probes are
# stubbed and a small HTTP server plays Ollama and records what it was asked.
# The LOCAL_AI wiring of dev.sh and dev-paid.sh run against a stubbed docker.
set -euo pipefail

cd "$(dirname "$0")/.."

dir="$(mktemp -d)"
server_pid=""
# shellcheck disable=SC2329 # invoked through the EXIT trap
cleanup() {
	[ -n "$server_pid" ] && kill "$server_pid" 2>/dev/null
	rm -rf "$dir"
}
trap cleanup EXIT

fail() {
	echo "local-ai_test: $*" >&2
	exit 1
}

expect() {
	[ "$2" = "$3" ] || fail "$1: want '$2', got '$3'"
}

# shellcheck source=scripts/local-ai.sh
. scripts/local-ai.sh

while read -r device mib want; do
	expect "pick_model $device $mib" "$want" "$(pick_model "$device" "$mib")"
done <<'CASES'
gpu 24564 qwen3.8:27b
gpu 22000 qwen3.8:27b
gpu 21999 qwen3.5:9b
gpu 10000 qwen3.5:9b
gpu 9999 qwen3.5:4b
gpu 5500 qwen3.5:4b
gpu 5499 qwen3.5:2b
cpu 131072 qwen3.5:4b
cpu 11000 qwen3.5:4b
cpu 10999 qwen3.5:2b
cpu 0 qwen3.5:2b
CASES

mkdir "$dir/mac" "$dir/nvidia" "$dir/broken"
stub() {
	printf '#!/bin/sh\n%s\n' "$2" >"$1"
	chmod +x "$1"
}
# shellcheck disable=SC2016 # expanded by the stub
stub "$dir/mac/uname" '[ "$1" = -m ] && echo arm64 || echo Darwin'
stub "$dir/mac/sysctl" 'echo 38654705664'
stub "$dir/nvidia/uname" 'echo Linux'
stub "$dir/nvidia/nvidia-smi" 'echo 12282; echo 12282'
stub "$dir/broken/uname" 'echo Linux'
stub "$dir/broken/nvidia-smi" 'echo "NVIDIA-SMI has failed"; exit 9'

expect "Apple Silicon shares two thirds of 36 GiB" "gpu 24576" "$(PATH="$dir/mac:$PATH" detect_memory)"
expect "several NVIDIA cards add up" "gpu 24564" "$(PATH="$dir/nvidia:$PATH" detect_memory)"
if [ -r /proc/meminfo ] && ! compgen -G '/sys/class/drm/card*/device/mem_info_vram_total' >/dev/null; then
	[[ "$(PATH="$dir/broken:$PATH" detect_memory)" =~ ^cpu\ [1-9][0-9]*$ ]] || fail "a failing nvidia-smi must fall back to the CPU"
fi

cat >"$dir/ollama.js" <<'SERVER'
const fs = require('fs');
const dir = process.argv[2];
const models = new Set(['present:1b']);
require('http').createServer((req, res) => {
  let raw = '';
  req.on('data', (chunk) => (raw += chunk)).on('end', () => {
    const body = raw ? JSON.parse(raw) : {};
    fs.appendFileSync(`${dir}/calls`, `${req.url} ${JSON.stringify(body)}\n`);
    const reply = (status, value) => res.writeHead(status).end(JSON.stringify(value));
    if (req.url === '/api/show') return reply(models.has(body.model) ? 200 : 404, {});
    if (req.url === '/api/pull') {
      if (body.model === 'missing:1b') return reply(500, { error: 'no such model' });
      models.add(body.model);
    }
    if (req.url === '/v1/chat/completions') {
      const content = fs.existsSync(`${dir}/prose`) ? 'Sure! Here is a name' : '{"name":"Durgan"}';
      return reply(200, { choices: [{ message: { content } }] });
    }
    return reply(200, {});
  });
}).listen(0, '127.0.0.1', function () {
  fs.writeFileSync(`${dir}/port.tmp`, String(this.address().port));
  fs.renameSync(`${dir}/port.tmp`, `${dir}/port`);
});
SERVER
node "$dir/ollama.js" "$dir" &
server_pid=$!
for _ in $(seq 1 100); do
	[ -f "$dir/port" ] && break
	sleep 0.1
done
[ -f "$dir/port" ] || fail "the stub server did not start"
stub_url="http://127.0.0.1:$(cat "$dir/port")"

# The ollama CLI is hidden so the download goes through the stub server.
mkdir "$dir/bin"
for tool in bash env curl node uname awk; do ln -s "$(command -v "$tool")" "$dir/bin/$tool"; done
setup() {
	: >"$dir/calls"
	PATH="$dir/bin" LOCAL_AI_URL="${2:-$stub_url}" LOCAL_AI_MODEL="$1" scripts/local-ai.sh 2>"$dir/err"
}

setup new:1b || fail "a first run must succeed: $(cat "$dir/err")"
grep -q '^/api/pull .*"new:1b"' "$dir/calls" || fail "a missing model must be downloaded"
grep -q '^/api/create .*"legnaris-local","from":"new:1b","parameters":{"num_ctx":16384}' "$dir/calls" \
	|| fail "the derived model must carry the context window"

setup new:1b || fail "a second run must succeed"
if grep -q '^/api/pull' "$dir/calls"; then fail "a downloaded model must not be downloaded again"; fi

if setup missing:1b; then fail "a failed download must fail the setup"; fi
grep -q 'could not download missing:1b' "$dir/err" || fail "a failed download must name the model"

if setup 'bad"name'; then fail "an invalid model name must be refused"; fi
[ ! -s "$dir/calls" ] || fail "an invalid model name must never reach Ollama"

touch "$dir/prose"
if setup present:1b; then fail "a model that ignores the schema must fail the setup"; fi
rm "$dir/prose"

setup present:1b "$stub_url/" || fail "a trailing slash must be accepted"
grep -q '^/api/version ' "$dir/calls" || fail "a trailing slash must not double the path: $(cat "$dir/calls")"

if setup present:1b 127.0.0.1:1; then fail "an Ollama address without a scheme must be refused"; fi
grep -q 'must start with http' "$dir/err" || fail "a bad address must name the expected form"

: >"$dir/calls"
PATH="$dir/nvidia:$dir/bin" LOCAL_AI_URL="$stub_url" LOCAL_AI_MODEL="" scripts/local-ai.sh 2>"$dir/err" \
	|| fail "a detected model must be set up: $(cat "$dir/err")"
grep -q '^/api/create .*"from":"qwen3.8:27b"' "$dir/calls" || fail "the detected memory must pick the model"

if setup present:1b http://127.0.0.1:1; then fail "a stopped Ollama must fail the setup"; fi
grep -q 'ollama.com/download' "$dir/err" || fail "a stopped Ollama must point to the installer"

mkdir -p "$dir/repo/scripts" "$dir/devbin"
cp scripts/dev.sh scripts/dev-env.sh "$dir/repo/scripts/"
# shellcheck disable=SC2016 # expanded by the stub
stub "$dir/devbin/docker" 'echo "$*" >>"$STUB_DIR/docker"'
# shellcheck disable=SC2016 # expanded by the stub
stub "$dir/devbin/go" 'env >"$STUB_DIR/env"; exit 1'
stub "$dir/devbin/npm" 'exit 0'
dev_ai() {
	stub "$dir/repo/scripts/local-ai.sh" "exit $1"
	: >"$dir/docker"
	STUB_DIR="$dir" PATH="$dir/devbin:$PATH" LOCAL_AI=1 LOCAL_AI_URL=http://ai.test:1/ LLM_API_KEY=paid-key \
		"$dir/repo/scripts/dev.sh" >"$dir/dev.log" 2>&1
}

if dev_ai 1; then fail "dev-ai must stop when the model is not ready"; fi
[ ! -s "$dir/docker" ] || fail "a failed model setup must not touch a running stack: $(cat "$dir/docker")"

if dev_ai 0; then fail "the stubbed build must stop dev.sh"; fi
[ -f "$dir/env" ] || fail "dev-ai must reach the build: $(cat "$dir/dev.log")"
for want in GENERATION_ENABLED=true GENERATION_TOOLS_ENABLED=false LLM_PROVIDER=openrouter \
	LLM_BASE_URL=http://ai.test:1/v1 LLM_API_KEY=local LLM_MODEL=legnaris-local \
	LLM_REASONING_EFFORT=none LLM_TIMEOUT=9m; do
	grep -qx "$want" "$dir/env" || fail "dev-ai must export $want"
done

for bad in 600 15m 10m 541s 0s 1h; do
	if LOCAL_AI_TIMEOUT="$bad" dev_ai 0; then fail "LOCAL_AI_TIMEOUT=$bad must be refused"; fi
	grep -q 'LOCAL_AI_TIMEOUT must be' "$dir/dev.log" || fail "LOCAL_AI_TIMEOUT=$bad must be refused by name"
	[ ! -s "$dir/docker" ] || fail "a bad timeout must not touch a running stack"
done
LOCAL_AI_TIMEOUT=540s dev_ai 0 || true
grep -qx LLM_TIMEOUT=540s "$dir/env" || fail "a valid LOCAL_AI_TIMEOUT must be exported"

# The stub runs the mongosh script of dev-paid.sh against an in-memory database.
cat >"$dir/mongosh.js" <<'MONGOSH'
const fs = require('fs');
const dir = process.env.STUB_DIR;
const state = JSON.parse(fs.readFileSync(`${dir}/db.json`, 'utf8'));
const match = (row, query) => Object.entries(query).every(([key, want]) => {
  if (want && want.$in) return want.$in.includes(row[key]);
  if (want && want.$ne !== undefined) return row[key] !== want.$ne;
  return row[key] === want;
});
const collection = (rows) => ({
  findOne: (query) => rows.find((row) => match(row, query)) || null,
  deleteMany: (query) => {
    for (let i = rows.length - 1; i >= 0; i--) if (match(rows[i], query)) rows.splice(i, 1);
  },
  insertOne: (row) => rows.push(row),
  updateOne: (query, update) => {
    const row = rows.find((candidate) => match(candidate, query));
    if (!row) return;
    Object.assign(row, update.$set);
    for (const [key, by] of Object.entries(update.$inc)) row[key] = (row[key] || 0) + by;
  },
});
const db = { users: collection(state.users), subscriptions: collection(state.subscriptions) };
const save = () => fs.writeFileSync(`${dir}/db.json`, JSON.stringify(state));
new Function('db', 'print', 'quit', 'NumberLong', 'require', process.argv[2])(
  db, console.log, (code) => { save(); process.exit(code); }, Number, require);
save();
MONGOSH
# shellcheck disable=SC2016 # expanded by the stub
stub "$dir/devbin/docker" '[ "$1" = port ] && exit 0; echo "$*" >"$STUB_DIR/docker"; while [ "$1" != --eval ]; do shift; done; ACCOUNT_EMAIL="$MAIL" exec node "$STUB_DIR/mongosh.js" "$2"'
dev_paid() {
	STUB_DIR="$dir" MAIL="$1" PATH="$dir/devbin:$PATH" scripts/dev-paid.sh "$1" >"$dir/paid.log" 2>&1
}

printf '%s' '{"users":[{"_id":"u1","email":"a@x.test","plan":"free"}],"subscriptions":[{"user_id":"u1","status":"pending"}]}' >"$dir/db.json"
code=0
dev_paid "" || code=$?
expect "dev-paid without an e-mail" 2 "$code"
if dev_paid b@x.test; then fail "an unknown account must fail"; fi
dev_paid ' A@x.test ' || fail "dev-paid must succeed: $(cat "$dir/paid.log")"
dev_paid a@x.test || fail "a second dev-paid must succeed"
grep -q '/legnaris?' "$dir/docker" || fail "dev-paid must default to the legnaris database"
DATABASE_NAME=other dev_paid a@x.test || fail "dev-paid must accept another database name"
grep -q '/other?' "$dir/docker" || fail "dev-paid must follow DATABASE_NAME"
node -e '
	const { users, subscriptions } = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
	const [user] = users;
	const [sub] = subscriptions;
	const ok = user.plan === "paid" && user.plan_version === 1 && subscriptions.length === 1
		&& sub.user_id === "u1" && sub.plan_id === "paid" && sub.provider === "comp" && sub.status === "active"
		&& /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(sub._id);
	process.exit(ok ? 0 : 1);
' "$dir/db.json" || fail "dev-paid must grant the paid plan once: $(cat "$dir/db.json")"

echo "local-ai_test: ok"
