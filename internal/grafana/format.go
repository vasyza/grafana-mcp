package grafana

import (
	"fmt"
	"strings"
)

// FormatDashboardList formats search results as human-readable text.
func FormatDashboardList(results []SearchResult) string {
	var lines []string
	for _, d := range results {
		lines = append(lines, fmt.Sprintf("- [%s] %s (folder: %s)", d.UID, d.Title, d.FolderTitle))
	}
	return fmt.Sprintf("Found %d dashboards:\n%s", len(results), strings.Join(lines, "\n"))
}

// FormatDashboard formats a dashboard response as human-readable text.
func FormatDashboard(resp *DashboardResponse) string {
	var panelLines []string
	for _, p := range resp.Dashboard.Panels {
		formatPanel(p, &panelLines, "")
		for _, sub := range p.Panels {
			formatPanel(sub, &panelLines, "  ")
		}
	}
	return fmt.Sprintf("Dashboard: %s\n\nPanels:\n%s", resp.Dashboard.Title, strings.Join(panelLines, "\n"))
}

func formatPanel(p Panel, lines *[]string, indent string) {
	if p.Title == "" {
		return
	}

	var exprs []string
	for _, t := range p.Targets {
		if t.Expr != "" {
			exprs = append(exprs, t.Expr)
		}
	}

	line := fmt.Sprintf("%s- %s [%s]", indent, p.Title, p.Type)
	if len(exprs) > 0 {
		line += "\n" + indent + "  Queries: " + strings.Join(exprs, " | ")
	}
	*lines = append(*lines, line)
}

// FormatDatasourceList formats datasources as human-readable text.
func FormatDatasourceList(datasources []Datasource) string {
	var lines []string
	for _, ds := range datasources {
		lines = append(lines, fmt.Sprintf("- ID:%d  %s  (%s)  %s", ds.ID, ds.Name, ds.Type, ds.URL))
	}
	return fmt.Sprintf("Datasources:\n%s", strings.Join(lines, "\n"))
}
