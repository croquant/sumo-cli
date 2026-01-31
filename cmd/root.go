package cmd

import (
	"os"
	"time"

	"github.com/maxime/cumo/internal/api"
	"github.com/spf13/cobra"
)

var (
	baseURL string
	timeout time.Duration
	pretty  bool

	// Client is the global API client, initialized by the root command.
	Client *api.Client
)

var rootCmd = &cobra.Command{
	Use:   "cumo",
	Short: "Cumo CLI - A command line interface for the Cumo API",
	Long:  `Cumo CLI provides a command line interface for interacting with the Cumo API.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		Client = api.NewClient(baseURL, timeout)
	},
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// IsPretty returns whether pretty output is enabled.
func IsPretty() bool {
	return pretty
}

func init() {
	rootCmd.PersistentFlags().StringVar(&baseURL, "base-url", "http://localhost:8080", "Base URL for the API")
	rootCmd.PersistentFlags().DurationVar(&timeout, "timeout", 30*time.Second, "Request timeout")
	rootCmd.PersistentFlags().BoolVar(&pretty, "pretty", false, "Pretty print JSON output")
}
