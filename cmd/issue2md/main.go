package main

import (
	"os"

	"github.com/zhangleimxnavi/issue2md/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
