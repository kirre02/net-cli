package runner

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kirre02/net-cli/internal/config"
	"github.com/kirre02/net-cli/internal/httpclient"
)

type Result struct {
	Name     string
	Response *httpclient.Response
}

func Run(
	ctx context.Context,
	configPath string,
	method string,
	client *httpclient.Client,
) ([]Result, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}

	var results []Result

	for _, request := range cfg.Requests {
		if request.Method != method {
			continue
		}

		requestURL, err := url.JoinPath(request.URL, request.Endpoint)
		if err != nil {
			return nil, fmt.Errorf(
				"request %q: building URL: %w",
				request.Name,
				err,
			)
		}

		headers := make(http.Header)
		for _, header := range request.Headers {
			headers.Set(header.Key, header.Value)
		}

		res, err := client.DoRequest(
			ctx,
			method,
			requestURL,
			[]byte(request.Body),
			headers,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"request %q failed: %w",
				request.Name,
				err,
			)
		}

		results = append(results, Result{
			Name:     request.Name,
			Response: res,
		})
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no %s requests found in config", method)
	}

	return results, nil
}
