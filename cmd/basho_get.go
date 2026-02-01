package cmd

import (
	"os"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var bashoGetCmd = &cobra.Command{
	Use:   "get <bashoId>",
	Short: "Get a tournament by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var result any
		if err := Client.Get("/api/basho/"+args[0], &result); err != nil {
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
	bashoCmd.AddCommand(bashoGetCmd)
}
