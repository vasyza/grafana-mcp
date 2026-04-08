package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/vasyza/grafana-mcp/internal/grafana"
)

// ListDashboardsInput is the input schema for the list_dashboards tool.
type ListDashboardsInput struct {
	Query    string `json:"query,omitempty" jsonschema:"optional search query to filter dashboards"`
	FolderID int    `json:"folder_id,omitempty" jsonschema:"optional folder ID to filter by"`
	Limit    int    `json:"limit,omitempty" jsonschema:"max results to return, default 50"`
}

// ListDashboards returns an MCP handler for listing dashboards.
func ListDashboards(svc *grafana.Service) func(context.Context, *mcp.CallToolRequest, ListDashboardsInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input ListDashboardsInput) (*mcp.CallToolResult, any, error) {
		results, err := svc.ListDashboards(ctx, input.Query, input.FolderID, input.Limit)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(grafana.FormatDashboardList(results)))
	}
}

// GetDashboardInput is the input schema for the get_dashboard tool.
type GetDashboardInput struct {
	UID string `json:"uid" jsonschema:"dashboard UID"`
}

// GetDashboard returns an MCP handler for retrieving a dashboard.
func GetDashboard(svc *grafana.Service) func(context.Context, *mcp.CallToolRequest, GetDashboardInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input GetDashboardInput) (*mcp.CallToolResult, any, error) {
		resp, err := svc.GetDashboard(ctx, input.UID)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(grafana.FormatDashboard(resp)))
	}
}

// ListDatasourcesInput is the input schema for the list_datasources tool.
type ListDatasourcesInput struct{}

// ListDatasources returns an MCP handler for listing datasources.
func ListDatasources(svc *grafana.Service) func(context.Context, *mcp.CallToolRequest, ListDatasourcesInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, _ ListDatasourcesInput) (*mcp.CallToolResult, any, error) {
		datasources, err := svc.ListDatasources(ctx)
		if err != nil {
			return ok(errText(err.Error()))
		}
		return ok(text(grafana.FormatDatasourceList(datasources)))
	}
}
