package pixelysia

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

const selectionFile = "Selection.qml"

var selectionThemeRe = regexp.MustCompile(`(?m)property\s+string\s+themeId\s*:\s*"([^"]*)"`)

// SelectionPath is the generated file that pins one internal theme. It lives
// inside the installed bundle so the dispatcher can read it without any
// external context properties.
func SelectionPath() string {
	return filepath.Join(sddmThemesDir, fullThemeName, selectionFile)
}

// ReadSelection returns the pinned internal theme ID, or an empty string when
// the bundle randomises.
func ReadSelection(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read theme selection %s: %w", path, err)
	}

	match := selectionThemeRe.FindStringSubmatch(string(data))
	if len(match) != 2 {
		return "", fmt.Errorf("malformed theme selection %s", path)
	}
	theme := match[1]
	if theme != "" {
		if err := validateThemeName(theme); err != nil {
			return "", fmt.Errorf("invalid theme selection %q: %w", theme, err)
		}
	}
	return theme, nil
}

// WriteSelection atomically writes the pinned theme ID. An empty ID restores
// the random dispatcher.
func WriteSelection(path string, theme string) error {
	if theme != "" {
		if err := validateThemeName(theme); err != nil {
			return err
		}
	}
	content := fmt.Sprintf(`import QtQuick

QtObject {
    property string themeId: %q
}
`, theme)
	if err := writeFileAtomic(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write theme selection %s: %w", path, err)
	}
	return nil
}

// PinTheme selects one internal theme and points SDDM at the Pixelysia bundle.
// An empty theme clears the pin and leaves the bundle in random mode.
func PinTheme(theme string) error {
	bundle := filepath.Join(sddmThemesDir, fullThemeName)
	if err := ensureDirectory(bundle); err != nil {
		return fmt.Errorf("pixelysia bundle is not installed")
	}
	if theme != "" {
		main := filepath.Join(bundle, "themes", filepath.FromSlash(theme), "Main.qml")
		if err := ensureRegularFile(main); err != nil {
			return fmt.Errorf("theme %q is not installed in the pixelysia bundle", theme)
		}
	}

	if err := WriteSelection(SelectionPath(), theme); err != nil {
		return err
	}
	return SetTheme(fullThemeName)
}

// CurrentSelection returns the pinned theme ID, or "random".
func CurrentSelection() (string, error) {
	theme, err := ReadSelection(SelectionPath())
	if err != nil {
		return "", err
	}
	if theme == "" {
		return "random", nil
	}
	return theme, nil
}
