package cmd

import (
	"net/url"
	"os"
	"strconv"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	kimariteGetSortOrder string
	kimariteGetLimit     int
	kimariteGetSkip      int
)

var kimariteGetCmd = &cobra.Command{
	Use:   "get <name>",
	Short: "Get matches where the specified kimarite was used",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/kimarite/" + args[0]
		params := url.Values{}
		if kimariteGetSortOrder != "" {
			params.Set("sortOrder", kimariteGetSortOrder)
		}
		if kimariteGetLimit > 0 {
			params.Set("limit", strconv.Itoa(kimariteGetLimit))
		}
		if kimariteGetSkip > 0 {
			params.Set("skip", strconv.Itoa(kimariteGetSkip))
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
	kimariteCmd.AddCommand(kimariteGetCmd)
	kimariteGetCmd.Flags().StringVar(&kimariteGetSortOrder, "sort-order", "", "Sort order: asc or desc (default: asc)")
	kimariteGetCmd.Flags().IntVar(&kimariteGetLimit, "limit", 0, "Limit the number of results (max 1000)")
	kimariteGetCmd.Flags().IntVar(&kimariteGetSkip, "skip", 0, "Number of records to skip")
}
