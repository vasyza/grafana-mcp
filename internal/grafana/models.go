package grafana

// SearchResult represents a single item from the Grafana search API.
type SearchResult struct {
	UID         string `json:"uid"`
	Title       string `json:"title"`
	FolderTitle string `json:"folderTitle"`
	Type        string `json:"type"`
	URI         string `json:"uri"`
}

// DashboardResponse is the full response from GET /api/dashboards/uid/{uid}.
type DashboardResponse struct {
	Dashboard Dashboard `json:"dashboard"`
	Meta      Meta      `json:"meta"`
}

// Dashboard represents a Grafana dashboard.
type Dashboard struct {
	Title  string  `json:"title"`
	UID    string  `json:"uid"`
	Panels []Panel `json:"panels"`
}

// Panel represents a dashboard panel, possibly with nested sub-panels (rows).
type Panel struct {
	Title   string   `json:"title"`
	Type    string   `json:"type"`
	Targets []Target `json:"targets"`
	Panels  []Panel  `json:"panels"`
}

// Target represents a panel query target.
type Target struct {
	Expr string `json:"expr"`
}

// Meta holds dashboard metadata.
type Meta struct {
	Slug string `json:"slug"`
}

// Datasource represents a Grafana datasource.
type Datasource struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	URL  string `json:"url"`
}
