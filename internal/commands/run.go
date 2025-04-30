package commands

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run <alias>",
	Short: "Run a stored command",
	Long:  `Run a command that was previously stored using the add command.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		alias := args[0]

		store, err := NewCommandStore()
		if err != nil {
			return err
		}

		command, err := store.Get(alias)
		if err != nil {
			return err
		}

		// Split the command into parts
		parts := strings.Fields(command.Command)
		if len(parts) == 0 {
			return fmt.Errorf("invalid command for alias '%s'", alias)
		}

		// Create the command
		cmdExec := exec.Command(parts[0], parts[1:]...)
		cmdExec.Stdin = os.Stdin
		cmdExec.Stdout = os.Stdout
		cmdExec.Stderr = os.Stderr

		// Run the command
		if err := cmdExec.Run(); err != nil {
			return fmt.Errorf("error running command: %v", err)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
} 