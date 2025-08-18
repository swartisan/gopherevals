package main

import (
	"github.com/swartisan/gopherevals/pkg/cli"
)

var version = "1.0.0"

func main() {
	cli.Execute(version)
}
