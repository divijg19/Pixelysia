#!/usr/bin/env bash
# Publish the content-addressed assets to the Internet Archive origin and the
# Cloudflare Pages proxy. Requires an authenticated `ia` CLI and `bunx wrangler`.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

MANIFEST="${ASSET_MANIFEST:-assets/manifest.json}"
ASSET_SOURCE_DIR="${ASSET_SOURCE_DIR:-.}"
IA_ITEM="${IA_ITEM:-pixelysia-assets}"
PAGES_PROJECT="${PAGES_PROJECT:-pixelysia-assets}"
SKIP_IA="${SKIP_IA:-0}"

command -v jq > /dev/null || { echo "jq is required" >&2; exit 1; }

# Refuse to publish anything that does not match the checked-in manifest.
# ASSET_SOURCE_DIR mirrors the repository layout (themes/<id>/<file>, fonts/).
go run ./cmd/pixelysia assets verify --manifest "$MANIFEST" --dir "$ASSET_SOURCE_DIR"

stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT

# Internet Archive stores flat file names; object keys are v1/<sha>.<ext>.
jq -r '.assets[] | [(if .kind == "background" then "themes/" + .theme + "/" + .path else .path end), .object] | @tsv' "$MANIFEST" |
while IFS=$'\t' read -r src object; do
	cp -- "$ASSET_SOURCE_DIR/$src" "$stage/${object#*/}"
done

if [ "$SKIP_IA" != "1" ]; then
	command -v ia > /dev/null || { echo "ia is required; run: uv tool install internetarchive" >&2; exit 1; }
	ia upload "$IA_ITEM" "$stage"/* \
		-m mediatype:software \
		-m 'title:Pixelysia assets' \
		-m 'creator:Divij Ganjoo' \
		-m 'description:Background media and fonts for the Pixelysia SDDM theme runtime. Files are content-addressed by SHA-256. See https://github.com/divijg19/Pixelysia for attribution and licensing.' \
		-m 'subject:Pixelysia; SDDM; QML; wallpapers; fonts' \
		-c -v
fi

cp "$MANIFEST" hosting/lib/manifest.json
(
	cd hosting
	bunx wrangler pages deploy pages \
		--project-name "$PAGES_PROJECT" \
		--branch main \
		--commit-dirty=true
)
