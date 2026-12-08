// Package toolset is the tools of a call of the model (DECISIONS.md, entry 32): which the call has,
// and the state they share, built from the course's journal. Until the course's goal is confirmed
// they are the chat's; once it is, change_route too, on the route as the journal leaves it.
//
// The tools of a call share its state: a change of the route is checked against the graph that the
// call's earlier changes left. In an API's loop the tools run in gradus, built here from the
// journal the tutor reads for the call. On an engine they run in gradus's MCP server, `gradus mcp`,
// which the engine starts with the course's folder and the call, ServerArgs: the server reads the
// journal once, up to the call's start, reading only, builds the same tools here, and keeps what
// they do in its memory, which lives as long as the call. gradus alone writes the journal.
package toolset

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strconv"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// Set is the tools of a call, and the route they work on: nil until the goal is confirmed. The
// route is the one the journal leaves when the call starts, until the call's tools change it.
type Set struct {
	Tools []provider.Tool
	Route *route.Graph
}

// For are the tools of a call on the course whose journal holds the entries, up to the call's
// start: the chat's, and once the goal is confirmed change_route on the route the journal leaves.
func For(entries []journal.Entry) (Set, error) {
	widgets, err := widget.Read(entries)
	if err != nil {
		return Set{}, err
	}
	tools := widget.Tools()
	if !widgets.Confirmed() {
		return Set{Tools: tools}, nil
	}
	graph, err := route.Read(entries)
	if err != nil {
		return Set{}, err
	}
	return Set{Tools: append(tools, graph.Tool()), Route: graph}, nil
}

// The flags of gradus's MCP server: the course's folder and the seq of the call's start.
const (
	courseFlag = "course"
	callFlag   = "call"
)

// ServerArgs are the arguments gradus's MCP server is started with for a call: the course's folder,
// absolute, and the seq of the call's call.started.
func ServerArgs(folder string, call int64) []string {
	return []string{"-" + courseFlag, folder, "-" + callFlag, strconv.FormatInt(call, 10)}
}

// ParseServerArgs reads the arguments ServerArgs gives, both of them, and nothing else.
func ParseServerArgs(args []string) (folder string, call int64, err error) {
	flags := flag.NewFlagSet("mcp", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&folder, courseFlag, "", "the course's folder, absolute")
	flags.Int64Var(&call, callFlag, 0, "the seq of the call's start in the course's journal")
	if err := flags.Parse(args); err != nil {
		return "", 0, err
	}
	switch {
	case flags.NArg() > 0:
		return "", 0, fmt.Errorf("it takes only -%s and -%s, not %q", courseFlag, callFlag, flags.Args())
	case folder == "" || !filepath.IsAbs(folder):
		return "", 0, fmt.Errorf("-%s names the course's folder, absolute, not %q", courseFlag, folder)
	case call < 1:
		return "", 0, errors.New("-" + callFlag + " names the call by the seq of its start in the journal, from 1")
	}
	return folder, call, nil
}

// Load are the tools of the call numbered call on the course in the folder: its journal read up to
// the call's start, and nothing after it, which gradus may be writing while it is read.
func Load(folder string, call int64) ([]provider.Tool, error) {
	entries, err := journal.ReadThrough(course.JournalPath(folder), call)
	if err != nil {
		return nil, err
	}
	set, err := For(entries)
	return set.Tools, err
}
