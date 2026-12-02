package wit

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/kjanat/go-modules/internal/witcli"
	"github.com/kjanat/go-modules/wit"
)

// Command is the default CLI subcommand.
var Command = NewCommand()

// NewCommand returns a fresh CLI subcommand.
func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "wit",
		Usage: "reverses a WIT JSON file into WIT syntax",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "world",
				Aliases:  []string{"w"},
				Value:    "",
				OnlyOnce: true,
				Config:   cli.StringConfig{TrimSpace: true},
				Usage:    "WIT world to emit, otherwise emit all worlds",
			},
			&cli.StringFlag{
				Name:     "interface",
				Aliases:  []string{"i"},
				Value:    "",
				OnlyOnce: true,
				Config:   cli.StringConfig{TrimSpace: true},
				Usage:    "WIT interface to emit, otherwise emit all interfaces",
			},
		},
		Action: action,
	}
}

func action(ctx context.Context, cmd *cli.Command) error {
	path, err := witcli.LoadPath(cmd.Args().Slice()...)
	if err != nil {
		return err
	}

	res, err := witcli.LoadWIT(ctx, path, cmd.Reader, cmd.Bool("force-wit"))
	if err != nil {
		return err
	}

	var w *wit.World
	if world := cmd.String("world"); world != "" {
		w = findWorld(res, world)
		if w == nil {
			return fmt.Errorf("world %s not found", world)
		}
	}

	var i *wit.Interface
	if face := cmd.String("interface"); face != "" {
		i = findInterface(res, face)
		if i == nil {
			return fmt.Errorf("interface %s not found", face)
		}
	}

	filter := wit.Filter(w, i)
	fmt.Print(res.WIT(filter, ""))
	return nil
}

func findWorld(r *wit.Resolve, pattern string) *wit.World {
	for _, w := range r.Worlds {
		if w.Match(pattern) {
			return w
		}
	}
	return nil
}

func findInterface(r *wit.Resolve, pattern string) *wit.Interface {
	for _, i := range r.Interfaces {
		if i.Match(pattern) {
			return i
		}
	}
	return nil
}
