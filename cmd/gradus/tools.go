package main

import (
	"context"
	"fmt"
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/RyazanovAlexander/gradus/internal/toolserver"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// toolsCommand is the subcommand of gradus's MCP server: `gradus mcp`, which the learner's engine,
// Claude Code or Codex, starts over stdio to reach gradus's tools (DECISIONS.md, entry 27). The
// learner never runs it.
const toolsCommand = "mcp"

// serveTools serves the tools of the course's chat over stdin and stdout until the engine closes
// them, and says on stderr why it could not. It takes no argument and no flag.
func serveTools(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		_, _ = fmt.Fprintf(stderr, "gradus %s takes no arguments: %q\n", toolsCommand, args)
		return exitUsage
	}
	transport := &mcp.IOTransport{Reader: io.NopCloser(stdin), Writer: nopCloser{stdout}}
	if err := toolserver.Serve(ctx, widget.Tools(), transport); err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus %s: %v\n", toolsCommand, err)
		return exitError
	}
	return exitOK
}

// nopCloser is a writer whose Close does nothing: stdout is the process's, and ends with it.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }
