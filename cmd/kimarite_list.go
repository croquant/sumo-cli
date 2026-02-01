package cmd

import (
	"net/url"
	"os"
	"strconv"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	kimariteListSortField string
	kimariteListSortOrder string
	kimariteListLimit     int
	kimariteListSkip      int
)

var kimariteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all winning techniques with usage statistics",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/kimarite"
		params := url.Values{}
		if kimariteListSortField != "" {
			params.Set("sortField", kimariteListSortField)
		}
		if kimariteListSortOrder != "" {
			params.Set("sortOrder", kimariteListSortOrder)
		}
		if kimariteListLimit > 0 {
			params.Set("limit", strconv.Itoa(kimariteListLimit))
		}
		if kimariteListSkip > 0 {
			params.Set("skip", strconv.Itoa(kimariteListSkip))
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
	kimariteCmd.AddCommand(kimariteListCmd)
	kimariteListCmd.Flags().StringVar(&kimariteListSortField, "sort-field", "", "Field to sort by")
	kimariteListCmd.Flags().StringVar(&kimariteListSortOrder, "sort-order", "", "Sort order: asc or desc (default: asc)")
	kimariteListCmd.Flags().IntVar(&kimariteListLimit, "limit", 0, "Limit the number of results")
	kimariteListCmd.Flags().IntVar(&kimariteListSkip, "skip", 0, "Number of records to skip")
}
