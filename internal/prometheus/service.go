package prometheus

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/vasyza/grafana-mcp/internal/client"
)

// Service provides operations against Prometheus/VictoriaMetrics via Grafana proxy.
type Service struct {
	client client.HTTPClient
}

// New creates a new Prometheus service.
func New(c client.HTTPClient) *Service {
	return &Service{client: c}
}

// Query executes an instant PromQL query.
func (s *Service) Query(ctx context.Context, datasourceID int, query, evalTime string) (*QueryResponse, error) {
	q := url.Values{"query": {query}}
	if evalTime != "" {
		q.Set("time", evalTime)
	}

	path := fmt.Sprintf("/api/datasources/proxy/%d/api/v1/query", datasourceID)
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

// QueryRange executes a range PromQL query.
func (s *Service) QueryRange(ctx context.Context, datasourceID int, query, start, end, step string) (*QueryResponse, error) {
	q := url.Values{
		"query": {query},
		"start": {start},
		"end":   {end},
		"step":  {step},
	}

	path := fmt.Sprintf("/api/datasources/proxy/%d/api/v1/query_range", datasourceID)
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

// ListMetrics returns metric names, optionally filtered by substring.
func (s *Service) ListMetrics(ctx context.Context, datasourceID int, filter string) ([]string, error) {
	path := fmt.Sprintf("/api/datasources/proxy/%d/api/v1/label/__name__/values", datasourceID)
	body, err := s.client.Do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	var resp MetricsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	metrics := resp.Data
	if filter != "" {
		filter = strings.ToLower(filter)
		var filtered []string
		for _, m := range metrics {
			if strings.Contains(strings.ToLower(m), filter) {
				filtered = append(filtered, m)
			}
		}
		metrics = filtered
	}
	return metrics, nil
}
