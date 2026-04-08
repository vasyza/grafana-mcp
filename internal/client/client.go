package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// HTTPClient is the interface for making HTTP requests to Grafana API.
type HTTPClient interface {
	Do(ctx context.Context, method, path string, query url.Values) ([]byte, error)
}

// GrafanaClient implements HTTPClient for the Grafana HTTP API.
type GrafanaClient struct {
	baseURL    string
	authHeader string
	cookie     string
	httpClient *http.Client
}

// New creates a new GrafanaClient.
// Either token or cookie must be non-empty.
func New(baseURL, token, cookie string) (*GrafanaClient, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("base URL is required")
	}
	if token == "" && cookie == "" {
		return nil, fmt.Errorf("token or cookie is required")
	}

	c := &GrafanaClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	if token != "" {
		c.authHeader = "Bearer " + token
	} else {
		c.cookie = cookie
	}
	return c, nil
}

// Do executes an HTTP request against the Grafana API.
func (g *GrafanaClient) Do(ctx context.Context, method, path string, query url.Values) ([]byte, error) {
	u := g.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	if g.authHeader != "" {
		req.Header.Set("Authorization", g.authHeader)
	} else if g.cookie != "" {
		req.Header.Set("Cookie", g.cookie)
	}

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
