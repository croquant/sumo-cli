package cmd

import (
	"net/url"
	"os"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var headToHeadBashoId string

var rikishiHeadToHeadCmd = &cobra.Command{
	Use:   "head-to-head <id> <opponentId>",
	Short: "Get head-to-head record between two wrestlers",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/rikishi/" + args[0] + "/matches/" + args[1]
		params := url.Values{}
		if headToHeadBashoId != "" {
			params.Set("bashoId", headToHeadBashoId)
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
	rikishiCmd.AddCommand(rikishiHeadToHeadCmd)
	rikishiHeadToHeadCmd.Flags().StringVar(&headToHeadBashoId, "basho-id", "", "Filter by basho (YYYYMM format, e.g., 202303)")
}
