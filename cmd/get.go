package cmd

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/kirre02/net-cli/internal/config"
	"github.com/kirre02/net-cli/internal/httpclient"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get [url]",
	Short: "Run configured GET requests or a single URL",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		client := httpclient.NewClient(10 * time.Second)

		// Preserve support for running a single URL directly.
		if len(args) == 1 {
			res, err := client.GetRequest(cmd.Context(), args[0])
			if err != nil {
				return fmt.Errorf("GET request failed: %w", err)
			}

			return printResponse(cmd, res)
		}

		cfg, err := config.Load(cfgFile)
		if err != nil {
			return err
		}

		requestCount := 0

		for _, request := range cfg.Requests {
			if request.Method != http.MethodGet {
				continue
			}

			requestURL, err := url.JoinPath(request.URL, request.Endpoint)
			if err != nil {
				return fmt.Errorf("request %q: building URL: %w", request.Name, err)
			}

			headers := make(http.Header)
			for _, header := range request.Headers {
				headers.Set(header.Key, header.Value)
			}

			res, err := client.DoRequest(
				cmd.Context(),
				request.Method,
				requestURL,
				[]byte(request.Body),
				headers,
			)
			if err != nil {
				return fmt.Errorf("request %q failed: %w", request.Name, err)
			}

			if requestCount > 0 {
				fmt.Fprintln(cmd.OutOrStdout())
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Request: %s\n", request.Name)

			if err := printResponse(cmd, res); err != nil {
				return err
			}

			requestCount++
		}

		if requestCount == 0 {
			return fmt.Errorf("no GET requests found in config")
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
