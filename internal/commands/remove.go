package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove <alias>",
	Short: "Remove a stored command",
	Long:  `Remove a command from the command store by its alias.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		alias := args[0]

		store, err := NewCommandStore()
		if err != nil {
			return err
		}

		if err := store.Remove(alias); err != nil {
			return err
		}

		fmt.Printf("Command '%s' removed successfully\n", alias)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
} 