package config

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/spf13/viper"
)

func Load(path string) (*Config, error) {
	v := viper.New()

	if path != "" {
		v.SetConfigFile(path)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil, fmt.Errorf(
				"config file not found (looked for config.yaml in the current directory); use --config to specify a file",
			)
		}

		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config

	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func validate(cfg *Config) error {
	if len(cfg.Requests) == 0 {
		return fmt.Errorf("no requests defined")
	}

	supportedMethods := map[string]bool{
		http.MethodGet:    true,
		http.MethodPost:   true,
		http.MethodPut:    true,
		http.MethodDelete: true,
	}

	for i := range cfg.Requests {
		request := &cfg.Requests[i]

		request.Name = strings.TrimSpace(request.Name)
		request.URL = strings.TrimSpace(request.URL)
		request.Endpoint = strings.TrimSpace(request.Endpoint)
		request.Method = strings.ToUpper(strings.TrimSpace(request.Method))

		if request.Name == "" {
			return fmt.Errorf("request %d: name cannot be empty", i+1)
		}

		if request.URL == "" {
			return fmt.Errorf("request %q: URL cannot be empty", request.Name)
		}

		parsedURL, err := url.ParseRequestURI(request.URL)
		if err != nil ||
			(parsedURL.Scheme != "http" && parsedURL.Scheme != "https") ||
			parsedURL.Host == "" {
			return fmt.Errorf("request %q: invalid URL %q", request.Name, request.URL)
		}

		if request.Endpoint != "" {
			endpoint, err := url.ParseRequestURI(request.Endpoint)
			if err != nil || endpoint.IsAbs() || endpoint.Host != "" {
				return fmt.Errorf("request %q: invalid endpoint %q", request.Name, request.Endpoint)
			}
		}

		if !supportedMethods[request.Method] {
			return fmt.Errorf("request %q: unsupported HTTP method %q", request.Name, request.Method)
		}

		for _, header := range request.Headers {
			if http.CanonicalHeaderKey(header.Key) == "" {
				return fmt.Errorf("request %q: invalid header name %q", request.Name, header.Key)
			}
		}
	}

	return nil
}
