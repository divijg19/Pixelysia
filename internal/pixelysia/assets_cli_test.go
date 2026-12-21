package pixelysia

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIAssetsListAndVerify(t *testing.T) {
	data := []byte("cli asset")
	entry := testAsset(data)
	manifestPath := writeTestManifest(t, AssetManifest{Version: 1, Assets: []AssetEntry{entry}})

	root := t.TempDir()
	assetPath := filepath.Join(root, entry.LocalPath())
	if err := os.MkdirAll(filepath.Dir(assetPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(assetPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	var errOut bytes.Buffer
	cli := NewCLI(&out, &errOut)

	if code := cli.Run([]string{"assets", "list", "--manifest", manifestPath, "--dir", root}); code != 0 {
		t.Fatalf("list exit = %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "ok") {
		t.Fatalf("expected ok status, got: %s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := cli.Run([]string{"assets", "verify", "--manifest", manifestPath, "--dir", root}); code != 0 {
		t.Fatalf("verify exit = %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "[OK] forest/bg.mp4") {
		t.Fatalf("expected verified asset, got: %s", out.String())
	}

	if err := os.WriteFile(assetPath, []byte("corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := cli.Run([]string{"assets", "verify", "--manifest", manifestPath, "--dir", root}); code == 0 {
		t.Fatal("expected verify to fail for a corrupt asset")
	}
	if !strings.Contains(errOut.String(), "[FAIL]") {
		t.Fatalf("expected failure output, got: %s", errOut.String())
	}
}

func TestCLIAssetsFetchRequiresMatchingEntries(t *testing.T) {
	entry := testAsset([]byte("asset"))
	manifestPath := writeTestManifest(t, AssetManifest{Version: 1, Assets: []AssetEntry{entry}})

	var out bytes.Buffer
	var errOut bytes.Buffer
	cli := NewCLI(&out, &errOut)

	if code := cli.Run([]string{"assets", "fetch", "--manifest", manifestPath, "--theme", "missing", "--dest", t.TempDir()}); code == 0 {
		t.Fatal("expected no-match failure")
	}
	if !strings.Contains(errOut.String(), "no assets matched") {
		t.Fatalf("unexpected stderr: %s", errOut.String())
	}
}
