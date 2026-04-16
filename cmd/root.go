package cmd

import (
	"os"

	"github.com/rafeco/glean-cmd/internal/debug"
	"github.com/spf13/cobra"
)

var Version = "dev"

var (
	jsonOutput  bool
	debugOutput bool
)

var rootCmd = &cobra.Command{
	Use:     "glean",
	Short:   "Command-line client for Glean",
	Long:    "A CLI for Glean's REST API: search the company index, chat with Glean Assistant, read documents, and look up people.",
	Version: Version,
	SilenceUsage: true,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Emit results as JSON")
	rootCmd.PersistentFlags().BoolVar(&debugOutput, "debug", false, "Print verbose diagnostic output to stderr")
	cobra.OnInitialize(func() { debug.SetEnabled(debugOutput) })
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
