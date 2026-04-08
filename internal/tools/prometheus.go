package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/vasyza/grafana-mcp/internal/prometheus"
)

// QueryPrometheusInput is the input schema for the query_prometheus tool.
type QueryPrometheusInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Prometheus/VictoriaMetrics"`
	Query        string `json:"query" jsonschema:"PromQL query expression"`
	Time         string `json:"time,omitempty" jsonschema:"optional evaluation timestamp (RFC3339 or unix), default now"`
}

// QueryPrometheus returns an MCP handler for instant PromQL queries.
func QueryPrometheus(svc *prometheus.Service) func(context.Context, *mcp.CallToolRequest, QueryPrometheusInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input QueryPrometheusInput) (*mcp.CallToolResult, any, error) {
		resp, err := svc.Query(ctx, input.DatasourceID, input.Query, input.Time)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(prometheus.FormatResult(resp)))
	}
}

// QueryPrometheusRangeInput is the input schema for the query_prometheus_range tool.
type QueryPrometheusRangeInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Prometheus/VictoriaMetrics"`
	Query        string `json:"query" jsonschema:"PromQL query expression"`
	Start        string `json:"start" jsonschema:"start time (RFC3339 or unix timestamp)"`
	End          string `json:"end" jsonschema:"end time (RFC3339 or unix timestamp)"`
	Step         string `json:"step" jsonschema:"query resolution step (e.g. 60s, 5m, 1h)"`
}

// QueryPrometheusRange returns an MCP handler for range PromQL queries.
func QueryPrometheusRange(svc *prometheus.Service) func(context.Context, *mcp.CallToolRequest, QueryPrometheusRangeInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input QueryPrometheusRangeInput) (*mcp.CallToolResult, any, error) {
		resp, err := svc.QueryRange(ctx, input.DatasourceID, input.Query, input.Start, input.End, input.Step)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(prometheus.FormatResult(resp)))
	}
}

// ListMetricsInput is the input schema for the list_prometheus_metrics tool.
type ListMetricsInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Prometheus/VictoriaMetrics"`
	Filter       string `json:"filter,omitempty" jsonschema:"optional substring filter for metric names"`
}

// ListMetrics returns an MCP handler for listing Prometheus metric names.
func ListMetrics(svc *prometheus.Service) func(context.Context, *mcp.CallToolRequest, ListMetricsInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input ListMetricsInput) (*mcp.CallToolResult, any, error) {
		metrics, err := svc.ListMetrics(ctx, input.DatasourceID, input.Filter)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(prometheus.FormatMetricsList(metrics)))
	}
}
