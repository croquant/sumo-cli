package cmd

import (
	"net/url"
	"os"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var matchesBashoId string

var rikishiMatchesCmd = &cobra.Command{
	Use:   "matches <id>",
	Short: "Get matches for a wrestler",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/rikishi/" + args[0] + "/matches"
		params := url.Values{}
		if matchesBashoId != "" {
			params.Set("bashoId", matchesBashoId)
		}
		if len(params) > 0 {
			path += "?" + params.Encode()
		}

		var result any
		if err := Client.Get(path, &result); err != nil {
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
	rikishiCmd.AddCommand(rikishiMatchesCmd)
	rikishiMatchesCmd.Flags().StringVar(&matchesBashoId, "basho-id", "", "Filter by basho (YYYYMM format, e.g., 202303)")
}
