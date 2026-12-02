package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/kjanat/go-modules/cmd/wit-bindgen-go/cmd/generate"
	"github.com/kjanat/go-modules/cmd/wit-bindgen-go/cmd/wit"
	"github.com/kjanat/go-modules/internal/module"
)

func main() {
	err := newCommand().Run(context.Background(), os.Args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func newCommand() *cli.Command {
	return &cli.Command{
		Name:  "wit-bindgen-go",
		Usage: "inspect or manipulate WebAssembly Interface Types for Go",
		Commands: []*cli.Command{
			generate.NewCommand(),
			wit.NewCommand(),
			newVersionCommand(),
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "version",
				Usage:       "print the version",
				HideDefault: true,
				Local:       true,
			},
			&cli.BoolFlag{
				Name:  "force-wit",
				Usage: "force loading WIT via wasm-tools",
			},
			&cli.BoolFlag{
				Name:    "verbose",
				Aliases: []string{"v"},
				Usage:   "print verbose logging messages",
			},
			&cli.BoolFlag{
				Name:    "debug",
				Aliases: []string{"vv"},
				Usage:   "print debug logging messages",
			},
		},
		Action: action,
	}
}

func action(ctx context.Context, cmd *cli.Command) error {
	if cmd.Bool("version") {
		return printVersion(ctx, cmd)
	}
	return cli.ShowAppHelp(cmd)
}

// version is set by release builds with -ldflags "-X main.version=<version>".
var version string

func versionText() string {
	if version == "" {
		return module.Version()
	}
	return "v" + strings.TrimPrefix(version, "v")
}

func newVersionCommand() *cli.Command {
	return &cli.Command{
		Name:   "version",
		Usage:  "print the version",
		Action: printVersion,
	}
}

func printVersion(_ context.Context, cmd *cli.Command) error {
	_, err := fmt.Fprintf(cmd.Writer, "%s version %s\n", cmd.Root().Name, versionText())
	return err
}
