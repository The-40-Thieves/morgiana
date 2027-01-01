package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/The-40-Thieves/morgiana/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// NewServer projects every tool from the canonical Registry into an official Go MCP server.
func NewServer(reg *tools.Registry, version, surface string) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "morgiana",
		Version: version,
	}, nil)

	for _, def := range reg.List() {
		d := def
		tool := &mcp.Tool{
			Name:        d.Name,
			Description: d.Description,
			InputSchema: d.InputSchema,
		}
		srv.AddTool(tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var raw json.RawMessage
			if req.Params != nil && len(req.Params.Arguments) > 0 {
				raw = req.Params.Arguments
			} else {
				raw = json.RawMessage(`{}`)
			}
			out, err := reg.Invoke(ctx, surface, d.Name, raw)
			if err != nil {
				return &mcp.CallToolResult{
					IsError: true,
					Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
				}, nil
			}
			b, err := json.Marshal(out)
			if err != nil {
				return &mcp.CallToolResult{
					IsError: true,
					Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
				}, nil
			}
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
			}, nil
		})
	}
	return srv
}

// NewHTTPHandler returns a Streamable HTTP MCP handler ready to mount on /mcp.
func NewHTTPHandler(reg *tools.Registry, version string) http.Handler {
	srv := NewServer(reg, version, "mcp-http")
	return mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
		return srv
	}, &mcp.StreamableHTTPOptions{JSONResponse: true})
}

// RunStdio serves the MCP protocol over stdin/stdout (used by `morgiana mcp`).
func RunStdio(ctx context.Context, reg *tools.Registry, version string) error {
	srv := NewServer(reg, version, "mcp-stdio")
	return srv.Run(ctx, &mcp.StdioTransport{})
}
