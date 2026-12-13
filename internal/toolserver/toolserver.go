// Package toolserver is gradus's MCP server: the tools of a call of the model, as an engine — the
// learner's Claude Code or Codex — reaches them (DECISIONS.md, entry 27). The engine starts it as a
// subcommand of gradus, over stdio, and it serves the tools it is given with their own Run: the
// schema of each is given as it is, and its input is checked by gradus's own check, not the
// SDK's.
package toolserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// Name is the server's name, by which the engine names its tools: mcp__gradus__<tool>.
const Name = "gradus"

// Serve serves the tools over the transport until the client ends the session or ctx is done.
func Serve(ctx context.Context, tools []provider.Tool, transport mcp.Transport) error {
	return New(tools).Run(ctx, transport)
}

// New is the server of the tools.
func New(tools []provider.Tool) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: Name}, nil)
	for _, tool := range tools {
		server.AddTool(&mcp.Tool{Name: tool.Name, Description: tool.Description, InputSchema: tool.Schema}, handler(tool))
	}
	return server
}

// handler gives the model the tool's result for the input as it came: the text, and whether the
// input was refused. A refusal is no fault of the protocol: the model is told and may call again.
// The tool runs in the request's context, which ends when the engine cancels the call or is gone.
func handler(tool provider.Tool) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		text, failed := tool.Run(ctx, req.Params.Arguments)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}, IsError: failed}, nil
	}
}
