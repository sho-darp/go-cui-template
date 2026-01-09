package parser

// TODO: 引数に合わせて修正
type RunOptions struct {
	Input  string
	DryRun bool
}

type RunParser interface {
	Parse(args []string) (RunOptions, error)
}
