package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "ag",
	Short: "Smart CLI Command Manager",
	Long: `A smart CLI tool to remember, explain, and execute commands across systems.
Organized by tool groups and searchable.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Initialize the commands directory
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error getting home directory: %v\n", err)
		os.Exit(1)
	}

	agDir := filepath.Join(home, ".ag")
	if err := os.MkdirAll(agDir, 0755); err != nil {
		fmt.Printf("Error creating .ag directory: %v\n", err)
		os.Exit(1)
	}
} 