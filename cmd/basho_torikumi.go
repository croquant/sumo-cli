package cmd

import (
	"os"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var bashoTorikumiCmd = &cobra.Command{
	Use:   "torikumi <bashoId> <division> <day>",
	Short: "Get the torikumi (match schedule) for a tournament day",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		var result any
		if err := Client.Get("/api/basho/"+args[0]+"/torikumi/"+args[1]+"/"+args[2], &result); err != nil {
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
	bashoCmd.AddCommand(bashoTorikumiCmd)
}
