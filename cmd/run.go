package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/sho-darp/go-cui-template/cmd/parser"
	"github.com/sho-darp/go-cui-template/internal/app"
)

func run(args []string, p parser.RunParser) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	opts, err := p.Parse(args)
	if err != nil {
		return err
	}

	return app.New().Run(ctx, opts)
}
