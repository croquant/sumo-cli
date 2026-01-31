package cmd

import (
	"os"

	"github.com/maxime/cumo/internal/output"
	"github.com/spf13/cobra"
)

var rikishiListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all wrestlers",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		var result any
		if err := Client.Get("/api/rikishis", &result); err != nil {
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
	rikishiCmd.AddCommand(rikishiListCmd)
}
