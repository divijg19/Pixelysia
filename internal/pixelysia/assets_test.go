package pixelysia

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testAsset(data []byte) AssetEntry {
	sum := sha256.Sum256(data)
	return AssetEntry{
		Kind:   AssetKindBackground,
		Theme:  "forest",
		Path:   "bg.mp4",
		Type:   "video",
		SHA256: hex.EncodeToString(sum[:]),
		Size:   int64(len(data)),
		Object: "v1/test.mp4",
	}
}

func writeTestManifest(t *testing.T, manifest AssetManifest) string {
	t.Helper()
	data, err := MarshalAssetManifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "manifest.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestAssetManifestValidation(t *testing.T) {
	valid := func() AssetManifest {
		return AssetManifest{Version: 1, BaseURL: "https://example.com/media/", Assets: []AssetEntry{testAsset([]byte("asset"))}}
	}

	tests := []struct {
		name   string
		mutate func(*AssetManifest)
		want   string
	}{
		{"bad version", func(m *AssetManifest) { m.Version = 2 }, "version"},
		{"http base", func(m *AssetManifest) { m.BaseURL = "http://example.com/" }, "https is required"},
		{"bad sha", func(m *AssetManifest) { m.Assets[0].SHA256 = "abc" }, "sha256"},
		{"bad size", func(m *AssetManifest) { m.Assets[0].Size = 0 }, "size"},
		{"object traversal", func(m *AssetManifest) { m.Assets[0].Object = "../escape" }, "object"},
		{"path traversal", func(m *AssetManifest) { m.Assets[0].Path = "../bg.mp4" }, "path"},
		{"duplicate id", func(m *AssetManifest) { m.Assets = append(m.Assets, m.Assets[0]) }, "duplicate asset"},
		{"object conflict", func(m *AssetManifest) {
			other := m.Assets[0]
			other.Theme = "sword"
			other.SHA256 = strings.Repeat("a", 64)
			m.Assets = append(m.Assets, other)
		}, "conflicting checksums"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := valid()
			tt.mutate(&m)
			err := m.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestAssetManifestURL(t *testing.T) {
	entry := testAsset([]byte("asset"))
	manifest := AssetManifest{Version: 1, BaseURL: "https://example.com/media/", Assets: []AssetEntry{entry}}

	got, err := manifest.URL(entry)
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://example.com/media/v1/test.mp4"; got != want {
		t.Fatalf("URL() = %q, want %q", got, want)
	}

	manifest.BaseURL = ""
	if _, err := manifest.URL(entry); err == nil {
		t.Fatal("expected error without baseUrl")
	}
}

func TestAssetManifestSelect(t *testing.T) {
	media := testAsset([]byte("media"))
	font := AssetEntry{Kind: AssetKindFont, Path: "fonts/F.ttf", Family: "F", SHA256: strings.Repeat("b", 64), Size: 1, Object: "v1/f.ttf"}
	manifest := AssetManifest{Version: 1, Assets: []AssetEntry{media, font}}

	if got := len(manifest.Select("", "")); got != 2 {
		t.Fatalf("all: got %d entries", got)
	}
	if got := len(manifest.Select(AssetKindFont, "")); got != 1 {
		t.Fatalf("fonts: got %d entries", got)
	}
	if got := len(manifest.Select("", "forest")); got != 1 {
		t.Fatalf("theme: got %d entries", got)
	}
	if got := len(manifest.Select("", "missing")); got != 0 {
		t.Fatalf("missing theme: got %d entries", got)
	}
}

func TestAssetFetcherDownloadsAndReuses(t *testing.T) {
	data := []byte("downloaded asset bytes")
	entry := testAsset(data)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/test.mp4" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	defer server.Close()

	manifest := AssetManifest{Version: 1, BaseURL: server.URL, Assets: []AssetEntry{entry}}
	dest := t.TempDir()
	fetcher := AssetFetcher{Manifest: manifest, DestDir: dest, Client: server.Client()}

	transferred, err := fetcher.Fetch(context.Background(), entry)
	if err != nil {
		t.Fatal(err)
	}
	if !transferred {
		t.Fatal("expected first fetch to transfer")
	}
	got, err := os.ReadFile(filepath.Join(dest, entry.LocalPath()))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatal("downloaded bytes do not match")
	}

	transferred, err = fetcher.Fetch(context.Background(), entry)
	if err != nil {
		t.Fatal(err)
	}
	if transferred {
		t.Fatal("expected verified destination to be reused")
	}
}

func TestAssetFetcherRejectsBadDownload(t *testing.T) {
	data := []byte("expected")
	entry := testAsset(data)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("corrupted"))
	}))
	defer server.Close()

	manifest := AssetManifest{Version: 1, BaseURL: server.URL, Assets: []AssetEntry{entry}}
	dest := t.TempDir()
	fetcher := AssetFetcher{Manifest: manifest, DestDir: dest, Client: server.Client()}

	if _, err := fetcher.Fetch(context.Background(), entry); err == nil {
		t.Fatal("expected checksum failure")
	}
	if _, err := os.Stat(filepath.Join(dest, entry.LocalPath())); !os.IsNotExist(err) {
		t.Fatalf("expected no destination file, got %v", err)
	}
}

func TestAssetFetcherUsesLocalDirectory(t *testing.T) {
	data := []byte("local asset bytes")
	entry := testAsset(data)
	local := t.TempDir()
	localPath := filepath.Join(local, entry.LocalPath())
	if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(localPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	dest := t.TempDir()
	fetcher := AssetFetcher{
		Manifest: AssetManifest{Version: 1, Assets: []AssetEntry{entry}},
		DestDir:  dest,
		LocalDir: local,
	}
	transferred, err := fetcher.Fetch(context.Background(), entry)
	if err != nil {
		t.Fatal(err)
	}
	if !transferred {
		t.Fatal("expected local copy to transfer")
	}
	if err := VerifyAssetFile(filepath.Join(dest, entry.LocalPath()), entry); err != nil {
		t.Fatal(err)
	}
}

func TestRepositoryAssetManifest(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Skip("cannot determine repository location")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	path := filepath.Join(root, "assets", "manifest.json")
	if _, err := os.Stat(path); err != nil {
		t.Skipf("asset manifest not available at %s", path)
	}

	manifest, err := LoadAssetManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(manifest.Assets), 29; got != want {
		t.Fatalf("manifest entries = %d, want %d", got, want)
	}
	if got, want := len(manifest.Select(AssetKindBackground, "")), 23; got != want {
		t.Fatalf("background entries = %d, want %d", got, want)
	}
	if got, want := len(manifest.Select(AssetKindFont, "")), 6; got != want {
		t.Fatalf("font entries = %d, want %d", got, want)
	}
	for _, entry := range manifest.Assets {
		info, err := os.Stat(filepath.Join(root, entry.LocalPath()))
		if os.IsNotExist(err) {
			// Hosted assets are not required in the source tree.
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", entry.ID(), err)
		}
		if info.Size() != entry.Size {
			t.Fatalf("%s: size %d, want %d", entry.ID(), info.Size(), entry.Size)
		}
	}
}
