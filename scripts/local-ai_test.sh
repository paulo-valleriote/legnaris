#!/usr/bin/env bash
# Tests scripts/local-ai.sh without Ollama or a GPU: the hardware probes are
# stubbed and a small HTTP server plays Ollama and records what it was asked.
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

if setup present:1b http://127.0.0.1:1; then fail "a stopped Ollama must fail the setup"; fi
grep -q 'ollama.com/download' "$dir/err" || fail "a stopped Ollama must point to the installer"

echo "local-ai_test: ok"
