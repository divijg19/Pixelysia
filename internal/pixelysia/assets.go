package pixelysia

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AssetManifest describes binary assets that are hosted outside the source
// tree. The manifest itself stays in Git so URLs, checksums and attribution
// remain reviewable.
type AssetManifest struct {
	Version int          `json:"version"`
	Status  string       `json:"status,omitempty"`
	BaseURL string       `json:"baseUrl"`
	Assets  []AssetEntry `json:"assets"`
}

// AssetEntry is one hosted file. Object is relative to the manifest BaseURL.
type AssetEntry struct {
	Kind    string `json:"kind"`
	Theme   string `json:"theme,omitempty"`
	Path    string `json:"path"`
	Type    string `json:"type,omitempty"`
	Family  string `json:"family,omitempty"`
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
	Object  string `json:"object"`
	Source  string `json:"source,omitempty"`
	License string `json:"license,omitempty"`
	Notes   string `json:"notes,omitempty"`
}

const (
	AssetKindBackground = "background"
	AssetKindFont       = "font"
)

// LoadAssetManifest reads and validates a manifest file.
func LoadAssetManifest(path string) (AssetManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return AssetManifest{}, fmt.Errorf("read asset manifest %s: %w", path, err)
	}

	var manifest AssetManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return AssetManifest{}, fmt.Errorf("parse asset manifest %s: %w", path, err)
	}
	if err := manifest.Validate(); err != nil {
		return AssetManifest{}, fmt.Errorf("validate asset manifest %s: %w", path, err)
	}
	return manifest, nil
}

// Validate checks the manifest structure without requiring the assets to be
// reachable. BaseURL may be empty while the manifest is a draft.
func (m AssetManifest) Validate() error {
	if m.Version != 1 {
		return fmt.Errorf("unsupported manifest version %d", m.Version)
	}
	if m.BaseURL != "" {
		if err := validateAssetBaseURL(m.BaseURL); err != nil {
			return err
		}
	}

	seenIDs := make(map[string]bool)
	objectSHA := make(map[string]string)
	for i, entry := range m.Assets {
		if err := entry.validate(); err != nil {
			return fmt.Errorf("asset %d: %w", i, err)
		}

		id := entry.ID()
		if seenIDs[id] {
			return fmt.Errorf("duplicate asset %q", id)
		}
		seenIDs[id] = true

		if previous, ok := objectSHA[entry.Object]; ok && previous != entry.SHA256 {
			return fmt.Errorf("object %q is referenced with conflicting checksums", entry.Object)
		}
		objectSHA[entry.Object] = entry.SHA256
	}
	return nil
}

func (e AssetEntry) validate() error {
	switch e.Kind {
	case AssetKindBackground:
		if err := validateThemeName(e.Theme); err != nil {
			return fmt.Errorf("invalid theme: %w", err)
		}
		if strings.Contains(e.Path, "/") {
			return fmt.Errorf("background path %q must be a single file name", e.Path)
		}
	case AssetKindFont:
		if e.Family == "" {
			return errors.New("font asset is missing family")
		}
	default:
		return fmt.Errorf("unsupported asset kind %q", e.Kind)
	}

	if err := validateRelativeAssetPath(e.Path); err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	if err := validateRelativeAssetPath(e.Object); err != nil {
		return fmt.Errorf("invalid object: %w", err)
	}
	if len(e.SHA256) != sha256.Size*2 {
		return fmt.Errorf("invalid sha256 %q", e.SHA256)
	}
	if _, err := hex.DecodeString(e.SHA256); err != nil || strings.ToLower(e.SHA256) != e.SHA256 {
		return fmt.Errorf("invalid sha256 %q", e.SHA256)
	}
	if e.Size <= 0 {
		return fmt.Errorf("invalid size %d", e.Size)
	}
	return nil
}

func validateAssetBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid baseUrl %q: %w", raw, err)
	}
	if u.Host == "" {
		return fmt.Errorf("invalid baseUrl %q: missing host", raw)
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" {
		switch u.Hostname() {
		case "127.0.0.1", "localhost", "::1":
			return nil
		}
	}
	return fmt.Errorf("invalid baseUrl %q: https is required (http is allowed only for loopback tests)", raw)
}

func validateRelativeAssetPath(p string) error {
	if p == "" {
		return errors.New("path cannot be empty")
	}
	if strings.Contains(p, "\\") {
		return fmt.Errorf("path %q contains a backslash", p)
	}
	if filepath.IsAbs(filepath.FromSlash(p)) {
		return fmt.Errorf("path %q must be relative", p)
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(p)))
	if clean != p || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("path %q is not a clean relative path", p)
	}
	return nil
}

// ID returns the stable, human-readable identifier used in CLI output.
func (e AssetEntry) ID() string {
	if e.Kind == AssetKindFont {
		return e.Path
	}
	return e.Theme + "/" + e.Path
}

// FileName returns the base file name of the asset.
func (e AssetEntry) FileName() string {
	return filepath.Base(filepath.FromSlash(e.Path))
}

// LocalPath returns the path of the asset relative to an asset root. It
// mirrors the source-tree layout so a local directory is easy to prepare.
func (e AssetEntry) LocalPath() string {
	if e.Kind == AssetKindFont {
		return filepath.FromSlash(e.Path)
	}
	return filepath.Join("themes", filepath.FromSlash(e.Theme), filepath.FromSlash(e.Path))
}

// URL resolves the public URL of an asset.
func (m AssetManifest) URL(e AssetEntry) (string, error) {
	if m.BaseURL == "" {
		return "", errors.New("manifest baseUrl is not configured")
	}
	if err := m.Validate(); err != nil {
		return "", err
	}
	raw := strings.TrimRight(m.BaseURL, "/") + "/" + strings.TrimLeft(e.Object, "/")
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("resolve asset URL: %w", err)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", fmt.Errorf("resolved asset URL has unsupported scheme %q", u.Scheme)
	}
	return u.String(), nil
}

// Background returns the manifest entry for a theme background file.
func (m AssetManifest) Background(theme string, path string) (AssetEntry, bool) {
	for _, entry := range m.Assets {
		if entry.Kind == AssetKindBackground && entry.Theme == theme && entry.Path == path {
			return entry, true
		}
	}
	return AssetEntry{}, false
}

// Select returns assets filtered by kind (empty means all) and theme (empty
// means all). Theme filtering applies to backgrounds only.
func (m AssetManifest) Select(kind string, theme string) []AssetEntry {
	out := make([]AssetEntry, 0, len(m.Assets))
	for _, entry := range m.Assets {
		if kind != "" && entry.Kind != kind {
			continue
		}
		if theme != "" && (entry.Kind != AssetKindBackground || entry.Theme != theme) {
			continue
		}
		out = append(out, entry)
	}
	return out
}

// DefaultAssetCacheDir returns a cache directory for fetched assets. Root
// installs use the system cache; unprivileged runs use the user cache.
func DefaultAssetCacheDir() (string, error) {
	if os.Geteuid() == 0 {
		return "/var/cache/pixelysia/assets", nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("locate user cache directory: %w", err)
	}
	return filepath.Join(dir, "pixelysia", "assets"), nil
}

// DefaultAssetHTTPClient is used by the CLI for asset downloads.
func DefaultAssetHTTPClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Minute}
}

// AssetFetcher resolves assets from a local directory first, then from the
// manifest BaseURL. Downloads and copies are verified and installed
// atomically.
type AssetFetcher struct {
	Manifest AssetManifest
	Client   *http.Client
	DestDir  string
	LocalDir string
	Force    bool
}

// Fetch installs one asset and reports whether bytes were transferred. A
// verified destination file is reused unless Force is set.
func (f AssetFetcher) Fetch(ctx context.Context, entry AssetEntry) (bool, error) {
	if f.DestDir == "" {
		return false, errors.New("asset destination directory is required")
	}
	dest := filepath.Join(f.DestDir, entry.LocalPath())

	if !f.Force {
		if err := VerifyAssetFile(dest, entry); err == nil {
			return false, nil
		}
	}

	if f.LocalDir != "" {
		local := filepath.Join(f.LocalDir, entry.LocalPath())
		if info, err := os.Stat(local); err == nil && info.Mode().IsRegular() {
			if err := copyAssetVerified(local, dest, entry); err != nil {
				return false, err
			}
			return true, nil
		}
	}

	rawURL, err := f.Manifest.URL(entry)
	if err != nil {
		return false, err
	}
	client := f.Client
	if client == nil {
		client = DefaultAssetHTTPClient()
	}
	if err := downloadAssetVerified(ctx, client, rawURL, dest, entry); err != nil {
		return false, err
	}
	return true, nil
}

// VerifyAssetFile checks a file's size and SHA-256 against the manifest.
func VerifyAssetFile(path string, entry AssetEntry) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}
	if info.Size() != entry.Size {
		return fmt.Errorf("%s: size %d, want %d", path, info.Size(), entry.Size)
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if got != entry.SHA256 {
		return fmt.Errorf("%s: sha256 %s, want %s", path, got, entry.SHA256)
	}
	return nil
}

func copyAssetVerified(src string, dst string, entry AssetEntry) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	return writeAssetAtomic(dst, func(out io.Writer) error {
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(in, entry.Size+1))
		if err != nil {
			return err
		}
		if n != entry.Size {
			return fmt.Errorf("copy %s: size %d, want %d", src, n, entry.Size)
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != entry.SHA256 {
			return fmt.Errorf("copy %s: sha256 %s, want %s", src, got, entry.SHA256)
		}
		return nil
	})
}

func downloadAssetVerified(ctx context.Context, client *http.Client, rawURL string, dst string, entry AssetEntry) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: unexpected status %s", rawURL, resp.Status)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != entry.Size {
		return fmt.Errorf("download %s: content length %d, want %d", rawURL, resp.ContentLength, entry.Size)
	}

	return writeAssetAtomic(dst, func(out io.Writer) error {
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(resp.Body, entry.Size+1))
		if err != nil {
			return err
		}
		if n != entry.Size {
			return fmt.Errorf("download %s: size %d, want %d", rawURL, n, entry.Size)
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != entry.SHA256 {
			return fmt.Errorf("download %s: sha256 %s, want %s", rawURL, got, entry.SHA256)
		}
		return nil
	})
}

func writeAssetAtomic(dst string, write func(io.Writer) error) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create asset directory %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".pixelysia-asset-")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		_ = tmp.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := write(tmp); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// MarshalAssetManifest renders a manifest as stable, human-readable JSON.
func MarshalAssetManifest(m AssetManifest) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(m); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
