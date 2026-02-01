package cmd

import (
	"net/url"
	"os"
	"strconv"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	measurementsRikishiId int
	measurementsBashoId   string
	measurementsSortOrder string
)

var measurementsCmd = &cobra.Command{
	Use:   "measurements",
	Short: "Get measurement changes by rikishi or basho",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/measurements"
		params := url.Values{}
		if measurementsRikishiId > 0 {
			params.Set("rikishiId", strconv.Itoa(measurementsRikishiId))
		}
		if measurementsBashoId != "" {
			params.Set("bashoId", measurementsBashoId)
		}
		if measurementsSortOrder != "" && measurementsSortOrder != "desc" {
			params.Set("sortOrder", measurementsSortOrder)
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
	rootCmd.AddCommand(measurementsCmd)
	measurementsCmd.Flags().IntVar(&measurementsRikishiId, "rikishi-id", 0, "Filter by rikishi ID")
	measurementsCmd.Flags().StringVar(&measurementsBashoId, "basho-id", "", "Filter by basho ID (format: yyyymm, e.g. 202301)")
	measurementsCmd.Flags().StringVar(&measurementsSortOrder, "sort-order", "desc", "Sort order: asc or desc (default: desc)")
}
