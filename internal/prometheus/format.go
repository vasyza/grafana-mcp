package prometheus

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// FormatResult formats a Prometheus QueryResponse as human-readable text.
func FormatResult(resp *QueryResponse) string {
	if resp.Status != "success" {
		raw, _ := json.Marshal(resp)
		return "query failed: " + string(raw)
	}

	var lines []string

	switch resp.Data.ResultType {
	case "vector":
		var samples []VectorSample
		if err := json.Unmarshal(resp.Data.Result, &samples); err != nil {
			return "error parsing vector result: " + err.Error()
		}
		for _, s := range samples {
			labels := FormatLabels(s.Metric)
			val := ""
			if len(s.Value) > 1 {
				val = fmt.Sprintf("%v", s.Value[1])
			}
			lines = append(lines, fmt.Sprintf("%s => %s", labels, val))
		}

	case "matrix":
		var samples []MatrixSample
		if err := json.Unmarshal(resp.Data.Result, &samples); err != nil {
			return "error parsing matrix result: " + err.Error()
		}
		for _, s := range samples {
			labels := FormatLabels(s.Metric)
			lines = append(lines, fmt.Sprintf("%s:", labels))
			for _, v := range s.Values {
				ts, _ := v[0].(float64)
				t := time.Unix(int64(ts), 0).UTC().Format("15:04:05")
				lines = append(lines, fmt.Sprintf("  %s  %v", t, v[1]))
			}
		}

	case "scalar", "string":
		raw, _ := json.Marshal(resp.Data.Result)
		lines = append(lines, string(raw))
	}

	if len(lines) == 0 {
		return "No results"
	}
	return strings.Join(lines, "\n")
}

// FormatLabels formats a metric label map as a sorted {key="value"} string.
func FormatLabels(metric map[string]string) string {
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
		parts = append(parts, fmt.Sprintf("%s=%q", k, metric[k]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// FormatMetricsList formats a list of metric names as human-readable text.
func FormatMetricsList(metrics []string) string {
	if len(metrics) == 0 {
		return "No metrics found"
	}
	return fmt.Sprintf("Found %d metrics:\n%s", len(metrics), strings.Join(metrics, "\n"))
}
