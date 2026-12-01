#!/usr/bin/env bash
# Runs Lighthouse (mobile) on the built site's pages and prints the scores.
# Needs: ./scripts/build-wasm.sh, `npm --prefix web run build`, and a Chrome
# (Playwright's: `npx --prefix web playwright install chromium`).
set -euo pipefail
cd "$(dirname "$0")/.."
: "${CHROME_PATH:=$(find "$HOME/Library/Caches/ms-playwright" "$HOME/.cache/ms-playwright" -type f \( -name 'Google Chrome for Testing' -o -name chrome \) -path '*chrome-*' 2>/dev/null | head -1)}"
export CHROME_PATH
out=$(mktemp -d)
(cd web && exec ./node_modules/.bin/vite preview --port 4173 --strictPort >/dev/null 2>&1) &
server=$!
trap 'kill $server 2>/dev/null || true' EXIT
sleep 3
# Warm the server up so the first page isn't scored on a cold start.
curl -s -o /dev/null http://localhost:4173/ || true
for page in "" privacidade/ metodologia/; do
  npx -y lighthouse@13.6.0 "http://localhost:4173/$page" --quiet --chrome-flags="--headless=new" \
    --only-categories=performance,accessibility,best-practices,seo --output=json --output-path="$out/lh.json" >/dev/null 2>&1
  node -e 'const r=require(process.argv[1]); console.log((process.argv[2]||"home").padEnd(12), Object.values(r.categories).map(c=>c.id+":"+Math.round(c.score*100)).join("  "))' "$out/lh.json" "$page"
done
