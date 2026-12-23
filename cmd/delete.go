package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/kirre02/net-cli/internal/httpclient"
	"github.com/kirre02/net-cli/internal/runner"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [url]",
	Short: "Run DELETE requests over HTTP",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := httpclient.NewClient(10 * time.Second)

		// Run a one-off request if a URL is provided.
		if len(args) == 1 {
			res, err := client.DeleteRequest(cmd.Context(), args[0])
			if err != nil {
				return fmt.Errorf("DELETE request failed: %w", err)
			}

			return printResponse(cmd, res)
		}

		// Otherwise, execute configured DELETE requests.
		results, err := runner.Run(
			cmd.Context(),
			cfgFile,
			http.MethodDelete,
			client,
		)
		if err != nil {
			return err
		}

		for _, result := range results {
			fmt.Fprintf(cmd.OutOrStdout(), "Request: %s\n", result.Name)

			if err := printResponse(cmd, result.Response); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout())
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
