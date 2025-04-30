package main

import (
	"os"

	"github.com/ashish/go-cli-meta/internal/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		os.Exit(1)
	}
} 