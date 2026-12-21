# Theme template

Copy this directory to `themes/<id>/` and adjust:

- `Main.qml` — visual layout.
- `theme.conf` — palette, font, and media descriptors.
- `metadata.desktop` — SDDM metadata (copy the shape from an existing theme).

Do not add images, videos, or fonts to the repository. Register them in
`assets/manifest.json` and use the shared `ui/Background.qml` helper.

From a theme at `themes/<id>/Main.qml`, shared components are imported with:

```qml
import "../../ui"
```

A theme at `themes/tui/<id>/Main.qml` uses `import "../../../ui"` instead.

Useful commands:

```bash
pixelysia validate --source .
pixelysia assets list
pixelysia assets fetch --theme <id> --dest /path/to/assets
```

See `docs/theme-authoring.md` and `docs/asset-hosting.md`.
