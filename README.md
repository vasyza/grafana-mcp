# grafana-mcp

MCP (Model Context Protocol) server for Grafana. Provides tools for querying dashboards, Prometheus/VictoriaMetrics metrics, and Loki logs via Grafana's datasource proxy API.

## Tools

| Tool | Description |
|------|-------------|
| `list_dashboards` | Search and list dashboards |
| `get_dashboard` | Get dashboard panels and their queries |
| `list_datasources` | List all configured datasources |
| `query_prometheus` | Instant PromQL query |
| `query_prometheus_range` | Range PromQL query (time series) |
| `query_loki` | LogQL query (logs or metrics) |
| `query_loki_stats` | LogQL instant metric query |
| `list_prometheus_metrics` | List available metric names |
| `list_loki_labels` | List Loki labels or label values |

## Build

```bash
go build -o grafana-mcp .
```

## Configuration

Environment variables:

| Variable | Required | Description |
|----------|----------|-------------|
| `GRAFANA_URL` | Yes | Grafana base URL (e.g. `https://grafana.example.com`) |
| `GRAFANA_TOKEN` | One of these | Grafana API token (Bearer auth) |
| `GRAFANA_COOKIE` | One of these | Raw cookie string for session auth |

## Claude Code Setup

Add to `~/.claude/claude_desktop_config.json` or project `.mcp.json`:

```json
{
  "mcpServers": {
    "grafana": {
      "command": "/path/to/grafana-mcp",
      "env": {
        "GRAFANA_URL": "https://grafana.example.com",
        "GRAFANA_TOKEN": "your-api-token"
      }
    }
  }
}
```

Or with cookie auth:

```json
{
  "mcpServers": {
    "grafana": {
      "command": "/path/to/grafana-mcp",
      "env": {
        "GRAFANA_URL": "https://grafana.example.com",
        "GRAFANA_COOKIE": "grafana_session=abc123"
      }
    }
  }
}
```
