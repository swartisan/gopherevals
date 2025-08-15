package main

import (
	"os"

	"github.com/swartisan/gopherevals/pkg/cli"
)

var version = "1.0.0"

func main() {
	app := cli.NewApp(version)

	if err := app.Run(os.Args); err != nil {
		os.Exit(1)
	}
}
