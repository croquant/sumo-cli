package cmd

import (
	"os"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var bashoBanzukeCmd = &cobra.Command{
	Use:   "banzuke <bashoId> <division>",
	Short: "Get the banzuke (ranking) for a tournament division",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		var result any
		if err := Client.Get("/api/basho/"+args[0]+"/banzuke/"+args[1], &result); err != nil {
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
	bashoCmd.AddCommand(bashoBanzukeCmd)
}
