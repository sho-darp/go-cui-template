package cmd

import (
	"errors"

	"github.com/sho-darp/go-cui-template/cmd/parser"
)

type RootCommand struct {
	runParser parser.RunParser
}

func NewRootCommand() *RootCommand {
	return &RootCommand{
		runParser: parser.NewFlagRunParser(),
	}
}

func (c *RootCommand) Execute(args []string) error {
	if len(args) == 0 {
		return errors.New("no command specified")
	}

	// TODO: 引数に合わせて修正
	switch args[0] {
	case "run":
		return run(args[1:], c.runParser)
	case "version":
		println("v0.1.0")
		return nil
	default:
		return errors.New("unknown command: " + args[0])
	}
}
