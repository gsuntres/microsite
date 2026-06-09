package cmd

import (
	"context"

	"github.com/urfave/cli/v3"
)

func Before(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	return ctx, nil
}
