#!/bin/sh
# Pulls one model into OLLAMA_MODELS while a server runs, then stops the
# server, so the model files are part of the image layer. Used by the Dockerfile.
set -eu

model="${1:?usage: legnaris-pull-model <model>}"

ollama serve &
server=$!

attempts=0
until ollama list >/dev/null 2>&1; do
  attempts=$((attempts + 1))
  if [ "$attempts" -gt 60 ]; then
    echo "ollama server did not start" >&2
    exit 1
  fi
  sleep 1
done

ollama pull "$model"
kill "$server"
wait "$server" || true
