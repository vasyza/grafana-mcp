package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func errText(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}, IsError: true}
}

func ok(r *mcp.CallToolResult) (*mcp.CallToolResult, any, error) { return r, nil, nil }
