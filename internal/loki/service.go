package loki

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/vasyza/grafana-mcp/internal/client"
)

// Service provides operations against Loki via Grafana proxy.
type Service struct {
	client client.HTTPClient
}

// New creates a new Loki service.
func New(c client.HTTPClient) *Service {
	return &Service{client: c}
}

// Query executes a LogQL query_range request.
func (s *Service) Query(ctx context.Context, datasourceID int, query string, limit int, start, end string) (*QueryResponse, error) {
	q := url.Values{"query": {query}}
	if limit <= 0 {
		limit = 100
	}
	q.Set("limit", fmt.Sprintf("%d", limit))
	if start != "" {
		q.Set("start", start)
	}
	if end != "" {
		q.Set("end", end)
	}

	path := fmt.Sprintf("/api/datasources/proxy/%d/loki/api/v1/query_range", datasourceID)
	body, err := s.client.Do(ctx, http.MethodGet, path, q)
	if err != nil {
		return nil, err
	}

	var resp QueryResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp, nil
}

// QueryStats executes an instant LogQL metric/aggregation query.
func (s *Service) QueryStats(ctx context.Context, datasourceID int, query string) (*QueryResponse, error) {
	q := url.Values{"query": {query}}
	path := fmt.Sprintf("/api/datasources/proxy/%d/loki/api/v1/query", datasourceID)
	body, err := s.client.Do(ctx, http.MethodGet, path, q)
	if err != nil {
		return nil, err
	}

	var resp QueryResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp, nil
}

// ListLabels returns label names or values for a specific label.
func (s *Service) ListLabels(ctx context.Context, datasourceID int, label string) (*LabelResponse, error) {
	var path string
	if label != "" {
		path = fmt.Sprintf("/api/datasources/proxy/%d/loki/api/v1/label/%s/values", datasourceID, url.PathEscape(label))
	} else {
		path = fmt.Sprintf("/api/datasources/proxy/%d/loki/api/v1/labels", datasourceID)
	}

	body, err := s.client.Do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp LabelResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp, nil
}
