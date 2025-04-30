package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var explainCmd = &cobra.Command{
	Use:   "explain <alias>",
	Short: "Show command details",
	Long:  `Show the full command and its description for a given alias.`,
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

		fmt.Printf("Alias: %s\n", command.Alias)
		fmt.Printf("Group: %s\n", command.Group)
		fmt.Printf("Description: %s\n", command.Description)
		fmt.Printf("Command: %s\n", command.Command)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(explainCmd)
} 