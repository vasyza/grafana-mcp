package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/vasyza/grafana-mcp/internal/client"
	"github.com/vasyza/grafana-mcp/internal/grafana"
	"github.com/vasyza/grafana-mcp/internal/loki"
	"github.com/vasyza/grafana-mcp/internal/prometheus"
	"github.com/vasyza/grafana-mcp/internal/tools"
)

func main() {
	baseURL := strings.TrimRight(os.Getenv("GRAFANA_URL"), "/")
	token := os.Getenv("GRAFANA_TOKEN")
	cookie := os.Getenv("GRAFANA_COOKIE")

	c, err := client.New(baseURL, token, cookie)
	if err != nil {
		log.Fatal(err)
	}

	grafanaSvc := grafana.New(c)
	promSvc := prometheus.New(c)
	lokiSvc := loki.New(c)

	server := mcp.NewServer(
		&mcp.Implementation{Name: "grafana-mcp", Version: "v0.1.0"},
		nil,
	)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_dashboards",
		Description: "Search and list Grafana dashboards. Returns UID, title, and folder for each dashboard.",
	}, tools.ListDashboards(grafanaSvc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_dashboard",
		Description: "Get details of a Grafana dashboard by UID, including all panels and their PromQL/LogQL queries.",
	}, tools.GetDashboard(grafanaSvc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_datasources",
		Description: "List all configured Grafana datasources with their IDs, types, and URLs.",
	}, tools.ListDatasources(grafanaSvc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_prometheus",
		Description: "Execute an instant PromQL query against a Prometheus/VictoriaMetrics datasource via Grafana proxy.",
	}, tools.QueryPrometheus(promSvc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_prometheus_range",
		Description: "Execute a range PromQL query against a Prometheus/VictoriaMetrics datasource via Grafana proxy. Returns time series data.",
	}, tools.QueryPrometheusRange(promSvc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_loki",
		Description: "Execute a LogQL query against a Loki datasource via Grafana proxy. Returns log lines or metric results.",
	}, tools.QueryLoki(lokiSvc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_loki_stats",
		Description: "Execute a LogQL metric/aggregation query (instant) against Loki. Useful for counting logs, calculating rates, etc.",
	}, tools.QueryLokiStats(lokiSvc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_prometheus_metrics",
		Description: "List available metric names from a Prometheus/VictoriaMetrics datasource, with optional substring filter.",
	}, tools.ListMetrics(promSvc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_loki_labels",
		Description: "List Loki label names, or list values for a specific label.",
	}, tools.ListLokiLabels(lokiSvc))

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
