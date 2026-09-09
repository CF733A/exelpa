package main

import (
	"fmt"
	"os"

	"exelpa-v2/internal/cli"
)

func main() {
	root, cleanup := cli.NewRootCmd()
	defer cleanup()

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
