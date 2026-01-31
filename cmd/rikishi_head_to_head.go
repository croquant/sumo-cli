package cmd

import (
	"os"

	"github.com/maxime/cumo/internal/output"
	"github.com/spf13/cobra"
)

var rikishiHeadToHeadCmd = &cobra.Command{
	Use:   "head-to-head <id> <opponentId>",
	Short: "Get head-to-head record between two wrestlers",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		var result any
		if err := Client.Get("/api/rikishi/"+args[0]+"/matches/"+args[1], &result); err != nil {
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
	rikishiCmd.AddCommand(rikishiHeadToHeadCmd)
}
