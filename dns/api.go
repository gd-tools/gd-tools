package dns

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const APITimeout = 30 * time.Second

// apiClient provides the common HTTP transport for REST-based DNS providers.
type apiClient struct {
	BaseURL string
	Client  *http.Client
	Header  func(*http.Request)
}

func newAPIClient(baseURL string, header func(*http.Request)) *apiClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		panic("missing baseURL in newAPIClient()")
	}

	return &apiClient{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: APITimeout,
		},
		Header: header,
	}
}

// Get sends a GET request and returns the response body.
func (api *apiClient) SendGet(ctx context.Context, path string) ([]byte, error) {
	return api.send(ctx, http.MethodGet, path, nil)
}

// Post sends a JSON POST request and returns the response body.
func (api *apiClient) SendPost(ctx context.Context, path string, body any) ([]byte, error) {
	return api.send(ctx, http.MethodPost, path, body)
}

// Delete sends a DELETE request and returns the response body.
func (api *apiClient) SendDelete(ctx context.Context, path string) ([]byte, error) {
	return api.send(ctx, http.MethodDelete, path, nil)
}

func (api *apiClient) send(ctx context.Context, method, path string, body any) ([]byte, error) {
	if api == nil {
		panic("missing apiClient in apiClient.send()")
	}

	var content []byte
	var err error

	if body != nil {
		content, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode %s request body: %w", method, err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, api.url(path), bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("create %s request: %w", method, err)
	}

	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if api.Header != nil {
		api.Header(req)
	}

	client := api.Client
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s failed: %w", method, req.URL.String(), err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read %s response: %w", method, err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		message := strings.TrimSpace(string(data))
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}

		return nil, fmt.Errorf("%s %s: HTTP %d %s: %s", method, req.URL.String(), resp.StatusCode, resp.Status, message)
	}

	return data, nil
}

func (api *apiClient) url(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return api.BaseURL
	}

	return api.BaseURL + "/" + strings.TrimLeft(path, "/")
}
