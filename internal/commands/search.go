package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <term>",
	Short: "Search for commands",
	Long:  `Search for commands by alias, command text, or description.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		term := args[0]

		store, err := NewCommandStore()
		if err != nil {
			return err
		}

		results := store.Search(term)
		if len(results) == 0 {
			fmt.Printf("No commands found matching '%s'\n", term)
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ALIAS\tGROUP\tDESCRIPTION\tCOMMAND")
		fmt.Fprintln(w, "-----\t-----\t-----------\t-------")

		for _, cmd := range results {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", cmd.Alias, cmd.Group, cmd.Description, cmd.Command)
		}

		w.Flush()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
} 