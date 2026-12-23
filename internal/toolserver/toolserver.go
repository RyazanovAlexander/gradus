// Package toolserver is gradus's MCP server: the tools of a call of the model, as an engine — the
// learner's Claude Code or Codex — reaches them (DECISIONS.md, entry 27). The engine starts it as a
// subcommand of gradus, over stdio, and it serves the tools it is given with their own Run: the
// schema of each is given as it is, and its input is checked by gradus's own check, not the
// SDK's. The calls are run one at a time, in the order they came, as an API's loop runs those of a
// turn: each tool acts on what the calls before it left.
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
	calls := &queue{}
	return newServer(tools, calls).Run(ctx, ordered{transport, calls})
}

// newServer is the server of the tools, whose calls wait for their turn in the queue.
func newServer(tools []provider.Tool, calls *queue) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: Name}, nil)
	for _, tool := range tools {
		server.AddTool(&mcp.Tool{Name: tool.Name, Description: tool.Description, InputSchema: tool.Schema}, handler(tool, calls))
	}
	return server
}

// handler gives the model the tool's result for the input as it came: the text, and whether the
// input was refused. A refusal is no fault of the protocol: the model is told and may call again.
// The tool runs once the calls before it are answered, in the request's context, which ends when the
// engine cancels the call or is gone.
func handler(tool provider.Tool, calls *queue) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := calls.wait(ctx, req.ID); err != nil {
			return nil, err
		}
		text, failed := tool.Run(ctx, req.Params.Arguments)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}, IsError: failed}, nil
	}
}
