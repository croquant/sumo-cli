package cmd

import (
	"os"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var rikishiStatsCmd = &cobra.Command{
	Use:   "stats <id>",
	Short: "Get stats for a wrestler",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var result any
		if err := Client.Get("/api/rikishi/"+args[0]+"/stats", &result); err != nil {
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
	rikishiCmd.AddCommand(rikishiStatsCmd)
}
