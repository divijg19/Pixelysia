package pixelysia

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSelectionRoundTrip(t *testing.T) {
	setupTestGlobals(t)
	path := filepath.Join(t.TempDir(), selectionFile)

	if theme, err := ReadSelection(path); err != nil || theme != "" {
		t.Fatalf("missing selection = %q, %v", theme, err)
	}
	if err := WriteSelection(path, "tui/Amber"); err != nil {
		t.Fatal(err)
	}
	if theme, err := ReadSelection(path); err != nil || theme != "tui/Amber" {
		t.Fatalf("selection = %q, %v", theme, err)
	}
	if err := WriteSelection(path, ""); err != nil {
		t.Fatal(err)
	}
	if theme, err := ReadSelection(path); err != nil || theme != "" {
		t.Fatalf("cleared selection = %q, %v", theme, err)
	}
}

func TestSelectionRejectsMalformedContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), selectionFile)
	if err := os.WriteFile(path, []byte("QtObject {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSelection(path); err == nil {
		t.Fatal("expected malformed selection to fail")
	}

	if err := os.WriteFile(path, []byte(`QtObject { property string themeId: "../escape" }`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSelection(path); err == nil {
		t.Fatal("expected invalid theme id to fail")
	}
}

func TestPinTheme(t *testing.T) {
	setupTestGlobals(t)

	tmp := t.TempDir()
	sddmThemesDir = filepath.Join(tmp, "themes")
	sddmConfigDir = filepath.Join(tmp, "conf")
	sddmConfigPath = filepath.Join(sddmConfigDir, "theme.conf")
	if err := os.MkdirAll(filepath.Join(sddmThemesDir, fullThemeName, "themes", "forest"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sddmThemesDir, fullThemeName, "themes", "forest", "Main.qml"), []byte("Item {}"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := PinTheme("forest"); err != nil {
		t.Fatal(err)
	}
	if got, err := CurrentSelection(); err != nil || got != "forest" {
		t.Fatalf("CurrentSelection() = %q, %v", got, err)
	}
	if got, err := CurrentTheme(); err != nil || got != fullThemeName {
		t.Fatalf("CurrentTheme() = %q, %v", got, err)
	}

	if err := PinTheme(""); err != nil {
		t.Fatal(err)
	}
	if got, err := CurrentSelection(); err != nil || got != "random" {
		t.Fatalf("CurrentSelection() = %q, %v", got, err)
	}

	if err := PinTheme("missing"); err == nil {
		t.Fatal("expected missing theme to fail")
	}
}

func TestInstallPreservesSelection(t *testing.T) {
	setupTestGlobals(t)

	srcRoot := createSourceTree(t, []string{"alpha", "beta"})
	tmp := t.TempDir()
	sddmThemesDir = filepath.Join(tmp, "themes")
	fontDir = filepath.Join(tmp, "fonts")
	sddmConfigDir = filepath.Join(tmp, "conf")
	sddmConfigPath = filepath.Join(sddmConfigDir, "theme.conf")
	if err := os.Setenv(sourceDirEnv, srcRoot); err != nil {
		t.Fatal(err)
	}
	commandRunner = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	if err := Install(InstallOptions{}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := PinTheme("beta"); err != nil {
		t.Fatal(err)
	}
	if err := Install(InstallOptions{}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if got, err := CurrentSelection(); err != nil || got != "beta" {
		t.Fatalf("selection after reinstall = %q, %v", got, err)
	}
}
