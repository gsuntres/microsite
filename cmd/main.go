package cmd

import (
	"os"
	"log"
	"context"

	"github.com/urfave/cli/v3"
)

type App struct {
	Cmd *cli.Command
}

func NewApp() *App {
	cmd := &cli.Command{
		Name: "microsite",
		Usage: "Run microsite",
		Flags: globalFlags,
		Before: Before,
	}

	commands := make([]*cli.Command, 0, 0)
	commands = append(commands, serverCommand)

	cmd.Commands = commands

	return &App{
		Cmd: cmd,
	}
}

func (a *App) Run() {
	log.Printf("Run with %v", os.Args)

	rootContext := context.Background()

	if err := a.Cmd.Run(rootContext, os.Args); err != nil {
		log.Fatal(err)
	}

	log.Println("Done!")
}