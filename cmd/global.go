package cmd

import (
	"github.com/urfave/cli/v3"

	"github.com/gsuntres/microsite/internal"
)

var globalFlags []cli.Flag

var cfile string

func init() {
	globalFlags = []cli.Flag{
		&cli.StringFlag{
			Name: "config",
			Aliases: []string{"c"},
			Value: "config.yaml",
			Usage: "Configuration file",
			Destination: &cfile,
		},
		&cli.StringFlag{
			Name: "app-mode",
			Aliases: []string{"m"},
			Value: "devel",
			Usage: "App mode: release, devel, test",
			Destination: &internal.AppConfig.AppMode,
		},
	}
}