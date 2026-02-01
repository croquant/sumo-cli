package cmd

import (
	"net/url"
	"os"
	"strconv"

	"github.com/croquant/sumo-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	listLimit        int
	listSkip         int
	listHeya         string
	listShikona      string
	listSumodbId     int
	listNskId        int
	listIntai        bool
	listMeasurements bool
	listRanks        bool
	listShikonas     bool
)

var rikishiListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all wrestlers",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		path := "/api/rikishis"
		params := url.Values{}
		if listLimit != 1000 {
			params.Set("limit", strconv.Itoa(listLimit))
		}
		if listSkip > 0 {
			params.Set("skip", strconv.Itoa(listSkip))
		}
		if listHeya != "" {
			params.Set("heya", listHeya)
		}
		if listShikona != "" {
			params.Set("shikonaEn", listShikona)
		}
		if listSumodbId > 0 {
			params.Set("sumodbId", strconv.Itoa(listSumodbId))
		}
		if listNskId > 0 {
			params.Set("nskId", strconv.Itoa(listNskId))
		}
		if listIntai {
			params.Set("intai", "true")
		}
		if listMeasurements {
			params.Set("measurements", "true")
		}
		if listRanks {
			params.Set("ranks", "true")
		}
		if listShikonas {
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
	rikishiCmd.AddCommand(rikishiListCmd)
	rikishiListCmd.Flags().IntVar(&listLimit, "limit", 1000, "Maximum number of results (max 1000)")
	rikishiListCmd.Flags().IntVar(&listSkip, "skip", 0, "Number of records to skip")
	rikishiListCmd.Flags().StringVar(&listHeya, "heya", "", "Filter by stable name")
	rikishiListCmd.Flags().StringVar(&listShikona, "shikona", "", "Search by English shikona")
	rikishiListCmd.Flags().IntVar(&listSumodbId, "sumodb-id", 0, "Search by sumoDB ID")
	rikishiListCmd.Flags().IntVar(&listNskId, "nsk-id", 0, "Search by NSK ID")
	rikishiListCmd.Flags().BoolVar(&listIntai, "intai", false, "Include retired rikishi")
	rikishiListCmd.Flags().BoolVar(&listMeasurements, "measurements", false, "Include measurement history")
	rikishiListCmd.Flags().BoolVar(&listRanks, "ranks", false, "Include rank history")
	rikishiListCmd.Flags().BoolVar(&listShikonas, "shikonas", false, "Include shikona history")
}
