package cmd

import "github.com/spf13/cobra"

var bashoCmd = &cobra.Command{
	Use:   "basho",
	Short: "Tournament commands",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(bashoCmd)
}
