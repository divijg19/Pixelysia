package pixelysia

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLISetListAndCurrent(t *testing.T) {
	setupTestGlobals(t)

	tmp := t.TempDir()
	sddmThemesDir = filepath.Join(tmp, "themes")
	sddmConfigDir = filepath.Join(tmp, "conf")
	sddmConfigPath = filepath.Join(sddmConfigDir, "theme.conf")
	for _, id := range []string{"forest", "tui/Amber"} {
		dir := filepath.Join(sddmThemesDir, fullThemeName, "themes", filepath.FromSlash(id))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "Main.qml"), []byte("Item {}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	cli := NewCLI(&out, &errOut)

	if code := cli.Run([]string{"set", "forest"}); code != 0 {
		t.Fatalf("set exit = %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Theme set to forest") {
		t.Fatalf("unexpected set output: %s", out.String())
	}

	out.Reset()
	if code := cli.Run([]string{"list"}); code != 0 {
		t.Fatalf("list exit = %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "* forest") || !strings.Contains(out.String(), "  tui/Amber") {
		t.Fatalf("unexpected list output: %s", out.String())
	}

	out.Reset()
	if code := cli.Run([]string{"current"}); code != 0 {
		t.Fatalf("current exit = %d, stderr: %s", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != "forest" {
		t.Fatalf("unexpected current output: %q", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := cli.Run([]string{"set", "--random"}); code != 0 {
		t.Fatalf("set --random exit = %d, stderr: %s", code, errOut.String())
	}
	out.Reset()
	if code := cli.Run([]string{"current"}); code != 0 {
		t.Fatalf("current exit = %d, stderr: %s", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != "random" {
		t.Fatalf("unexpected current output after clear: %q", out.String())
	}
}
