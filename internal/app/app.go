package app

import (
	"context"

	"github.com/sho-darp/go-cui-template/cmd/parser"
)

type App struct{}

func New() *App {
	return &App{}
}

func (a *App) Run(ctx context.Context, opts parser.RunOptions) error {
	// TODO: メインロジックの呼び出し
	return nil
}
