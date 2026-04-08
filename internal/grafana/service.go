package grafana

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/vasyza/grafana-mcp/internal/client"
)

// Service provides operations against the Grafana core API.
type Service struct {
	client client.HTTPClient
}

// New creates a new Grafana service.
func New(c client.HTTPClient) *Service {
	return &Service{client: c}
}

// ListDashboards searches for dashboards.
func (s *Service) ListDashboards(ctx context.Context, query string, folderID, limit int) ([]SearchResult, error) {
	q := url.Values{"type": {"dash-db"}, "sort": {"name_sort"}}
	if query != "" {
		q.Set("query", query)
	}
	if folderID > 0 {
		q.Set("folderIds", fmt.Sprintf("%d", folderID))
	}
	if limit <= 0 {
		limit = 50
	}
	q.Set("limit", fmt.Sprintf("%d", limit))

	body, err := s.client.Do(ctx, http.MethodGet, "/api/search", q)
	if err != nil {
		return nil, err
	}

	var results []SearchResult
	if err := json.Unmarshal(body, &results); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return results, nil
}

// GetDashboard retrieves a dashboard by UID.
func (s *Service) GetDashboard(ctx context.Context, uid string) (*DashboardResponse, error) {
	body, err := s.client.Do(ctx, http.MethodGet, "/api/dashboards/uid/"+uid, nil)
	if err != nil {
		return nil, err
	}

	var resp DashboardResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp, nil
}

// ListDatasources returns all configured datasources.
func (s *Service) ListDatasources(ctx context.Context) ([]Datasource, error) {
	body, err := s.client.Do(ctx, http.MethodGet, "/api/datasources", nil)
	if err != nil {
		return nil, err
	}

	var datasources []Datasource
	if err := json.Unmarshal(body, &datasources); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return datasources, nil
}
