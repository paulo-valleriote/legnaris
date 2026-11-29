#!/usr/bin/env bash
# Renders banner.html and hld.html to PNG at 2x with a headless Chromium. Set CHROME to pick the binary.
set -euo pipefail
cd "$(dirname "$0")"
if [ -z "${CHROME:-}" ]; then
  # Playwright's build first: the snap package of Chromium cannot read files in hidden or temporary folders.
  for c in "$HOME"/.cache/ms-playwright/chromium-*/*/chrome "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
    "$(command -v google-chrome || true)" "$(command -v chromium || true)"; do
    if [ -x "$c" ]; then CHROME="$c"; break; fi
  done
fi
[ -n "${CHROME:-}" ] || { echo "No Chromium found. Set CHROME=/path/to/chrome." >&2; exit 1; }
shot() { # name width height
  rm -f "$1.png"
  "$CHROME" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=2 \
    --virtual-time-budget=10000 --window-size="$2,$3" --screenshot="$PWD/$1.png" "file://$PWD/$1.html"
  [ -s "$1.png" ] || { echo "Render failed: $1.png" >&2; exit 1; }
}
shot banner 1280 365
shot hld 1200 590
