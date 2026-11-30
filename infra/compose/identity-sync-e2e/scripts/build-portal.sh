#!/usr/bin/env bash
# Builds the dashboard portal (frontend/) for the e2e stack and assembles it in
# generated/portal-root, which Caddy serves at https://dashboard.e2e.test:18443/.
#
# - Uses the workspace micro-frontends (no published packages).
# - The production build self-hosts React and the other shared dependencies
#   (frontend/scripts/build-vendor-modules.mjs), so the stack reaches no CDN.
# - config.js points the portal at the same origin (/api), as production does.
#
# The build rewrites two tracked files (public/import-map.json and
# public/version-manifest.json); they are restored afterwards.
# Skips the build when generated/portal-root exists, unless IDSYNC_E2E_REBUILD_PORTAL=1.
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$here/../../.." && pwd)"
fe="$repo/frontend"
out="$here/generated/portal-root"

if [ -f "$out/index.html" ] && [ "${IDSYNC_E2E_REBUILD_PORTAL:-}" != "1" ]; then
  echo "portal: reusing $out (IDSYNC_E2E_REBUILD_PORTAL=1 rebuilds it)"
  exit 0
fi
command -v node >/dev/null || { echo "portal: node is required (Node 22)"; exit 1; }

backup="$(mktemp -d)"
restore() {
  cp "$backup/import-map.json" "$fe/public/import-map.json"
  cp "$backup/version-manifest.json" "$fe/public/version-manifest.json"
  rm -rf "$backup"
}
cp "$fe/public/import-map.json" "$fe/public/version-manifest.json" "$backup/"
trap restore EXIT

cd "$fe"
[ -d node_modules ] || npm ci --no-audit --no-fund
FRONTEND_MODULE_SOURCE=workspace FRONTEND_ASSET_BASE_URL=/ FRONTEND_BASE_PATH=/ npm run build:docker

rm -rf "$out.tmp"
mkdir -p "$out.tmp"
cp -R dist/. "$out.tmp/"
python3 -I - "$out.tmp" <<'EOF'
import json, sys
from pathlib import Path
root = Path(sys.argv[1])
if "esm.sh" in (root / "index.html").read_text():
    sys.exit("index.html still references esm.sh")
(root / "config.js").write_text(
    "/* idsync-e2e: same-origin API */\nwindow.__APP_CONFIG__ = "
    + json.dumps({"API_BASE_URL": "/api", "microfrontendMode": "remote", "singleSpaOrchestration": True,
                  "microfrontendMountMode": "orchestrated", "sidePanelDocking": True})
    + ";\n")
EOF
rm -rf "$out"
mv "$out.tmp" "$out"
echo "portal: assembled $out"
