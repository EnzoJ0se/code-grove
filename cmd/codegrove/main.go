package main

import (
	"fmt"
	"os"

	"github.com/enzojose/code-grove/internal/app"
)

func main() {
	if err := app.NewRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
