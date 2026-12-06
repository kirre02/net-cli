package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		missingFile bool
		wantErr     string
	}{
		{
			name: "valid configuration",
			content: `
requests:
  - name: Get posts
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts
    method: GET
    headers:
      - key: Accept
        value: application/json

  - name: Create post
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts
    method: post
    headers:
      - key: Content-Type
        value: application/json
    body: |
      {
        "title": "My post",
        "body": "Hello world",
        "userId": 1
      }
`,
		},
		{
			name: "configuration without headers or body",
			content: `
requests:
  - name: Get posts
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts
    method: GET
`,
		},
		{
			name: "empty requests",
			content: `
requests: []
`,
			wantErr: "no requests defined",
		},
		{
			name: "missing request name",
			content: `
requests:
  - url: https://jsonplaceholder.typicode.com
    endpoint: /posts
    method: GET
`,
			wantErr: "name cannot be empty",
		},
		{
			name: "missing URL",
			content: `
requests:
  - name: Get posts
    endpoint: /posts
    method: GET
`,
			wantErr: "URL cannot be empty",
		},
		{
			name: "invalid URL",
			content: `
requests:
  - name: Get posts
    url: invalid-url
    endpoint: /posts
    method: GET
`,
			wantErr: "invalid URL",
		},
		{
			name: "unsupported method",
			content: `
requests:
  - name: Get posts
    url: https://jsonplaceholder.typicode.com
    endpoint: /posts
    method: PATCH
`,
			wantErr: "unsupported HTTP method",
		},
		{
			name: "invalid endpoint",
			content: `
requests:
  - name: Get posts
    url: https://jsonplaceholder.typicode.com
    endpoint: https://example.com/posts
    method: GET
`,
			wantErr: "invalid endpoint",
		},
		{
			name: "malformed YAML",
			content: `
requests:
  - name: Get posts
    url: [invalid
`,
			wantErr: "parsing config",
		},
		{
			name:        "missing config file",
			missingFile: true,
			wantErr:     "reading config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")

			if !tt.missingFile {
				err := os.WriteFile(path, []byte(tt.content), 0600)
				if err != nil {
					t.Fatalf("writing config file: %v", err)
				}
			}

			cfg, err := Load(path)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}

				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf(
						"expected error containing %q, got %q",
						tt.wantErr,
						err.Error(),
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg == nil {
				t.Fatal("expected config, got nil")
			}

			if len(cfg.Requests) == 0 {
				t.Fatal("expected at least one request")
			}

			switch tt.name {
			case "valid configuration":
				if len(cfg.Requests) != 2 {
					t.Fatalf("expected 2 requests, got %d", len(cfg.Requests))
				}

				if cfg.Requests[0].Method != "GET" {
					t.Errorf("expected method GET, got %q", cfg.Requests[0].Method)
				}

				if cfg.Requests[1].Method != "POST" {
					t.Errorf("expected method POST, got %q", cfg.Requests[1].Method)
				}

				if len(cfg.Requests[0].Headers) != 1 {
					t.Errorf(
						"expected 1 header, got %d",
						len(cfg.Requests[0].Headers),
					)
				}

				if !strings.Contains(cfg.Requests[1].Body, `"title": "My post"`) {
					t.Errorf("unexpected request body: %q", cfg.Requests[1].Body)
				}

			case "configuration without headers or body":
				request := cfg.Requests[0]

				if len(request.Headers) != 0 {
					t.Errorf("expected no headers, got %d", len(request.Headers))
				}

				if request.Body != "" {
					t.Errorf("expected empty body, got %q", request.Body)
				}
			}
		})
	}
}
