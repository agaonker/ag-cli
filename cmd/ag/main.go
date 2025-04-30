package main

import (
	"os"

	"github.com/agaonker/ag-cli/internal/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		os.Exit(1)
	}
} 