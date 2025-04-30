package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <alias> \"<command>\"",
	Short: "Add a new command",
	Long: `Add a new command to the command store.
The command should be wrapped in quotes to preserve spaces and special characters.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		alias := args[0]
		command := args[1]
		group, _ := cmd.Flags().GetString("group")
		description, _ := cmd.Flags().GetString("desc")

		store, err := NewCommandStore()
		if err != nil {
			return err
		}

		newCmd := Command{
			Alias:       alias,
			Command:     command,
			Group:       group,
			Description: description,
		}

		if err := store.Add(newCmd); err != nil {
			return err
		}

		fmt.Printf("Command '%s' added successfully\n", alias)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringP("group", "g", "", "Group for the command")
	addCmd.Flags().StringP("desc", "d", "", "Description of the command")
} 