# Pixelysia

Pixelysia is a Linux-native SDDM theming runtime and CLI.

## Quick Install

```bash
curl -fsSL https://raw.githubusercontent.com/divijg19/Pixelysia/main/install.sh | bash
```

Or clone and run locally:

```bash
git clone git@github.com:divijg19/Pixelysia.git
cd Pixelysia
./install.sh
```

`install.sh` is release-first:

1. Detects Linux architecture (`amd64` or `arm64`)
2. Resolves an installation source:
	- If run from a Pixelysia repository checkout, that checkout is used directly.
	- Otherwise exactly one release is resolved (the `releases/latest` redirect is followed once to its immutable tag), and the binary, theme payload and integrity metadata for that same release are downloaded together.
3. Verifies SHA-256 checksums (`pixelysia-checksums.txt`) against the exact bytes downloaded; any mismatch, truncation or missing metadata aborts before anything is installed
4. Falls back to a local build only when running inside a checkout and the verified binary download fails
5. Installs to `/usr/local/bin/pixelysia`
6. Runs `sudo PIXELYSIA_SOURCE_DIR=<resolved source> pixelysia install`
7. Optional: run `sudo pixelysia install --with-assets` to fetch background media and fonts from the asset host

A single installation therefore always consumes one coherent release, and artifacts that fail integrity verification are never installed. Checksums establish integrity relative to the release they were generated from; they do not provide cryptographic authenticity/signing.

## Installed Paths

Pixelysia installs fonts and themes using the `pixelysia` CLI.

- Fonts:
	- Source: hosted assets declared in `assets/manifest.json`
	- Destination: `/usr/share/fonts/pixelysia/`

- Themes:
	- Bundle: `/usr/share/sddm/themes/pixelysia/`
	- Internal themes: `/usr/share/sddm/themes/pixelysia/themes/<theme-id>/`

- SDDM config:
	- `/etc/sddm.conf.d/theme.conf`

## Themes

Themes are discovered structurally: any directory under `themes/` that contains a `Main.qml` entrypoint is a theme variant, at any depth. The canonical theme identifier is its path relative to `themes/`, so the terminal-style themes are addressed as `tui/Amber`, `tui/Emerald`, and so on.

Category directories without their own `Main.qml` (such as `themes/tui`) are containers only. A directory containing `metadata.desktop` but no `Main.qml` is rejected as malformed.

### Catalog

| Category | Themes |
|---|---|
| Pixel (video) | pixel-coffee, pixel-cyberpunk, pixel-dusk-city, pixel-emerald, pixel-hollowknight, pixel-munchlax, pixel-night-city, pixel-rainyroom, pixel-sakura, pixel-skyscrapers, pixel-waterfall |
| Scenic / video | winter, dog-samurai |
| Scenic / static image | field, girl-coffee, girl-pillow, man-bicycle, women-umbrella |
| Specialized video | enfield, sword, star-rail, forest |
| Game replica | nier-automata |
| Terminal (TUI) | tui/Amber, tui/Amethyst, tui/Crimson, tui/Emerald, tui/Indigo |

Pixelysia ships a curated selection derived from [Darkkal44/qylock](https://github.com/Darkkal44/qylock); it is intentionally not a full mirror of upstream. Font substitutions relative to upstream are made where licensing requires it and are noted per theme in each `theme.conf`.

## Requirements

- Linux
- SDDM
- `sudo`
- Qt 6 QML runtime: `QtQuick`, `QtQuick.Window`, `SddmComponents 2.0`
- `Qt5Compat.GraphicalEffects` for themes that use glow, blur, shadow, or gradient effects
- `QtMultimedia` for video backgrounds
- `curl` and `tar` for release downloads (not required when installing from a local build)
- Go toolchain only for the local build fallback in `install.sh`

## CLI Usage

```bash
# Install the Pixelysia SDDM bundle (dispatcher + all themes)
sudo PIXELYSIA_SOURCE_DIR="$(pwd)" pixelysia install

# Also fetch fonts and background media from the asset host
sudo PIXELYSIA_SOURCE_DIR="$(pwd)" pixelysia install --with-assets

# Pin a theme inside the bundle, or clear the pin
sudo pixelysia set tui/Amber
sudo pixelysia set --random

# List internal themes (the pinned theme is marked with '*')
pixelysia list

# Show the pinned theme, or "random"
pixelysia current

# Remove the bundle
sudo pixelysia remove pixelysia

# Hosted assets (manifest-based)
pixelysia assets list
pixelysia assets fetch --fonts
pixelysia assets fetch --theme forest --dest /path/to/assets
pixelysia assets fetch --asset-dir /path/to/local/assets
pixelysia assets verify --dir /path/to/assets

# Run system diagnostics
pixelysia doctor

# Validate a theme source tree (read-only)
pixelysia validate
pixelysia validate --source /path/to/Pixelysia

# Show the version of the running binary
pixelysia version
```

Asset commands read `assets/manifest.json`. Remote fetching requires a configured `baseUrl`; `--asset-dir` works without one. Hosting and publishing details are in [docs/asset-hosting.md](docs/asset-hosting.md).
Release binaries report their Git tag (injected at build time); locally built development binaries report `dev`.

`validate` checks a Pixelysia source tree without touching the system: structural theme validity, `metadata.desktop` presence (advisory), declared `background=` assets resolve to real files, declared `font=` families are represented in each theme's QML usage, and every theme reference in the root dispatcher resolves. It exits non-zero on fatal findings and runs in CI against this repository.

Font validation is textual/semantic within the theme source; it does not parse TTF name tables or prove that a runtime font engine will resolve the family.

Theme identifiers are path-safe: traversal segments (`..`), absolute paths, and separators other than `/` are rejected.

## Uninstall

Remove the installed bundle:

```bash
sudo pixelysia remove pixelysia
```

Removing the theme that SDDM currently selects prints a warning; SDDM then falls back to its embedded greeter until another theme is set. To fully uninstall Pixelysia:

```bash
sudo rm -rf /usr/share/fonts/pixelysia
sudo rm /etc/sddm.conf.d/theme.conf
sudo rm /usr/local/bin/pixelysia
```

## Troubleshooting

Run `pixelysia doctor` first — it verifies fonts, fontconfig discovery, installed themes, configuration presence and whether the configured current theme actually resolves. Common situations:

- **Theme does not appear / SDDM loads its default greeter** — the configured `Current=` names a theme that is not installed (for example after `remove`). Reinstall the bundle (`pixelysia install`) and select a theme with `pixelysia set <id>` or `pixelysia set --random`.
- **`doctor` reports "current theme ... is not installed"** — same cause; the configuration is dangling until you `set` an installed theme.
- **Fonts do not render** — check `doctor`: it reports both installed font files and whether fontconfig discovers them. If files exist but are not discovered, run `fc-cache -f` once.
- **Release verification fails during install.sh** — the installer refuses unverified downloads by design. Re-run; if it persists, compare your download against the release's `pixelysia-checksums.txt`.

## Testing

Run all tests:

```bash
go test ./...
```

Run with coverage:

```bash
go test ./... -cover
```

All tests use temporary directories and do not require root. When the suite runs from a repository checkout, discovery and validation are additionally exercised against the real theme tree.

### Runtime-style CLI tests

Runtime execution tests run `pixelysia` through subprocess calls (`go run ./cmd/pixelysia ...`) in isolated temporary environments.
These tests do not write to real system paths.

## CI and Releases

- CI workflow: `.github/workflows/ci.yml`
	- `go build ./...`
	- `go test -race -shuffle=on -count=1 ./...` with coverage
	- `pixelysia validate --source .` against the real theme tree
	- `go vet ./...`, `gofmt`, `govulncheck`, `shellcheck`, and `actionlint`
	- Weekly `go-version: stable` canary job
- Release workflow: `.github/workflows/release.yml`
	- Trigger: tag push matching `v*`
	- Builds static binaries (`CGO_ENABLED=0`) for `linux-amd64` and `linux-arm64`; the runtime payload contains QML, the shared UI, and the asset manifest, but no binary media or fonts
	- Publishes `pixelysia-linux-amd64`, `pixelysia-linux-arm64`, `pixelysia-payload.tar.gz`, and `pixelysia-checksums.txt` as release assets

## Development Notes

- Runtime source discovery prioritizes `PIXELYSIA_SOURCE_DIR`; installs require `Main.qml`, `Selection.qml`, `themes/`, `ui/`, and `assets/manifest.json`
- For local development, run commands from repository root or set `PIXELYSIA_SOURCE_DIR`
- Font cache refresh uses `fc-cache -f`
- Binary media and fonts are hosted on the Internet Archive and served through Cloudflare Pages; see [docs/asset-hosting.md](docs/asset-hosting.md)

## License and Attribution

Pixelysia is licensed under the GNU General Public License v3.0 (see [LICENSE](LICENSE)).

Fonts used by the themes: [Figtree](https://fonts.google.com/specimen/Figtree), [Pixelify Sans](https://fonts.google.com/specimen/Pixelify+Sans), [Orbitron](https://fonts.google.com/specimen/Orbitron) and [Share Tech Mono](https://fonts.google.com/specimen/Share+Tech+Mono) are distributed under the SIL Open Font License. [Itim](https://fonts.google.com/specimen/Itim) (used by the static-image scenic themes) is distributed under the SIL Open Font License. The Ninja Naruto fan font (`njnaruto.ttf`) originates from the upstream qylock distribution; its exact license could not be established from repository evidence — noted here rather than invented.

The QML themes are derived from [Darkkal44/qylock](https://github.com/Darkkal44/qylock), with modifications for bundled system fonts and Pixelysia packaging. The TUI themes are original Pixelysia work. All upstream credit belongs to darkkal.
