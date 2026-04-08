package loki

import "encoding/json"

// QueryResponse is the response from a Loki query or query_range API call.
type QueryResponse struct {
	Status string `json:"status"`
	Data   Data   `json:"data"`
}

// Data holds the result type and raw result from a Loki query.
type Data struct {
	ResultType string          `json:"resultType"`
	Result     json.RawMessage `json:"result"`
}

// StreamResult represents a single log stream with its entries.
type StreamResult struct {
	Stream map[string]string `json:"stream"`
	Values [][2]string       `json:"values"` // [timestamp_ns_string, log_line]
}

// LabelResponse is the response from the Loki labels or label values API.
type LabelResponse struct {
	Status string   `json:"status"`
	Data   []string `json:"data"`
}
