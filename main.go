package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type grafanaClient struct {
	baseURL    string
	authHeader string // "Bearer <token>" or empty
	cookie     string // raw cookie string or empty
	httpClient *http.Client
}

var gf *grafanaClient

func initGrafana() {
	baseURL := os.Getenv("GRAFANA_URL")
	if baseURL == "" {
		log.Fatal("GRAFANA_URL is required")
	}
	baseURL = strings.TrimRight(baseURL, "/")

	cookie := os.Getenv("GRAFANA_COOKIE")
	token := os.Getenv("GRAFANA_TOKEN")
	if cookie == "" && token == "" {
		log.Fatal("GRAFANA_COOKIE or GRAFANA_TOKEN is required")
	}

	gf = &grafanaClient{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	if token != "" {
		gf.authHeader = "Bearer " + token
	} else {
		gf.cookie = cookie
	}
}

func (g *grafanaClient) do(ctx context.Context, method, path string, query url.Values) ([]byte, error) {
	u := g.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	if g.authHeader != "" {
		req.Header.Set("Authorization", g.authHeader)
	} else if g.cookie != "" {
		req.Header.Set("Cookie", g.cookie)
	}

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// helpers

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func errText(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}, IsError: true}
}

func ok(r *mcp.CallToolResult) (*mcp.CallToolResult, any, error) { return r, nil, nil }

// --- Tool: list_dashboards ---

type ListDashboardsInput struct {
	Query    string `json:"query,omitempty" jsonschema:"optional search query to filter dashboards"`
	FolderID int    `json:"folder_id,omitempty" jsonschema:"optional folder ID to filter by"`
	Limit    int    `json:"limit,omitempty" jsonschema:"max results to return, default 50"`
}

func ListDashboards(ctx context.Context, _ *mcp.CallToolRequest, input ListDashboardsInput) (*mcp.CallToolResult, any, error) {
	q := url.Values{"type": {"dash-db"}, "sort": {"name_sort"}}
	if input.Query != "" {
		q.Set("query", input.Query)
	}
	if input.FolderID > 0 {
		q.Set("folderIds", fmt.Sprintf("%d", input.FolderID))
	}
	limit := input.Limit
	if limit <= 0 {
		limit = 50
	}
	q.Set("limit", fmt.Sprintf("%d", limit))

	body, err := gf.do(ctx, http.MethodGet, "/api/search", q)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var dashboards []map[string]any
	if err := json.Unmarshal(body, &dashboards); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	var lines []string
	for _, d := range dashboards {
		title, _ := d["title"].(string)
		uid, _ := d["uid"].(string)
		folder, _ := d["folderTitle"].(string)
		lines = append(lines, fmt.Sprintf("- [%s] %s (folder: %s)", uid, title, folder))
	}

	return ok(text(fmt.Sprintf("Found %d dashboards:\n%s", len(dashboards), strings.Join(lines, "\n"))))
}

// --- Tool: get_dashboard ---

type GetDashboardInput struct {
	UID string `json:"uid" jsonschema:"dashboard UID"`
}

func GetDashboard(ctx context.Context, _ *mcp.CallToolRequest, input GetDashboardInput) (*mcp.CallToolResult, any, error) {
	body, err := gf.do(ctx, http.MethodGet, "/api/dashboards/uid/"+input.UID, nil)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	dash, _ := data["dashboard"].(map[string]any)
	title, _ := dash["title"].(string)

	var panelLines []string
	panels, _ := dash["panels"].([]any)
	for _, p := range panels {
		panel, ok := p.(map[string]any)
		if !ok {
			continue
		}
		extractPanelInfo(panel, &panelLines, "")
		if subs, ok := panel["panels"].([]any); ok {
			for _, s := range subs {
				if sub, ok := s.(map[string]any); ok {
					extractPanelInfo(sub, &panelLines, "  ")
				}
			}
		}
	}

	return ok(text(fmt.Sprintf("Dashboard: %s\n\nPanels:\n%s", title, strings.Join(panelLines, "\n"))))
}

func extractPanelInfo(panel map[string]any, lines *[]string, indent string) {
	title, _ := panel["title"].(string)
	ptype, _ := panel["type"].(string)
	if title == "" {
		return
	}

	targets, _ := panel["targets"].([]any)
	var exprs []string
	for _, t := range targets {
		target, ok := t.(map[string]any)
		if !ok {
			continue
		}
		if expr, ok := target["expr"].(string); ok && expr != "" {
			exprs = append(exprs, expr)
		}
	}

	line := fmt.Sprintf("%s- %s [%s]", indent, title, ptype)
	if len(exprs) > 0 {
		line += "\n" + indent + "  Queries: " + strings.Join(exprs, " | ")
	}
	*lines = append(*lines, line)
}

// --- Tool: list_datasources ---

type ListDatasourcesInput struct{}

func ListDatasources(ctx context.Context, _ *mcp.CallToolRequest, _ ListDatasourcesInput) (*mcp.CallToolResult, any, error) {
	body, err := gf.do(ctx, http.MethodGet, "/api/datasources", nil)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var datasources []map[string]any
	if err := json.Unmarshal(body, &datasources); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	var lines []string
	for _, ds := range datasources {
		id, _ := ds["id"].(float64)
		name, _ := ds["name"].(string)
		dsType, _ := ds["type"].(string)
		dsURL, _ := ds["url"].(string)
		lines = append(lines, fmt.Sprintf("- ID:%d  %s  (%s)  %s", int(id), name, dsType, dsURL))
	}

	return ok(text(fmt.Sprintf("Datasources:\n%s", strings.Join(lines, "\n"))))
}

// --- Tool: query_prometheus ---

type QueryPrometheusInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Prometheus/VictoriaMetrics"`
	Query        string `json:"query" jsonschema:"PromQL query expression"`
	Time         string `json:"time,omitempty" jsonschema:"optional evaluation timestamp (RFC3339 or unix), default now"`
}

func QueryPrometheus(ctx context.Context, _ *mcp.CallToolRequest, input QueryPrometheusInput) (*mcp.CallToolResult, any, error) {
	q := url.Values{"query": {input.Query}}
	if input.Time != "" {
		q.Set("time", input.Time)
	}

	path := fmt.Sprintf("/api/datasources/proxy/%d/api/v1/query", input.DatasourceID)
	body, err := gf.do(ctx, http.MethodGet, path, q)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	return ok(formatPromResult(data))
}

// --- Tool: query_prometheus_range ---

type QueryPrometheusRangeInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Prometheus/VictoriaMetrics"`
	Query        string `json:"query" jsonschema:"PromQL query expression"`
	Start        string `json:"start" jsonschema:"start time (RFC3339 or unix timestamp)"`
	End          string `json:"end" jsonschema:"end time (RFC3339 or unix timestamp)"`
	Step         string `json:"step" jsonschema:"query resolution step (e.g. 60s, 5m, 1h)"`
}

func QueryPrometheusRange(ctx context.Context, _ *mcp.CallToolRequest, input QueryPrometheusRangeInput) (*mcp.CallToolResult, any, error) {
	q := url.Values{
		"query": {input.Query},
		"start": {input.Start},
		"end":   {input.End},
		"step":  {input.Step},
	}

	path := fmt.Sprintf("/api/datasources/proxy/%d/api/v1/query_range", input.DatasourceID)
	body, err := gf.do(ctx, http.MethodGet, path, q)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	return ok(formatPromResult(data))
}

func formatPromResult(data map[string]any) *mcp.CallToolResult {
	status, _ := data["status"].(string)
	if status != "success" {
		errMsg, _ := json.Marshal(data)
		return errText("query failed: " + string(errMsg))
	}

	result, _ := data["data"].(map[string]any)
	resultType, _ := result["resultType"].(string)
	results, _ := result["result"].([]any)

	var lines []string

	switch resultType {
	case "vector":
		for _, r := range results {
			entry, entryOk := r.(map[string]any)
			if !entryOk {
				continue
			}
			metric, _ := entry["metric"].(map[string]any)
			value, _ := entry["value"].([]any)
			labels := formatLabels(metric)
			val := ""
			if len(value) > 1 {
				val = fmt.Sprintf("%v", value[1])
			}
			lines = append(lines, fmt.Sprintf("%s => %s", labels, val))
		}
	case "matrix":
		for _, r := range results {
			entry, entryOk := r.(map[string]any)
			if !entryOk {
				continue
			}
			metric, _ := entry["metric"].(map[string]any)
			values, _ := entry["values"].([]any)
			labels := formatLabels(metric)
			lines = append(lines, fmt.Sprintf("%s:", labels))
			for _, v := range values {
				pair, pairOk := v.([]any)
				if !pairOk || len(pair) < 2 {
					continue
				}
				ts, _ := pair[0].(float64)
				t := time.Unix(int64(ts), 0).UTC().Format("15:04:05")
				lines = append(lines, fmt.Sprintf("  %s  %v", t, pair[1]))
			}
		}
	case "scalar", "string":
		raw, _ := json.Marshal(results)
		lines = append(lines, string(raw))
	}

	if len(lines) == 0 {
		return text("No results")
	}

	return text(strings.Join(lines, "\n"))
}

func formatLabels(metric map[string]any) string {
	if len(metric) == 0 {
		return "{}"
	}
	keys := make([]string, 0, len(metric))
	for k := range metric {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%q", k, fmt.Sprintf("%v", metric[k])))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// --- Tool: query_loki ---

type QueryLokiInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Loki"`
	Query        string `json:"query" jsonschema:"LogQL query expression"`
	Limit        int    `json:"limit,omitempty" jsonschema:"max log lines to return, default 100"`
	Start        string `json:"start,omitempty" jsonschema:"start time (RFC3339 or unix timestamp), default 1h ago"`
	End          string `json:"end,omitempty" jsonschema:"end time (RFC3339 or unix timestamp), default now"`
}

func QueryLoki(ctx context.Context, _ *mcp.CallToolRequest, input QueryLokiInput) (*mcp.CallToolResult, any, error) {
	q := url.Values{"query": {input.Query}}
	limit := input.Limit
	if limit <= 0 {
		limit = 100
	}
	q.Set("limit", fmt.Sprintf("%d", limit))
	if input.Start != "" {
		q.Set("start", input.Start)
	}
	if input.End != "" {
		q.Set("end", input.End)
	}

	path := fmt.Sprintf("/api/datasources/proxy/%d/loki/api/v1/query_range", input.DatasourceID)
	body, err := gf.do(ctx, http.MethodGet, path, q)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	status, _ := data["status"].(string)
	if status != "success" {
		raw, _ := json.Marshal(data)
		return ok(errText("query failed: " + string(raw)))
	}

	result, _ := data["data"].(map[string]any)
	resultType, _ := result["resultType"].(string)
	results, _ := result["result"].([]any)

	var lines []string

	switch resultType {
	case "streams":
		for _, r := range results {
			stream, streamOk := r.(map[string]any)
			if !streamOk {
				continue
			}
			labels, _ := stream["stream"].(map[string]any)
			values, _ := stream["values"].([]any)
			lines = append(lines, fmt.Sprintf("--- %s ---", formatLabels(labels)))
			for _, v := range values {
				pair, pairOk := v.([]any)
				if !pairOk || len(pair) < 2 {
					continue
				}
				lines = append(lines, fmt.Sprintf("%v", pair[1]))
			}
		}
	case "vector", "matrix":
		return ok(formatPromResult(data))
	default:
		raw, _ := json.MarshalIndent(result, "", "  ")
		lines = append(lines, string(raw))
	}

	if len(lines) == 0 {
		return ok(text("No results"))
	}

	return ok(text(strings.Join(lines, "\n")))
}

// --- Tool: query_loki_stats ---

type QueryLokiStatsInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Loki"`
	Query        string `json:"query" jsonschema:"LogQL metric query (e.g. sum(count_over_time({namespace=~\"prod-.*\"}[5m])) / 300)"`
}

func QueryLokiStats(ctx context.Context, _ *mcp.CallToolRequest, input QueryLokiStatsInput) (*mcp.CallToolResult, any, error) {
	q := url.Values{"query": {input.Query}}
	path := fmt.Sprintf("/api/datasources/proxy/%d/loki/api/v1/query", input.DatasourceID)
	body, err := gf.do(ctx, http.MethodGet, path, q)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	return ok(formatPromResult(data))
}

// --- Tool: list_prometheus_metrics ---

type ListMetricsInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Prometheus/VictoriaMetrics"`
	Filter       string `json:"filter,omitempty" jsonschema:"optional substring filter for metric names"`
}

func ListMetrics(ctx context.Context, _ *mcp.CallToolRequest, input ListMetricsInput) (*mcp.CallToolResult, any, error) {
	path := fmt.Sprintf("/api/datasources/proxy/%d/api/v1/label/__name__/values", input.DatasourceID)
	body, err := gf.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var data struct {
		Status string   `json:"status"`
		Data   []string `json:"data"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	metrics := data.Data
	if input.Filter != "" {
		filter := strings.ToLower(input.Filter)
		var filtered []string
		for _, m := range metrics {
			if strings.Contains(strings.ToLower(m), filter) {
				filtered = append(filtered, m)
			}
		}
		metrics = filtered
	}

	if len(metrics) == 0 {
		return ok(text("No metrics found"))
	}

	return ok(text(fmt.Sprintf("Found %d metrics:\n%s", len(metrics), strings.Join(metrics, "\n"))))
}

// --- Tool: list_loki_labels ---

type ListLokiLabelsInput struct {
	DatasourceID int    `json:"datasource_id" jsonschema:"Grafana datasource ID for Loki"`
	Label        string `json:"label,omitempty" jsonschema:"if set, list values for this label; otherwise list all label names"`
}

func ListLokiLabels(ctx context.Context, _ *mcp.CallToolRequest, input ListLokiLabelsInput) (*mcp.CallToolResult, any, error) {
	var path string
	if input.Label != "" {
		path = fmt.Sprintf("/api/datasources/proxy/%d/loki/api/v1/label/%s/values", input.DatasourceID, input.Label)
	} else {
		path = fmt.Sprintf("/api/datasources/proxy/%d/loki/api/v1/labels", input.DatasourceID)
	}

	body, err := gf.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ok(errText(err.Error()))
	}

	var data struct {
		Status string   `json:"status"`
		Data   []string `json:"data"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return ok(errText("parsing response: " + err.Error()))
	}

	header := "Labels"
	if input.Label != "" {
		header = fmt.Sprintf("Values for label %q", input.Label)
	}

	return ok(text(fmt.Sprintf("%s (%d):\n%s", header, len(data.Data), strings.Join(data.Data, "\n"))))
}

func main() {
	initGrafana()

	server := mcp.NewServer(
		&mcp.Implementation{Name: "grafana-mcp", Version: "v0.1.0"},
		nil,
	)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_dashboards",
		Description: "Search and list Grafana dashboards. Returns UID, title, and folder for each dashboard.",
	}, ListDashboards)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_dashboard",
		Description: "Get details of a Grafana dashboard by UID, including all panels and their PromQL/LogQL queries.",
	}, GetDashboard)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_datasources",
		Description: "List all configured Grafana datasources with their IDs, types, and URLs.",
	}, ListDatasources)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_prometheus",
		Description: "Execute an instant PromQL query against a Prometheus/VictoriaMetrics datasource via Grafana proxy.",
	}, QueryPrometheus)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_prometheus_range",
		Description: "Execute a range PromQL query against a Prometheus/VictoriaMetrics datasource via Grafana proxy. Returns time series data.",
	}, QueryPrometheusRange)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_loki",
		Description: "Execute a LogQL query against a Loki datasource via Grafana proxy. Returns log lines or metric results.",
	}, QueryLoki)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_loki_stats",
		Description: "Execute a LogQL metric/aggregation query (instant) against Loki. Useful for counting logs, calculating rates, etc.",
	}, QueryLokiStats)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_prometheus_metrics",
		Description: "List available metric names from a Prometheus/VictoriaMetrics datasource, with optional substring filter.",
	}, ListMetrics)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_loki_labels",
		Description: "List Loki label names, or list values for a specific label.",
	}, ListLokiLabels)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
