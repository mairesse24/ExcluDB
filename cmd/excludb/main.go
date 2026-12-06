package main

import (
	"fmt"
	"os"

	"github.com/mairesse24/ExcluDB/internal/cli"
	"github.com/mairesse24/ExcluDB/internal/engine"
)

func main() {
	if err := cli.Run(os.Stdin, os.Stdout, engine.New(nil)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
