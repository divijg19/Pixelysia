# Theme authoring

A Pixelysia theme is a directory below `themes/` containing:

- `Main.qml` — required entry point.
- `theme.conf` — optional palette and media descriptors.
- `metadata.desktop` — recommended SDDM metadata.

The repository contains QML, configuration, and documentation only. Images,
videos, and fonts live on the asset host and are declared in
`assets/manifest.json`.

## theme.conf

```ini
[General]
type=image
background=bg.png
font=Pixelify Sans
color=#101010
accent=#ffffff
fontSize=14
```

Keys:

| Key | Meaning |
|---|---|
| `type` | `image`, `video`, or `color` |
| `background` | File name relative to the theme directory |
| `font` | Font family used by the layout |
| `color` | Base and fallback colour |
| `accent` | Highlight colour |
| `fontSize` | Base font size |

`ThemeConfig.qml` reads these through SDDM's `config` object and supplies
defaults when a key is absent.

## Shared components

From `themes/<id>/Main.qml`:

```qml
import "../../ui"
```

From `themes/tui/<id>/Main.qml`:

```qml
import "../../../ui"
```

Available helpers:

- `ThemeConfig` — typed access to `theme.conf`.
- `Background` — image, video, or colour background with fallback.
- `ImageBackground`, `VideoBackground`, `ColorBackground` — lower-level pieces.
- `LoginController` — session index, login, error handling, focus, keyboard guard.

`VideoBackground.qml` imports QtMultimedia. `Background.qml` loads it only when
a video source is selected, so image and colour themes do not require it.

## Media

`Background` expects a resolved URL:

```qml
Background {
    anchors.fill: parent
    source: theme.background !== "" ? Qt.resolvedUrl(theme.background) : ""
    mediaType: theme.mediaType
    fallbackColor: theme.color
}
```

When the asset is missing, the theme falls back to colour. Runtime network
fetching is deliberately off by default; the greeter may run before networking
or without a CA store.

Register assets in `assets/manifest.json` and fetch them with:

```bash
pixelysia assets fetch --theme <id>
pixelysia assets fetch --fonts
```

## Login

```qml
LoginController {
    id: login
    sddm: typeof sddm !== "undefined" ? sddm : null
    userModel: typeof userModel !== "undefined" ? userModel : null
    sessionModel: typeof sessionModel !== "undefined" ? sessionModel : null
    keyboard: typeof keyboard !== "undefined" ? keyboard : null
    passwordInput: password
}
```

Use `login.login()` instead of calling `sddm.login()` directly. This keeps the
selected session, clears the password on failure, and guards optional SDDM
objects that are absent in test and Quickshell environments.

## Validation

```bash
pixelysia validate --source .
go test ./...
```
