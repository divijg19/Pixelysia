package pixelysia

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func (c *CLI) runAssets(args []string) int {
	if len(args) == 0 {
		c.printAssetsUsage()
		return 1
	}

	switch args[0] {
	case "list":
		return c.runAssetsList(args[1:])
	case "fetch":
		return c.runAssetsFetch(args[1:])
	case "verify":
		return c.runAssetsVerify(args[1:])
	default:
		fmt.Fprintf(c.err, "error: unknown assets command %q\n", args[0])
		c.printAssetsUsage()
		return 1
	}
}

func (c *CLI) runAssetsList(args []string) int {
	flags := flag.NewFlagSet("assets list", flag.ContinueOnError)
	flags.SetOutput(c.err)
	manifestPath := flags.String("manifest", "assets/manifest.json", "path to the asset manifest")
	dir := flags.String("dir", "", "asset root to inspect (defaults to the user cache)")
	if err := flags.Parse(args); err != nil {
		return 1
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(c.err, "error: assets list does not accept positional arguments")
		return 1
	}

	manifest, err := LoadAssetManifest(*manifestPath)
	if err != nil {
		fmt.Fprintf(c.err, "error: %v\n", err)
		return 1
	}
	root := *dir
	if root == "" {
		root, err = DefaultAssetCacheDir()
		if err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
	}

	for _, entry := range manifest.Assets {
		status := "missing"
		switch err := VerifyAssetFile(filepath.Join(root, entry.LocalPath()), entry); {
		case err == nil:
			status = "ok"
		case !os.IsNotExist(err):
			status = "corrupt"
		}
		if _, err := fmt.Fprintf(c.out, "%-10s %-42s %12d  %s\n", entry.Kind, entry.ID(), entry.Size, status); err != nil {
			return 1
		}
	}
	return 0
}

func (c *CLI) runAssetsFetch(args []string) int {
	flags := flag.NewFlagSet("assets fetch", flag.ContinueOnError)
	flags.SetOutput(c.err)
	manifestPath := flags.String("manifest", "assets/manifest.json", "path to the asset manifest")
	dest := flags.String("dest", "", "destination root (defaults to the user cache)")
	localDir := flags.String("asset-dir", "", "local asset root to copy from before downloading")
	fonts := flags.Bool("fonts", false, "fetch fonts only")
	media := flags.Bool("media", false, "fetch backgrounds only")
	theme := flags.String("theme", "", "fetch backgrounds for one theme")
	force := flags.Bool("force", false, "replace verified destination files")
	if err := flags.Parse(args); err != nil {
		return 1
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(c.err, "error: assets fetch does not accept positional arguments")
		return 1
	}

	manifest, err := LoadAssetManifest(*manifestPath)
	if err != nil {
		fmt.Fprintf(c.err, "error: %v\n", err)
		return 1
	}

	kind := ""
	if *fonts != *media {
		if *fonts {
			kind = AssetKindFont
		} else {
			kind = AssetKindBackground
		}
	}
	entries := manifest.Select(kind, *theme)
	if len(entries) == 0 {
		fmt.Fprintln(c.err, "error: no assets matched the requested filters")
		return 1
	}

	destDir := *dest
	if destDir == "" {
		destDir, err = DefaultAssetCacheDir()
		if err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
	}

	fetcher := AssetFetcher{
		Manifest: manifest,
		Client:   DefaultAssetHTTPClient(),
		DestDir:  destDir,
		LocalDir: *localDir,
		Force:    *force,
	}
	fetched := 0
	for _, entry := range entries {
		transferred, err := fetcher.Fetch(context.Background(), entry)
		if err != nil {
			fmt.Fprintf(c.err, "error: %s: %v\n", entry.ID(), err)
			return 1
		}
		status := "cached"
		if transferred {
			status = "fetched"
			fetched++
		}
		if _, err := fmt.Fprintf(c.out, "%s %s\n", status, entry.ID()); err != nil {
			return 1
		}
	}
	fmt.Fprintf(c.out, "%d asset(s), %d transferred\n", len(entries), fetched)
	return 0
}

func (c *CLI) runAssetsVerify(args []string) int {
	flags := flag.NewFlagSet("assets verify", flag.ContinueOnError)
	flags.SetOutput(c.err)
	manifestPath := flags.String("manifest", "assets/manifest.json", "path to the asset manifest")
	dir := flags.String("dir", "", "asset root to verify (defaults to the user cache)")
	if err := flags.Parse(args); err != nil {
		return 1
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(c.err, "error: assets verify does not accept positional arguments")
		return 1
	}

	manifest, err := LoadAssetManifest(*manifestPath)
	if err != nil {
		fmt.Fprintf(c.err, "error: %v\n", err)
		return 1
	}
	root := *dir
	if root == "" {
		root, err = DefaultAssetCacheDir()
		if err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
	}

	failures := 0
	for _, entry := range manifest.Assets {
		if err := VerifyAssetFile(filepath.Join(root, entry.LocalPath()), entry); err != nil {
			failures++
			fmt.Fprintf(c.err, "[FAIL] %s: %v\n", entry.ID(), err)
			continue
		}
		fmt.Fprintf(c.out, "[OK] %s\n", entry.ID())
	}
	if failures > 0 {
		fmt.Fprintf(c.err, "%d asset(s) failed verification\n", failures)
		return 1
	}
	return 0
}

func (c *CLI) printAssetsUsage() {
	_, _ = fmt.Fprintln(c.out, "Usage:")
	_, _ = fmt.Fprintln(c.out, "  pixelysia assets list [--manifest FILE] [--dir DIR]")
	_, _ = fmt.Fprintln(c.out, "  pixelysia assets fetch [--manifest FILE] [--dest DIR] [--asset-dir DIR] [--fonts] [--media] [--theme ID] [--force]")
	_, _ = fmt.Fprintln(c.out, "  pixelysia assets verify [--manifest FILE] [--dir DIR]")
}
