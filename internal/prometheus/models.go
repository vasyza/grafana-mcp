package prometheus

import "encoding/json"

// QueryResponse is the response from a Prometheus query or query_range API call.
type QueryResponse struct {
	Status string `json:"status"`
	Data   Data   `json:"data"`
	Error  string `json:"error,omitempty"`
}

// Data holds the result type and raw result from a Prometheus query.
type Data struct {
	ResultType string          `json:"resultType"`
	Result     json.RawMessage `json:"result"`
}

// VectorSample represents a single instant vector sample.
type VectorSample struct {
	Metric map[string]string `json:"metric"`
	Value  [2]any            `json:"value"` // [timestamp, value_string]
}

// MatrixSample represents a single range vector series.
type MatrixSample struct {
	Metric map[string]string `json:"metric"`
	Values [][2]any          `json:"values"` // [[timestamp, value_string], ...]
}

// MetricsResponse is the response from the label values API for __name__.
type MetricsResponse struct {
	Status string   `json:"status"`
	Data   []string `json:"data"`
}
