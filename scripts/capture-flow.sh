#!/usr/bin/env bash
# Records a flow of the real web client (web/e2e/capture/<flow>.capture.ts) on a
# phone and a desktop: a screenshot per step and a video. The flow also runs on
# origin/main as "before", unless --current asks for this working copy alone.
# Usage: scripts/capture-flow.sh <flow> [--current]
set -euo pipefail

flow=${1:-}
mode=${2:-}
root=$(git rev-parse --show-toplevel)
if [[ ! $flow =~ ^[a-z0-9_]+$ || ! -f $root/web/e2e/capture/$flow.capture.ts || ! $mode =~ ^(--current)?$ ]]; then
  echo "usage: $0 <flow> [--current], where web/e2e/capture/<flow>.capture.ts exists" >&2
  exit 2
fi
command -v ffmpeg >/dev/null || { echo "ffmpeg is required: sudo apt install ffmpeg" >&2; exit 2; }

digest=$("$root/scripts/hooks/capture-reminder.sh" --digest)
name=$flow-$(date +%Y%m%d-%H%M%S)
dest=${ORCA_CHAT_SCRATCH_DIR:-$root/.captures}
out=$dest/$name
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$out"

free_port() {
  node -e 'const s = require("net").createServer().listen(0, () => { console.log(s.address().port); s.close(); })'
}

record() {
  local side=$1 app=$2 port
  port=$(free_port)
  (cd "$root/web" && CAPTURE_APP=$app CAPTURE_PORT=$port CAPTURE_OUT=$out/$side CAPTURE_DIST=$work/dist-$side \
    npx --no-install playwright test -c playwright.capture.config.ts "/$flow.capture.ts") >"$out/$side.log" 2>&1
}

side=current
before_pid=""
if [[ $mode != --current ]]; then
  side=after
  git -C "$root" archive origin/main | tar -x -C "$work"
  ln -s "$root/web/node_modules" "$work/web/node_modules"
  git -C "$root" diff --quiet origin/main -- web/package-lock.json ||
    echo "warning: dependencies changed; \"before\" runs with the ones of this branch" >&2
  record before "$work/web" &
  before_pid=$!
fi

after=0
record "$side" "$root/web" || after=$?
if [[ -n $before_pid ]] && ! wait "$before_pid"; then
  echo "warning: the flow did not finish on origin/main; see $out/before.log" >&2
fi
if ((after != 0)); then
  tail -n 40 "$out/$side.log" >&2
  exit 1
fi

shopt -s nullglob
pids=()
for video in "$out"/*/*.webm; do
  ffmpeg -v error -y -i "$video" -c:v libx264 -crf 16 -pix_fmt yuv420p -movflags +faststart "${video%.webm}.mp4" &
  pids+=($!)
done
for pid in "${pids[@]}"; do wait "$pid"; done

figure() {
  local side=$1 file=$2 label=$3
  [[ -f $out/$side/$file ]] || return 0
  printf '<figure><figcaption>%s: %s</figcaption><img src="%s/%s/%s" alt="%s"></figure>\n' \
    "${side^}" "$label" "$name" "$side" "$file" "$label"
}

{
  cat <<'HTML'
<!doctype html><meta charset="utf-8"><title>Screen capture</title>
<style>
body{margin:0;font-family:var(--font-sans,sans-serif);background:var(--background,#fff);color:var(--foreground,#171717)}
.row{display:flex;flex-wrap:wrap;gap:16px;margin-bottom:24px}
figure{margin:0}figcaption{margin-bottom:6px;font-size:13px;color:var(--muted-foreground,#666)}
img{display:block;max-width:100%;border:1px solid var(--border,#ddd)}
.phone img{width:280px}
</style>
HTML
  for device in phone desktop; do
    printf '<h2>%s</h2>\n' "${device^}"
    for shot in "$out"/*/"$device"-*.png; do basename "$shot"; done | sort -u |
      while IFS= read -r file; do
        label=${file#"$device"-??-}
        label=${label%.png}
        printf '<div class="row %s">\n' "$device"
        figure before "$file" "${label//-/ }"
        figure "$side" "$file" "${label//-/ }"
        printf '</div>\n'
      done
  done
} >"$dest/$name.html"

# A flow that origin/main also has still owes its "before": the reminder stays on.
if [[ $mode != --current ]] || ! git -C "$root" cat-file -e "origin/main:web/e2e/capture/$flow.capture.ts" 2>/dev/null; then
  printf '%s\n' "$digest" >"$(git -C "$root" rev-parse --path-format=absolute --git-path screen-capture.sha)"
fi
echo "page: $dest/$name.html"
for video in "$out"/*/*.mp4; do echo "video: $video"; done
screens=$("$root/scripts/hooks/capture-reminder.sh" --screens)
if [[ -n $screens ]]; then
  printf 'changed screens on this branch; record another flow for each one "%s" does not show:\n%s\n' "$flow" "$screens"
fi
