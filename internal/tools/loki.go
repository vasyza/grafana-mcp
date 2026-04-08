package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/vasyza/grafana-mcp/internal/loki"
)

// QueryLokiInput is the input schema for the query_loki tool.
type QueryLokiInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Loki"`
	Query        string `json:"query" jsonschema:"LogQL query expression"`
	Limit        int    `json:"limit,omitempty" jsonschema:"max log lines to return, default 100"`
	Start        string `json:"start,omitempty" jsonschema:"start time (RFC3339 or unix timestamp), default 1h ago"`
	End          string `json:"end,omitempty" jsonschema:"end time (RFC3339 or unix timestamp), default now"`
}

// QueryLoki returns an MCP handler for LogQL query_range requests.
func QueryLoki(svc *loki.Service) func(context.Context, *mcp.CallToolRequest, QueryLokiInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input QueryLokiInput) (*mcp.CallToolResult, any, error) {
		resp, err := svc.Query(ctx, input.DatasourceID, input.Query, input.Limit, input.Start, input.End)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(loki.FormatResult(resp)))
	}
}

// QueryLokiStatsInput is the input schema for the query_loki_stats tool.
type QueryLokiStatsInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Loki"`
	Query        string `json:"query" jsonschema:"LogQL metric query (e.g. sum(count_over_time({namespace=~\"prod-.*\"}[5m])) / 300)"`
}

// QueryLokiStats returns an MCP handler for instant LogQL metric queries.
func QueryLokiStats(svc *loki.Service) func(context.Context, *mcp.CallToolRequest, QueryLokiStatsInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input QueryLokiStatsInput) (*mcp.CallToolResult, any, error) {
		resp, err := svc.QueryStats(ctx, input.DatasourceID, input.Query)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(loki.FormatResult(resp)))
	}
}

// ListLokiLabelsInput is the input schema for the list_loki_labels tool.
type ListLokiLabelsInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Loki"`
	Label        string `json:"label,omitempty" jsonschema:"if set, list values for this label; otherwise list all label names"`
}

// ListLokiLabels returns an MCP handler for listing Loki labels or label values.
func ListLokiLabels(svc *loki.Service) func(context.Context, *mcp.CallToolRequest, ListLokiLabelsInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input ListLokiLabelsInput) (*mcp.CallToolResult, any, error) {
		resp, err := svc.ListLabels(ctx, input.DatasourceID, input.Label)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(loki.FormatLabelList(resp, input.Label)))
	}
}
