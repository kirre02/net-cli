package runner

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kirre02/net-cli/internal/httpclient"
)

func TestRun(t *testing.T) {
	var receivedMethods []string
	var receivedBodies []string
	var receivedHeaders []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading request body: %v", err)
			return
		}

		receivedMethods = append(receivedMethods, r.Method)
		receivedBodies = append(receivedBodies, string(body))
		receivedHeaders = append(receivedHeaders, r.Header.Get("X-Test"))

		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "created")
	}))
	defer server.Close()

	configContent := fmt.Sprintf(`
requests:
  - name: First GET
    url: %s
    endpoint: /first
    method: GET

  - name: First POST
    url: %s
    endpoint: /second
    method: POST
    headers:
      - key: X-Test
        value: test-header
    body: '{"message":"hello"}'

  - name: Second GET
    url: %s
    endpoint: /third
    method: GET

  - name: Second POST
    url: %s
    endpoint: /fourth
    method: POST
    body: '{"message":"world"}'
`, server.URL, server.URL, server.URL, server.URL)

	configPath := filepath.Join(t.TempDir(), "config.yaml")

	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	client := httpclient.NewClient(10 * time.Second)

	results, err := Run(
		context.Background(),
		configPath,
		http.MethodPost,
		client,
	)
	if err != nil {
		t.Fatalf("Run() returned an error: %v", err)
	}

	expectedNames := []string{
		"First POST",
		"Second POST",
	}

	var actualNames []string
	for _, result := range results {
		actualNames = append(actualNames, result.Name)

		if result.Response.StatusCode != http.StatusCreated {
			t.Errorf(
				"unexpected status code for %q: got %d, want %d",
				result.Name,
				result.Response.StatusCode,
				http.StatusCreated,
			)
		}

		if string(result.Response.Body) != "created" {
			t.Errorf(
				"unexpected response body for %q: got %q",
				result.Name,
				result.Response.Body,
			)
		}
	}

	if !reflect.DeepEqual(actualNames, expectedNames) {
		t.Errorf("unexpected request order: got %v, want %v", actualNames, expectedNames)
	}

	expectedMethods := []string{
		http.MethodPost,
		http.MethodPost,
	}

	if !reflect.DeepEqual(receivedMethods, expectedMethods) {
		t.Errorf("unexpected methods: got %v, want %v", receivedMethods, expectedMethods)
	}

	expectedBodies := []string{
		`{"message":"hello"}`,
		`{"message":"world"}`,
	}

	if !reflect.DeepEqual(receivedBodies, expectedBodies) {
		t.Errorf("unexpected request bodies: got %v, want %v", receivedBodies, expectedBodies)
	}

	expectedHeaders := []string{
		"test-header",
		"",
	}

	if !reflect.DeepEqual(receivedHeaders, expectedHeaders) {
		t.Errorf("unexpected headers: got %v, want %v", receivedHeaders, expectedHeaders)
	}
}

func TestRunNoMatchingRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()

	configContent := fmt.Sprintf(`
requests:
  - name: Get posts
    url: %s
    endpoint: /posts
    method: GET
`, server.URL)

	configPath := filepath.Join(t.TempDir(), "config.yaml")

	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	client := httpclient.NewClient(10 * time.Second)

	results, err := Run(
		context.Background(),
		configPath,
		http.MethodPost,
		client,
	)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if len(results) != 0 {
		t.Errorf("expected no results, got %d", len(results))
	}

	expectedError := "no POST requests found in config"
	if err.Error() != expectedError {
		t.Errorf("unexpected error: got %q, want %q", err, expectedError)
	}
}
