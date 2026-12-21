# Asset hosting

Binary assets are stored in the Internet Archive and served through a
Cloudflare Pages Function proxy. The repository keeps the manifest, checksums,
attribution, and licence text.

## Prerequisites

- An Internet Archive account.
- The `ia` CLI: `uv tool install internetarchive`, then `ia configure`.
- A Cloudflare account with Pages access and an authenticated `wrangler`
  (`bunx wrangler login`).

## Internet Archive origin

Item: `pixelysia-assets`

Files are stored flat by content hash:

```text
<sha256>.mp4
<sha256>.png
<sha256>.ttf
```

The proxy maps public paths `/v1/<sha256>.<ext>` to
`https://archive.org/download/pixelysia-assets/<sha256>.<ext>`.

Upload with metadata:

```bash
ia upload pixelysia-assets <files> \
  -m mediatype:software \
  -m 'title:Pixelysia assets' \
  -m 'creator:Divij Ganjoo' \
  -m 'description:Background media and fonts for the Pixelysia SDDM theme runtime.' \
  -m 'subject:Pixelysia; SDDM; QML; wallpapers; fonts'
```

## Cloudflare Pages proxy

Project: `pixelysia-assets`

- Static root: `hosting/pages/`
- Functions: `hosting/functions/`
- Shared manifest copy: `hosting/lib/manifest.json`
- Production URL: `https://pixelysia-assets.pages.dev/`

Deploy with:

```bash
bunx wrangler pages project create pixelysia-assets --production-branch main
(cd hosting && bunx wrangler pages deploy pages --project-name pixelysia-assets --branch main)
```

In normal use, run `scripts/assets-publish.sh` instead; it performs the
verification and deployment together.

`scripts/assets-publish.sh` verifies the local assets, stages flat files for
Internet Archive, uploads them, copies `assets/manifest.json` into the Pages
project, and deploys the Function.

Set `ASSET_SOURCE_DIR` when the binaries are no longer in the checkout:

```bash
ASSET_SOURCE_DIR=/path/to/asset-root ./scripts/assets-publish.sh
```

The directory must mirror the repository layout (`themes/<id>/<file>`,
`fonts/<file>`). An extracted backup or the asset cache works.

## Proxy behaviour

`hosting/functions/v1/[[path]].js`:

- Serves `GET` and `HEAD` only.
- Allowlists paths from the manifest; it is not an open proxy.
- Forwards `Range` requests and preserves `206 Partial Content`.
- Caches full objects up to 24 MiB through the Cache API. Larger objects are
  proxied without caching.
- Sets immutable cache headers, a stable content type, CORS, and `nosniff`.
- Returns `404` for unknown objects and `502` for origin failures.

Workers Free limits that bound this design: 100,000 requests/day, 10 ms CPU,
128 MB memory, 50 subrequests per request, and 512 MB per Cache API object.

## Manifest

```json
{
  "version": 1,
  "status": "draft",
  "baseUrl": "https://pixelysia-assets.pages.dev/",
  "assets": [
    {
      "kind": "background",
      "theme": "forest",
      "path": "bg.mp4",
      "type": "video",
      "sha256": "<64 hex characters>",
      "size": 53320657,
      "object": "v1/<sha256>.mp4"
    }
  ]
}
```

`baseUrl` is the Pages proxy. `object` is the path below it. `sha256` and
`size` are verified after every download.

## CLI

```bash
pixelysia assets list
pixelysia assets fetch
pixelysia assets fetch --theme forest
pixelysia assets fetch --fonts
pixelysia assets fetch --asset-dir /path/to/local/assets
pixelysia assets verify
pixelysia assets verify --dir /path/to/assets
```

The local asset directory mirrors the repository layout:

```text
themes/forest/bg.mp4
fonts/Itim-Regular.ttf
```

## Operations

- Keep a local mirror of every object and the manifest checksums.
- To migrate hosts, sync the objects, update `baseUrl`, and keep the same
  object keys. Clients verify content, not the host.
- Never commit API tokens or S3 credentials.
- Public asset downloads stay HTTPS. SSH applies to Git remotes, not asset
  delivery.
