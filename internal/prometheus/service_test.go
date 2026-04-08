package prometheus_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"github.com/vasyza/grafana-mcp/internal/prometheus"
)

type mockClient struct {
	response []byte
	err      error
}

func (m *mockClient) Do(_ context.Context, _, _ string, _ url.Values) ([]byte, error) {
	return m.response, m.err
}

func TestQuery(t *testing.T) {
	fixture := `{"status":"success","data":{"resultType":"vector","result":[{"metric":{"__name__":"up","job":"node"},"value":[1234567890,"1"]}]}}`
	svc := prometheus.New(&mockClient{response: []byte(fixture)})

	resp, err := svc.Query(context.Background(), 1, "up", "")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "success" {
		t.Errorf("expected status 'success', got %q", resp.Status)
	}
	if resp.Data.ResultType != "vector" {
		t.Errorf("expected resultType 'vector', got %q", resp.Data.ResultType)
	}
}

func TestQuery_ClientError(t *testing.T) {
	svc := prometheus.New(&mockClient{err: fmt.Errorf("timeout")})

	_, err := svc.Query(context.Background(), 1, "up", "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestQueryRange(t *testing.T) {
	fixture := `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{"__name__":"up"},"values":[[1234567890,"1"],[1234567950,"1"]]}]}}`
	svc := prometheus.New(&mockClient{response: []byte(fixture)})

	resp, err := svc.QueryRange(context.Background(), 1, "up", "1234567890", "1234567950", "60s")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Data.ResultType != "matrix" {
		t.Errorf("expected resultType 'matrix', got %q", resp.Data.ResultType)
	}
}

func TestListMetrics(t *testing.T) {
	fixture := `{"status":"success","data":["up","node_cpu_seconds_total","node_memory_MemFree_bytes"]}`
	svc := prometheus.New(&mockClient{response: []byte(fixture)})

	metrics, err := svc.ListMetrics(context.Background(), 1, "cpu")
	if err != nil {
		t.Fatal(err)
	}
	if len(metrics) != 1 {
		t.Fatalf("expected 1 filtered metric, got %d", len(metrics))
	}
	if metrics[0] != "node_cpu_seconds_total" {
		t.Errorf("expected 'node_cpu_seconds_total', got %q", metrics[0])
	}
}

func TestListMetrics_NoFilter(t *testing.T) {
	fixture := `{"status":"success","data":["up","node_cpu_seconds_total"]}`
	svc := prometheus.New(&mockClient{response: []byte(fixture)})

	metrics, err := svc.ListMetrics(context.Background(), 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(metrics) != 2 {
		t.Fatalf("expected 2 metrics, got %d", len(metrics))
	}
}
