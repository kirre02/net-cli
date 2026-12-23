package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/kirre02/net-cli/internal/httpclient"
	"github.com/kirre02/net-cli/internal/runner"
	"github.com/spf13/cobra"
)

var postBody string

var postCmd = &cobra.Command{
	Use:   "post [url]",
	Short: "Run POST requests over HTTP",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := httpclient.NewClient(10 * time.Second)

		// Run a one-off request if a URL is provided.
		if len(args) == 1 {
			headers := make(http.Header)
			headers.Set("Content-Type", "application/json")

			res, err := client.DoRequest(
				cmd.Context(),
				http.MethodPost,
				args[0],
				[]byte(postBody),
				headers,
			)
			if err != nil {
				return fmt.Errorf("POST request failed: %w", err)
			}

			return printResponse(cmd, res)
		}

		// Otherwise, execute configured POST requests.
		results, err := runner.Run(
			cmd.Context(),
			cfgFile,
			http.MethodPost,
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
	rootCmd.AddCommand(postCmd)

	postCmd.Flags().StringVarP(
		&postBody,
		"body",
		"b",
		"",
		"Request body (JSON)",
	)
}
