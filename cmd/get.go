package cmd

import (
	"fmt"
	"net/http"
	"time"

	"github.com/kirre02/net-cli/internal/httpclient"
	"github.com/kirre02/net-cli/internal/runner"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get [url]",
	Short: "Run GET requests over HTTP",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := httpclient.NewClient(10 * time.Second)

		// Run a one-off request if a URL is provided.
		if len(args) == 1 {
			res, err := client.GetRequest(cmd.Context(), args[0])
			if err != nil {
				return fmt.Errorf("GET request failed: %w", err)
			}

			return printResponse(cmd, res)
		}

		// Otherwise, execute configured GET requests.
		results, err := runner.Run(
			cmd.Context(),
			cfgFile,
			http.MethodGet,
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

func printResponse(cmd *cobra.Command, res *httpclient.Response) error {
	fmt.Fprintf(cmd.OutOrStdout(), "Status: %d\n", res.StatusCode)

	_, err := cmd.OutOrStdout().Write(res.Body)
	if err != nil {
		return fmt.Errorf("writing response body: %w", err)
	}

	if len(res.Body) > 0 && res.Body[len(res.Body)-1] != '\n' {
		fmt.Fprintln(cmd.OutOrStdout())
	}

	return nil
}

func init() {
	rootCmd.AddCommand(getCmd)
}
