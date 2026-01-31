package cmd

import "github.com/spf13/cobra"

var kimariteCmd = &cobra.Command{
	Use:   "kimarite",
	Short: "Winning technique commands",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(kimariteCmd)
}
