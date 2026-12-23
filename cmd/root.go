package cmd

import (
	"fmt"
	"os"

	"github.com/kirre02/net-cli/constants"
	"github.com/spf13/cobra"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:          "net-cli",
	Short:        "A simple CLI tool for HTTP calls",
	SilenceUsage: true,
	Run: func(cmd *cobra.Command, args []string) {
		showVersion, _ := cmd.Flags().GetBool("version")
		if showVersion {
			fmt.Printf("version %s\n", constants.AppVersion)
			return
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(
		&cfgFile,
		"config",
		"",
		"config file",
	)
	rootCmd.PersistentFlags().BoolP(
		"version",
		"v",
		false,
		"Print version",
	)
	rootCmd.Flags().BoolP(
		"toggle",
		"t",
		false,
		"Help message for toggle",
	)
}
