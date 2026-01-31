package cmd

import "github.com/spf13/cobra"

var rikishiCmd = &cobra.Command{
	Use:   "rikishi",
	Short: "Wrestler commands",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(rikishiCmd)
}
