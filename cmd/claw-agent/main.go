package main

import (
	"fmt"
	"os"

	"github.com/go-go-golems/claw-agent-runtime/internal/commands"
)

func main() {
	root, err := commands.NewRootCommand()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
