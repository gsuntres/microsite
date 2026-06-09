package cmd

import (
	"log"
	"context"

	"github.com/urfave/cli/v3"
	"github.com/urfave/cli-altsrc/v3"
  yaml "github.com/urfave/cli-altsrc/v3/yaml"

	"github.com/gsuntres/microsite/internal"
	"github.com/gsuntres/microsite/server"
)

var serverCommand *cli.Command

func init() {
	serverCommand = &cli.Command{
		Name: "server",
		Usage: "Spin up the server",
		Action: serverMain,
		Flags: serverFlags,
	}
}

var serverFlags = []cli.Flag{
	&cli.StringFlag{
		Name: "server-addr",
		Usage: "Address to listen on (HOST:PORT)",
		Value: ":4000",
		Destination: &internal.AppConfig.ServerAddr,
		Sources: cli.NewValueSourceChain(
			cli.EnvVar("SERVER_ADDR"),
			yaml.YAML("server.addr", altsrc.NewStringPtrSourcer(&cfile)),
		),
	},
}

func serverMain(ctx context.Context, c *cli.Command) error {
	log.Println("Start server...")

	server.Start()

	return nil
}
