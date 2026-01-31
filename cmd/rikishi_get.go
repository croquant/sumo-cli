package cmd

import (
	"os"

	"github.com/maxime/cumo/internal/output"
	"github.com/spf13/cobra"
)

var rikishiGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a wrestler by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var result any
		if err := Client.Get("/api/rikishi/"+args[0], &result); err != nil {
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
	rikishiCmd.AddCommand(rikishiGetCmd)
}
