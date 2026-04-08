package grafana_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"github.com/vasyza/grafana-mcp/internal/grafana"
)

type mockClient struct {
	response []byte
	err      error
}

func (m *mockClient) Do(_ context.Context, _, _ string, _ url.Values) ([]byte, error) {
	return m.response, m.err
}

func TestListDashboards(t *testing.T) {
	fixture := `[{"uid":"abc","title":"My Dashboard","folderTitle":"General"}]`
	svc := grafana.New(&mockClient{response: []byte(fixture)})

	results, err := svc.ListDashboards(context.Background(), "", 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].UID != "abc" {
		t.Errorf("expected UID 'abc', got %q", results[0].UID)
	}
	if results[0].Title != "My Dashboard" {
		t.Errorf("expected title 'My Dashboard', got %q", results[0].Title)
	}
}

func TestListDashboards_ClientError(t *testing.T) {
	svc := grafana.New(&mockClient{err: fmt.Errorf("connection refused")})

	_, err := svc.ListDashboards(context.Background(), "", 0, 50)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGetDashboard(t *testing.T) {
	fixture := `{"dashboard":{"title":"Test","uid":"xyz","panels":[{"title":"CPU","type":"graph","targets":[{"expr":"up"}]}]},"meta":{"slug":"test"}}`
	svc := grafana.New(&mockClient{response: []byte(fixture)})

	resp, err := svc.GetDashboard(context.Background(), "xyz")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Dashboard.Title != "Test" {
		t.Errorf("expected title 'Test', got %q", resp.Dashboard.Title)
	}
	if len(resp.Dashboard.Panels) != 1 {
		t.Fatalf("expected 1 panel, got %d", len(resp.Dashboard.Panels))
	}
	if resp.Dashboard.Panels[0].Targets[0].Expr != "up" {
		t.Errorf("expected expr 'up', got %q", resp.Dashboard.Panels[0].Targets[0].Expr)
	}
}

func TestListDatasources(t *testing.T) {
	fixture := `[{"id":1,"name":"Prometheus","type":"prometheus","url":"http://prom:9090"}]`
	svc := grafana.New(&mockClient{response: []byte(fixture)})

	datasources, err := svc.ListDatasources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(datasources) != 1 {
		t.Fatalf("expected 1 datasource, got %d", len(datasources))
	}
	if datasources[0].Name != "Prometheus" {
		t.Errorf("expected name 'Prometheus', got %q", datasources[0].Name)
	}
}
