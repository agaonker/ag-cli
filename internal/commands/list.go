package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all commands",
	Long:  `List all stored commands, optionally filtered by group.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		group, _ := cmd.Flags().GetString("group")

		store, err := NewCommandStore()
		if err != nil {
			return err
		}

		commands := store.List(group)
		if len(commands) == 0 {
			if group != "" {
				fmt.Printf("No commands found in group '%s'\n", group)
			} else {
				fmt.Println("No commands found")
			}
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ALIAS\tGROUP\tDESCRIPTION")
		fmt.Fprintln(w, "-----\t-----\t-----------")

		for _, cmd := range commands {
			fmt.Fprintf(w, "%s\t%s\t%s\n", cmd.Alias, cmd.Group, cmd.Description)
		}

		w.Flush()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().StringP("group", "g", "", "Filter commands by group")
} 