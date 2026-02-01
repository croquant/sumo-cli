package cmd

import (
	"net/url"
	"os"
	"strconv"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	ranksRikishiId int
	ranksBashoId   string
	ranksSortOrder string
)

var ranksCmd = &cobra.Command{
	Use:   "ranks",
	Short: "Get rank changes by rikishi or basho",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/ranks"
		params := url.Values{}
		if ranksRikishiId > 0 {
			params.Set("rikishiId", strconv.Itoa(ranksRikishiId))
		}
		if ranksBashoId != "" {
			params.Set("bashoId", ranksBashoId)
		}
		if ranksSortOrder != "" && ranksSortOrder != "desc" {
			params.Set("sortOrder", ranksSortOrder)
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
	rootCmd.AddCommand(ranksCmd)
	ranksCmd.Flags().IntVar(&ranksRikishiId, "rikishi-id", 0, "Filter by rikishi ID")
	ranksCmd.Flags().StringVar(&ranksBashoId, "basho-id", "", "Filter by basho ID (format: yyyymm, e.g. 202301)")
	ranksCmd.Flags().StringVar(&ranksSortOrder, "sort-order", "desc", "Sort order: asc or desc (default: desc)")
}
