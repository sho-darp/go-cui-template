package parser

import "flag"

type FlagRunParser struct{}

func NewFlagRunParser() RunParser {
	return &FlagRunParser{}
}

func (p *FlagRunParser) Parse(args []string) (RunOptions, error) {
	var opts RunOptions

	// TODO: 引数に合わせて修正
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.StringVar(&opts.Input, "input", "", "input file")
	fs.BoolVar(&opts.DryRun, "dry-run", false, "dry run")

	err := fs.Parse(args)
	return opts, err
}
