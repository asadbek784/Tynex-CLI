package main

import (
	"fmt"
	"os"

	"github.com/asadbek784/Tynex-CLI/internal/cli"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	app := cli.NewApp()
	return app.Run(os.Args)
}
