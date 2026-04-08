package loki_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"github.com/vasyza/grafana-mcp/internal/loki"
)

type mockClient struct {
	response []byte
	err      error
}

func (m *mockClient) Do(_ context.Context, _, _ string, _ url.Values) ([]byte, error) {
	return m.response, m.err
}

func TestQuery(t *testing.T) {
	fixture := `{"status":"success","data":{"resultType":"streams","result":[{"stream":{"app":"nginx"},"values":[["1234567890000000000","GET /api/test 200"]]}]}}`
	svc := loki.New(&mockClient{response: []byte(fixture)})

	resp, err := svc.Query(context.Background(), 1, `{app="nginx"}`, 100, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "success" {
		t.Errorf("expected status 'success', got %q", resp.Status)
	}
	if resp.Data.ResultType != "streams" {
		t.Errorf("expected resultType 'streams', got %q", resp.Data.ResultType)
	}
}

func TestQuery_ClientError(t *testing.T) {
	svc := loki.New(&mockClient{err: fmt.Errorf("timeout")})

	_, err := svc.Query(context.Background(), 1, `{app="nginx"}`, 100, "", "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestQueryStats(t *testing.T) {
	fixture := `{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1234567890,"42"]}]}}`
	svc := loki.New(&mockClient{response: []byte(fixture)})

	resp, err := svc.QueryStats(context.Background(), 1, `count_over_time({app="nginx"}[5m])`)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "success" {
		t.Errorf("expected status 'success', got %q", resp.Status)
	}
}

func TestListLabels(t *testing.T) {
	fixture := `{"status":"success","data":["app","namespace","pod"]}`
	svc := loki.New(&mockClient{response: []byte(fixture)})

	resp, err := svc.ListLabels(context.Background(), 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 3 {
		t.Fatalf("expected 3 labels, got %d", len(resp.Data))
	}
}

func TestListLabels_SpecificLabel(t *testing.T) {
	fixture := `{"status":"success","data":["nginx","grafana","prometheus"]}`
	svc := loki.New(&mockClient{response: []byte(fixture)})

	resp, err := svc.ListLabels(context.Background(), 1, "app")
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 3 {
		t.Fatalf("expected 3 values, got %d", len(resp.Data))
	}
}
