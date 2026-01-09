package main

import (
	"fmt"
	"os"

	"github.com/sho-darp/go-cui-template/cmd"
)

func main() {
	if err := cmd.NewRootCommand().Execute(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
