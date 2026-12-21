package pixelysia

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
)

type CLI struct {
	out io.Writer
	err io.Writer
}

func NewCLI(out io.Writer, err io.Writer) *CLI {
	return &CLI{out: out, err: err}
}

func (c *CLI) Run(args []string) int {
	applyRuntimeEnvOverrides()

	if len(args) == 0 {
		c.printUsage()
		return 1
	}

	switch args[0] {
	case "install":
		installFlags := flag.NewFlagSet("install", flag.ContinueOnError)
		installFlags.SetOutput(c.err)
		withAssets := installFlags.Bool("with-assets", false, "fetch and install fonts and background media")
		assetDir := installFlags.String("asset-dir", "", "local asset root to copy from instead of downloading")
		if err := installFlags.Parse(args[1:]); err != nil {
			return 1
		}
		if installFlags.NArg() != 0 {
			fmt.Fprintln(c.err, "error: install does not accept positional arguments")
			c.printUsage()
			return 1
		}
		opts := InstallOptions{WithAssets: *withAssets || *assetDir != "", AssetDir: *assetDir}
		if err := Install(opts, c.out); err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
		return 0

	case "set":
		setFlags := flag.NewFlagSet("set", flag.ContinueOnError)
		setFlags.SetOutput(c.err)
		random := setFlags.Bool("random", false, "clear the pinned theme")
		if err := setFlags.Parse(args[1:]); err != nil {
			return 1
		}

		if *random {
			if setFlags.NArg() != 0 {
				fmt.Fprintln(c.err, "error: set --random does not accept a theme name")
				c.printUsage()
				return 1
			}
			if err := PinTheme(""); err != nil {
				fmt.Fprintf(c.err, "error: %v\n", err)
				return 1
			}
			fmt.Fprintln(c.out, "Theme selection cleared; the dispatcher will choose randomly")
			return 0
		}

		if setFlags.NArg() != 1 {
			fmt.Fprintln(c.err, "error: set requires exactly one theme name or --random")
			c.printUsage()
			return 1
		}

		theme := setFlags.Arg(0)
		if err := PinTheme(theme); err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(c.out, "Theme set to %s\n", theme)
		return 0

	case "list":
		if len(args) != 1 {
			fmt.Fprintln(c.err, "error: list does not accept arguments")
			c.printUsage()
			return 1
		}

		if err := ListThemes(c.out); err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
		return 0

	case "current":
		if len(args) != 1 {
			fmt.Fprintln(c.err, "error: current does not accept arguments")
			c.printUsage()
			return 1
		}

		theme, err := CurrentSelection()
		if err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
		fmt.Fprintln(c.out, theme)
		return 0

	case "remove":
		if len(args) != 2 {
			fmt.Fprintln(c.err, "error: remove requires exactly one theme name")
			c.printUsage()
			return 1
		}

		if err := RemoveTheme(args[1], c.out); err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(c.out, "Removed theme %s\n", args[1])
		return 0

	case "doctor":
		if len(args) != 1 {
			fmt.Fprintln(c.err, "error: doctor does not accept arguments")
			c.printUsage()
			return 1
		}

		if err := RunDoctor(c.out); err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
		return 0

	case "validate":
		validateFlags := flag.NewFlagSet("validate", flag.ContinueOnError)
		validateFlags.SetOutput(c.err)

		source := validateFlags.String("source", "", "validate the theme source tree at DIR")

		if err := validateFlags.Parse(args[1:]); err != nil {
			c.printValidateUsage()
			return 1
		}

		if validateFlags.NArg() != 0 {
			fmt.Fprintln(c.err, "error: validate does not accept positional arguments")
			c.printValidateUsage()
			return 1
		}

		srcRoot := *source
		if srcRoot == "" {
			detected, err := detectSourceRoot()
			if err != nil {
				fmt.Fprintf(c.err, "error: %v\n", err)
				return 1
			}
			srcRoot = detected
		} else if abs, err := filepath.Abs(srcRoot); err == nil {
			srcRoot = abs
		}

		if err := ValidateSource(srcRoot, c.out); err != nil {
			fmt.Fprintf(c.err, "error: %v\n", err)
			return 1
		}
		return 0

	case "assets":
		return c.runAssets(args[1:])

	case "version":
		if len(args) != 1 {
			fmt.Fprintln(c.err, "error: version does not accept arguments")
			c.printUsage()
			return 1
		}

		fmt.Fprintln(c.out, Version())
		return 0

	case "help", "-h", "--help":
		c.printUsage()
		return 0

	default:
		fmt.Fprintf(c.err, "error: unknown command %q\n", args[0])
		c.printUsage()
		return 1
	}
}

func (c *CLI) printUsage() {
	_, _ = fmt.Fprintln(c.out, "Usage:")
	_, _ = fmt.Fprintln(c.out, "  pixelysia install [--with-assets] [--asset-dir <dir>]")
	_, _ = fmt.Fprintln(c.out, "  pixelysia set [--random | <theme>]")
	_, _ = fmt.Fprintln(c.out, "  pixelysia list")
	_, _ = fmt.Fprintln(c.out, "  pixelysia current")
	_, _ = fmt.Fprintln(c.out, "  pixelysia remove <theme>")
	_, _ = fmt.Fprintln(c.out, "  pixelysia doctor")
	_, _ = fmt.Fprintln(c.out, "  pixelysia validate [--source <dir>]")
	_, _ = fmt.Fprintln(c.out, "  pixelysia assets <list|fetch|verify> [options]")
	_, _ = fmt.Fprintln(c.out, "  pixelysia version")
}

func (c *CLI) printValidateUsage() {
	_, _ = fmt.Fprintln(c.out, "Usage: pixelysia validate [--source <dir>]")
}
