package cmd

import (
	"net/url"
	"os"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	getMeasurements bool
	getRanks        bool
	getShikonas     bool
)

var rikishiGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a wrestler by ID",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/rikishi/" + args[0]
		params := url.Values{}
		if getMeasurements {
			params.Set("measurements", "true")
		}
		if getRanks {
			params.Set("ranks", "true")
		}
		if getShikonas {
			params.Set("shikonas", "true")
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
	rikishiCmd.AddCommand(rikishiGetCmd)
	rikishiGetCmd.Flags().BoolVar(&getMeasurements, "measurements", false, "Include measurement history")
	rikishiGetCmd.Flags().BoolVar(&getRanks, "ranks", false, "Include rank history")
	rikishiGetCmd.Flags().BoolVar(&getShikonas, "shikonas", false, "Include shikona history")
}
