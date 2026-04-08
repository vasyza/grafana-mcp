package loki

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/vasyza/grafana-mcp/internal/prometheus"
)

// FormatResult formats a Loki QueryResponse as human-readable text.
// For stream results it formats log lines; for vector/matrix results
// it delegates to the Prometheus formatter.
func FormatResult(resp *QueryResponse) string {
	if resp.Status != "success" {
		raw, _ := json.Marshal(resp)
		return "query failed: " + string(raw)
	}

	switch resp.Data.ResultType {
	case "streams":
		return formatStreams(resp.Data.Result)
	case "vector", "matrix":
		// Loki metric queries return the same format as Prometheus.
		promResp := &prometheus.QueryResponse{
			Status: resp.Status,
			Data: prometheus.Data{
				ResultType: resp.Data.ResultType,
				Result:     resp.Data.Result,
			},
		}
		return prometheus.FormatResult(promResp)
	default:
		raw, _ := json.MarshalIndent(resp.Data, "", "  ")
		return string(raw)
	}
}

func formatStreams(raw json.RawMessage) string {
	var streams []StreamResult
	if err := json.Unmarshal(raw, &streams); err != nil {
		return "error parsing streams: " + err.Error()
	}

	var lines []string
	for _, s := range streams {
		lines = append(lines, fmt.Sprintf("--- %s ---", prometheus.FormatLabels(s.Stream)))
		for _, v := range s.Values {
			lines = append(lines, v[1])
		}
	}

	if len(lines) == 0 {
		return "No results"
	}
	return strings.Join(lines, "\n")
}

// FormatLabelList formats a label response as human-readable text.
func FormatLabelList(resp *LabelResponse, label string) string {
	header := "Labels"
	if label != "" {
		header = fmt.Sprintf("Values for label %q", label)
	}
	return fmt.Sprintf("%s (%d):\n%s", header, len(resp.Data), strings.Join(resp.Data, "\n"))
}
