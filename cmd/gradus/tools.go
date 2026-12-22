package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/RyazanovAlexander/gradus/internal/toolserver"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
)

// toolsCommand is the subcommand of gradus's MCP server: `gradus mcp`, which the learner's engine,
// Claude Code or Codex, starts over stdio to reach gradus's tools (DECISIONS.md, entry 27). The
// learner never runs it.
const toolsCommand = "mcp"

// builtin are the kits of the binary, which a course may take (DECISIONS.md, entry 41); a variable,
// so that a test can give the kit of its own beside them.
var builtin = kits.Builtin

// serveTools serves the tools of a call over stdin and stdout until the engine closes them, and
// says on stderr why it could not. It takes the course's folder, the call and gradus's own address,
// `-course DIR -call N -gradus URL`, as gradus wrote them into the engine's configuration for the
// call: it reads the course's journal once, up to the call's start, and serves the tools of the
// call on it, which keep what they do in this process's memory, as long as the call (entry 32); the
// learner's own kits it finds beside the course's folder (entry 45), once too; its
// run asks gradus, at that address, to run the command in the course's container (entry 35).
func serveTools(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	folder, call, gradus, err := toolset.ParseServerArgs(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus %s: %v\n", toolsCommand, err)
		return exitUsage
	}
	registry := kits.NewRegistry(builtin, kits.OwnFolder(filepath.Dir(folder)))
	tools, err := toolset.Load(folder, call, toolset.Execution{Gradus: gradus}, registry.Now().Kits, tutor.Recall)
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
