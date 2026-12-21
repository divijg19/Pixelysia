package pixelysia

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	fullThemeName = "pixelysia"
	sourceDirEnv  = "PIXELYSIA_SOURCE_DIR"
)

var (
	sddmThemesDir = "/usr/share/sddm/themes"
	fontDir       = "/usr/share/fonts/pixelysia"
)

type InstallOptions struct {
	WithAssets bool
	AssetDir   string
}

func Install(opts InstallOptions, out io.Writer) error {
	srcRoot, err := detectSourceRoot()
	if err != nil {
		return err
	}

	manifest, err := LoadAssetManifest(filepath.Join(srcRoot, "assets", "manifest.json"))
	if err != nil {
		return err
	}

	// Discover and validate the complete theme set before touching the
	// system so that a broken source tree cannot leave a partially
	// completed installation behind.
	themeNames, err := discoverSourceThemes(srcRoot)
	if err != nil {
		return err
	}
	for _, name := range themeNames {
		src := filepath.Join(srcRoot, "themes", filepath.FromSlash(name))
		if err := validateThemeSource(src); err != nil {
			return fmt.Errorf("validate source theme %q: %w", name, err)
		}
	}

	cacheDir, err := DefaultAssetCacheDir()
	if err != nil {
		return err
	}

	if opts.WithAssets {
		fetcher := AssetFetcher{
			Manifest: manifest,
			Client:   DefaultAssetHTTPClient(),
			DestDir:  cacheDir,
			LocalDir: opts.AssetDir,
		}
		for _, entry := range manifest.Assets {
			if _, err := fetcher.Fetch(context.Background(), entry); err != nil {
				return fmt.Errorf("fetch asset %s: %w", entry.ID(), err)
			}
		}

		if _, err := fmt.Fprintln(out, "Installing fonts..."); err != nil {
			return err
		}
		if err := installFonts(cacheDir, manifest); err != nil {
			return err
		}
	}

	if err := os.MkdirAll(sddmThemesDir, 0o755); err != nil {
		return fmt.Errorf("create themes directory: %w", err)
	}

	if _, err := fmt.Fprintf(out, "Installing theme: %s\n", fullThemeName); err != nil {
		return err
	}
	return installFullTheme(srcRoot, manifest, cacheDir, opts.WithAssets)
}

func installFonts(assetRoot string, manifest AssetManifest) error {
	fonts := manifest.Select(AssetKindFont, "")
	if len(fonts) == 0 {
		return nil
	}

	tmpDir, err := os.MkdirTemp("", ".pixelysia-fonts-")
	if err != nil {
		return fmt.Errorf("create temp fonts directory: %w", err)
	}
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	if err := os.Chmod(tmpDir, 0o755); err != nil {
		return fmt.Errorf("set temp fonts permissions: %w", err)
	}
	if err := os.Chown(tmpDir, requiredUID, requiredGID); err != nil {
		return fmt.Errorf("set temp fonts ownership: %w", err)
	}

	for _, entry := range fonts {
		src := filepath.Join(assetRoot, entry.LocalPath())
		if err := VerifyAssetFile(src, entry); err != nil {
			return fmt.Errorf("verify font %s: %w", entry.ID(), err)
		}
		dst := filepath.Join(tmpDir, entry.FileName())
		if err := copyFile(src, dst, 0o644); err != nil {
			return err
		}
		if err := os.Chown(dst, requiredUID, requiredGID); err != nil {
			return fmt.Errorf("set font ownership %s: %w", dst, err)
		}
	}

	if err := replaceDirAtomic(tmpDir, fontDir); err != nil {
		return err
	}
	cleanupTmp = false

	cmd := commandRunner("fc-cache", "-f")
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rebuild font cache failed; ensure fc-cache is installed and rerun with sudo: %w", err)
	}

	return nil
}

func installFullTheme(srcRoot string, manifest AssetManifest, cacheDir string, withAssets bool) error {
	previousSelection, _ := ReadSelection(SelectionPath())
	installedBundle := filepath.Join(sddmThemesDir, fullThemeName)

	tmpDir, err := os.MkdirTemp("", ".pixelysia-theme-")
	if err != nil {
		return fmt.Errorf("create temp theme directory: %w", err)
	}
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	mainQML := filepath.Join(srcRoot, "Main.qml")
	if err := ensureRegularFile(mainQML); err != nil {
		return fmt.Errorf("validate dispatcher Main.qml: %w", err)
	}
	if err := copyFile(mainQML, filepath.Join(tmpDir, "Main.qml"), 0o644); err != nil {
		return err
	}

	metadata := filepath.Join(srcRoot, "metadata.desktop")
	if _, err := os.Stat(metadata); err == nil {
		if err := copyFile(metadata, filepath.Join(tmpDir, "metadata.desktop"), 0o644); err != nil {
			return err
		}
	}

	selection := filepath.Join(srcRoot, selectionFile)
	if err := ensureRegularFile(selection); err != nil {
		return fmt.Errorf("validate dispatcher %s: %w", selectionFile, err)
	}
	if err := copyFile(selection, filepath.Join(tmpDir, selectionFile), 0o644); err != nil {
		return err
	}

	// All source themes were discovered and validated by Install before
	// this function was reached.
	if err := copyDir(filepath.Join(srcRoot, "themes"), filepath.Join(tmpDir, "themes")); err != nil {
		return err
	}
	if err := copyDir(filepath.Join(srcRoot, "ui"), filepath.Join(tmpDir, "ui")); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(srcRoot, "assets", "manifest.json"), filepath.Join(tmpDir, "assets", "manifest.json"), 0o644); err != nil {
		return err
	}

	// Install media from the verified cache, or carry existing media across
	// a code-only reinstall. Missing media is a supported fallback state.
	for _, entry := range manifest.Select(AssetKindBackground, "") {
		dst := filepath.Join(tmpDir, "themes", filepath.FromSlash(entry.Theme), entry.Path)
		if withAssets {
			src := filepath.Join(cacheDir, entry.LocalPath())
			if err := VerifyAssetFile(src, entry); err != nil {
				return fmt.Errorf("verify media %s: %w", entry.ID(), err)
			}
			if err := copyFile(src, dst, 0o644); err != nil {
				return err
			}
			continue
		}

		existing := filepath.Join(installedBundle, "themes", filepath.FromSlash(entry.Theme), entry.Path)
		if info, err := os.Stat(existing); err == nil && info.Mode().IsRegular() {
			if err := copyFile(existing, dst, 0o644); err != nil {
				return err
			}
		}
	}

	// Preserve a valid pin across reinstalls; a stale pin is dropped.
	if previousSelection != "" {
		pinnedMain := filepath.Join(tmpDir, "themes", filepath.FromSlash(previousSelection), "Main.qml")
		if err := ensureRegularFile(pinnedMain); err == nil {
			if err := WriteSelection(filepath.Join(tmpDir, selectionFile), previousSelection); err != nil {
				return err
			}
		}
	}

	if err := setOwnershipAndModeRecursive(tmpDir, requiredUID, requiredGID, 0o644, 0o755); err != nil {
		return err
	}

	dst := filepath.Join(sddmThemesDir, fullThemeName)
	if err := replaceDirAtomic(tmpDir, dst); err != nil {
		return err
	}
	cleanupTmp = false
	return nil
}

// ListThemes prints the internal themes of the installed bundle, sorted
// lexically. The pinned theme is marked with '*'.
func ListThemes(out io.Writer) error {
	if err := ensureDirectory(filepath.Join(sddmThemesDir, fullThemeName)); err != nil {
		return errors.New("pixelysia bundle is not installed")
	}

	pinned, err := ReadSelection(SelectionPath())
	if err != nil {
		return err
	}
	names, err := collectBundleThemes()
	if err != nil {
		return fmt.Errorf("read installed themes: %w", err)
	}

	for _, name := range names {
		prefix := "  "
		if name == pinned {
			prefix = "* "
		}
		if _, err := fmt.Fprintf(out, "%s%s\n", prefix, name); err != nil {
			return err
		}
	}
	return nil
}

func collectBundleThemes() ([]string, error) {
	root := filepath.Join(sddmThemesDir, fullThemeName, "themes")
	names := make([]string, 0)
	err := walkThemeTree(root, func(id string, _ string, hasMain bool, _ bool) error {
		if !hasMain {
			return fmt.Errorf("malformed theme directory %q: missing required Main.qml", id)
		}
		names = append(names, id)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	return names, nil
}

// RemoveTheme deletes an installed theme. Removal is explicit and remains
// allowed even for the currently selected SDDM theme; the caller is warned
// through out when that is the case so the resulting dangling selection is
// never a surprise. The subsequent doctor run will report it.
func RemoveTheme(name string, out io.Writer) error {
	if err := validateThemeName(name); err != nil {
		return err
	}

	path, err := themePath(name)
	if err != nil {
		return err
	}

	if err := ensureDirectory(path); err != nil {
		return fmt.Errorf("theme %q is not installed", name)
	}

	if b, readErr := os.ReadFile(sddmConfigPath); readErr == nil {
		if current, ok := parseCurrentTheme(b); ok && current == name {
			fmt.Fprintf(out, "Warning: %s is currently selected by SDDM and will be removed.\n", name)
		}
	}

	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove theme %q: %w", name, err)
	}
	return nil
}

// discoverSourceThemes returns the identifiers of every installable theme
// below srcRoot/themes using the canonical classifier in theme.go.
func discoverSourceThemes(srcRoot string) ([]string, error) {
	themes, err := collectSourceThemes(srcRoot)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(themes))
	for _, t := range themes {
		names = append(names, t.ID)
	}
	return names, nil
}

func detectSourceRoot() (string, error) {
	if env := strings.TrimSpace(os.Getenv(sourceDirEnv)); env != "" {
		abs, err := filepath.Abs(env)
		if err != nil {
			return "", fmt.Errorf("resolve %s: %w", sourceDirEnv, err)
		}
		if err := validateSourceRoot(abs); err != nil {
			return "", fmt.Errorf("invalid %s=%q: %w", sourceDirEnv, env, err)
		}
		return abs, nil
	}

	candidates := make([]string, 0, 2)

	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, cwd)
	}

	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates, exeDir, filepath.Clean(filepath.Join(exeDir, "..")))
	}

	// The installed bundle is a valid source tree, which lets a later
	// `install --with-assets` hydrate an existing installation.
	candidates = append(candidates, filepath.Join(sddmThemesDir, fullThemeName))

	seen := make(map[string]struct{})
	for _, c := range candidates {
		if c == "" {
			continue
		}
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if _, ok := seen[abs]; ok {
			continue
		}
		seen[abs] = struct{}{}

		if err := validateSourceRoot(abs); err != nil {
			continue
		}
		return abs, nil
	}

	return "", errors.New("unable to locate Pixelysia source directory; run from the repository root or set PIXELYSIA_SOURCE_DIR to a directory containing Main.qml, Selection.qml, themes/, ui/, and assets/manifest.json")
}

func validateSourceRoot(root string) error {
	if err := ensureRegularFile(filepath.Join(root, "Main.qml")); err != nil {
		return fmt.Errorf("missing dispatcher Main.qml: %w", err)
	}
	if err := ensureRegularFile(filepath.Join(root, selectionFile)); err != nil {
		return fmt.Errorf("missing dispatcher %s: %w", selectionFile, err)
	}
	if err := ensureDirectory(filepath.Join(root, "themes")); err != nil {
		return fmt.Errorf("missing themes directory: %w", err)
	}
	if err := ensureDirectory(filepath.Join(root, "ui")); err != nil {
		return fmt.Errorf("missing shared ui directory: %w", err)
	}
	if err := ensureRegularFile(filepath.Join(root, "assets", "manifest.json")); err != nil {
		return fmt.Errorf("missing asset manifest: %w", err)
	}
	return nil
}

func validateThemeSource(themeDir string) error {
	if err := ensureDirectory(themeDir); err != nil {
		return err
	}
	if err := ensureRegularFile(filepath.Join(themeDir, "Main.qml")); err != nil {
		return fmt.Errorf("missing required Main.qml: %w", err)
	}
	return nil
}
