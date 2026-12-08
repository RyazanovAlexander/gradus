package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/RyazanovAlexander/gradus/internal/toolserver"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
)

// toolsCommand is the subcommand of gradus's MCP server: `gradus mcp`, which the learner's engine,
// Claude Code or Codex, starts over stdio to reach gradus's tools (DECISIONS.md, entry 27). The
// learner never runs it.
const toolsCommand = "mcp"

// serveTools serves the tools of a call over stdin and stdout until the engine closes them, and
// says on stderr why it could not. It takes the course's folder and the call, `-course DIR -call
// N -cache DIR`, as gradus wrote them into the engine's configuration for the call: it reads the course's
// journal once, up to the call's start, and serves the tools of the call on it, which keep what
// they do in this process's memory, as long as the call (entry 32).
func serveTools(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	folder, call, cache, err := toolset.ParseServerArgs(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus %s: %v\n", toolsCommand, err)
		return exitUsage
	}
	// The sandbox of run is set by this very program (package sandbox).
	self, err := os.Executable()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus %s: %v\n", toolsCommand, err)
		return exitError
	}
	tools, err := toolset.Load(ctx, folder, call, toolset.Execution{Cache: cache, Self: self})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus %s: %v\n", toolsCommand, err)
		return exitError
	}
	transport := &mcp.IOTransport{Reader: io.NopCloser(stdin), Writer: nopCloser{stdout}}
	if err := toolserver.Serve(ctx, tools, transport); err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus %s: %v\n", toolsCommand, err)
		return exitError
	}
	return exitOK
}

// nopCloser is a writer whose Close does nothing: stdout is the process's, and ends with it.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }
