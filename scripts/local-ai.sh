#!/usr/bin/env bash
# Prepares the local model `make dev-ai` generates sheets with. It reads this
# machine's memory, picks the largest Qwen that fits, downloads it through Ollama
# and derives legnaris-local from it: the same weights with a context window large
# enough for a whole sheet, since Ollama's own default can be only 4096 tokens.
# Idempotent; a model that is already downloaded is not fetched again.
#
#   LOCAL_AI_MODEL=qwen3.5:9b   use this Ollama model instead of the detected one
#   LOCAL_AI_URL=http://...     Ollama address (default http://localhost:11434)
set -euo pipefail

readonly MODEL_ALIAS="legnaris-local"
readonly CONTEXT_TOKENS=16384
url="${LOCAL_AI_URL:-http://localhost:11434}"
readonly OLLAMA_URL="${url%/}"

log() { printf '[local-ai] %s\n' "$*" >&2; }

die() {
	log "error: $*"
	exit 1
}

# detect_memory prints "<gpu|cpu> <MiB>": the memory the model can really use.
# Apple Silicon shares its memory with the system, so two thirds count as GPU.
detect_memory() {
	local mib=0 card bytes
	if [ "$(uname -s)" = Darwin ]; then
		mib=$(($(sysctl -n hw.memsize) / 1048576))
		if [ "$(uname -m)" = arm64 ]; then
			echo "gpu $((mib * 2 / 3))"
		else
			echo "cpu $mib"
		fi
		return
	fi
	if command -v nvidia-smi >/dev/null 2>&1; then
		mib=$(nvidia-smi --query-gpu=memory.total --format=csv,noheader,nounits 2>/dev/null \
			| awk '/^[ \t]*[0-9]+/ {total += $1} END {print total + 0}') || mib=0
	fi
	if [ "$mib" -eq 0 ]; then
		for card in /sys/class/drm/card*/device/mem_info_vram_total; do
			[ -r "$card" ] || continue
			bytes=$(cat "$card")
			[ $((bytes / 1048576)) -gt "$mib" ] && mib=$((bytes / 1048576))
		done
	fi
	# Below 4 GiB it is an integrated GPU or too small to help: use the CPU.
	if [ "$mib" -ge 4000 ]; then
		echo "gpu $mib"
	else
		echo "cpu $(awk '/^MemTotal:/ {print int($2 / 1024)}' /proc/meminfo)"
	fi
}

# pick_model maps that memory to a model. Qwen 3.8 is published from 27B up, so
# smaller machines get Qwen 3.5. On a CPU speed is the limit, not memory: a larger
# model would outlast the generation timeout.
pick_model() {
	local device="$1" mib="$2"
	if [ "$device" = gpu ] && [ "$mib" -ge 22000 ]; then
		echo "qwen3.8:27b"
	elif [ "$device" = gpu ] && [ "$mib" -ge 10000 ]; then
		echo "qwen3.5:9b"
	elif [ "$device" = gpu ] && [ "$mib" -ge 5500 ]; then
		echo "qwen3.5:4b"
	elif [ "$device" = cpu ] && [ "$mib" -ge 11000 ]; then
		echo "qwen3.5:4b"
	else
		echo "qwen3.5:2b"
	fi
}

api() {
	local path="$1"
	shift
	curl -fsS --noproxy '*' "$OLLAMA_URL$path" "$@"
}

has_model() {
	api /api/show -d "{\"model\":\"$1\"}" >/dev/null 2>&1
}

pull_model() {
	log "downloading $1 (several GB, first run only)"
	if command -v ollama >/dev/null 2>&1; then
		OLLAMA_HOST="$OLLAMA_URL" ollama pull "$1" >&2
	else
		api /api/pull -d "{\"model\":\"$1\",\"stream\":false}" >/dev/null
	fi
}

# check_model asks for schema-bound JSON the way the worker does, which also
# loads the weights so the first sheet does not pay for it.
check_model() {
	local answer
	answer=$(api /v1/chat/completions --max-time 600 -H 'Content-Type: application/json' -d '{
		"model": "'"$MODEL_ALIAS"'",
		"max_tokens": 200,
		"reasoning": {"effort": "none"},
		"messages": [{"role": "user", "content": "Name a dwarf cleric."}],
		"response_format": {"type": "json_schema", "json_schema": {"name": "output", "strict": true, "schema": {
			"type": "object", "additionalProperties": false, "required": ["name"],
			"properties": {"name": {"type": "string", "maxLength": 40}}}}}
	}') || return 1
	printf '%s' "$answer" | node -e '
		const body = JSON.parse(require("fs").readFileSync(0, "utf8"));
		if (typeof JSON.parse(body.choices[0].message.content).name !== "string") process.exit(1);
	' 2>/dev/null
}

main() {
	local device mib base
	command -v curl >/dev/null 2>&1 || die "'curl' is required but not installed"
	command -v node >/dev/null 2>&1 || die "'node' is required but not installed"

	[[ "$OLLAMA_URL" =~ ^https?:// ]] || die "LOCAL_AI_URL must start with http:// or https://"

	base="${LOCAL_AI_MODEL:-}"
	if [ -z "$base" ]; then
		read -r device mib < <(detect_memory)
		base=$(pick_model "$device" "$mib")
		log "detected $device memory: $((mib / 1024)) GiB; using $base (override with LOCAL_AI_MODEL)"
	fi
	[[ "$base" =~ ^[A-Za-z0-9._:/-]+$ ]] || die "LOCAL_AI_MODEL is not a valid model name"

	api /api/version >/dev/null 2>&1 \
		|| die "Ollama is not answering on $OLLAMA_URL; install it from https://ollama.com/download and open the app (or run: ollama serve)"
	has_model "$base" || pull_model "$base" || die "could not download $base"
	api /api/create -d "{\"model\":\"$MODEL_ALIAS\",\"from\":\"$base\",\"parameters\":{\"num_ctx\":$CONTEXT_TOKENS},\"stream\":false}" >/dev/null \
		|| die "could not create $MODEL_ALIAS from $base"

	log "loading the model and checking its JSON output"
	check_model || die "$base did not return valid JSON; update Ollama or try another LOCAL_AI_MODEL"
	log "ready: $MODEL_ALIAS ($base) on $OLLAMA_URL"
}

if [ "${BASH_SOURCE[0]}" = "$0" ]; then
	main
fi
