package cmd

import (
	"net/url"
	"os"
	"strconv"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	shikonasRikishiId int
	shikonasBashoId   string
	shikonasSortOrder string
)

var shikonasCmd = &cobra.Command{
	Use:   "shikonas",
	Short: "Get shikona changes by rikishi or basho",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/shikonas"
		params := url.Values{}
		if shikonasRikishiId > 0 {
			params.Set("rikishiId", strconv.Itoa(shikonasRikishiId))
		}
		if shikonasBashoId != "" {
			params.Set("bashoId", shikonasBashoId)
		}
		if shikonasSortOrder != "" {
			params.Set("sortOrder", shikonasSortOrder)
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
	rootCmd.AddCommand(shikonasCmd)
	shikonasCmd.Flags().IntVar(&shikonasRikishiId, "rikishi-id", 0, "Filter by rikishi ID")
	shikonasCmd.Flags().StringVar(&shikonasBashoId, "basho-id", "", "Filter by basho (YYYYMM format, e.g., 202301)")
	shikonasCmd.Flags().StringVar(&shikonasSortOrder, "sort-order", "", "Sort order: asc or desc (default: desc)")
}
