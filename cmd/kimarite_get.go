package cmd

import (
	"os"

	"github.com/maxime/cumo/internal/output"
	"github.com/spf13/cobra"
)

var kimariteGetCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Get a winning technique by name",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var result any
		if err := Client.Get("/api/kimarite/"+args[0], &result); err != nil {
			if IsPretty() {
				output.PrintErrorPretty(err)
			} else {
				output.PrintError(err)
			}
			os.Exit(1)
		}
		if IsPretty() {
			output.PrintPretty(result)
		} else {
			output.Print(result)
		}
	},
}

func init() {
	kimariteCmd.AddCommand(kimariteGetCmd)
}
