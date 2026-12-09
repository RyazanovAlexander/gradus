// Package toolset is the tools of a call of the model (DECISIONS.md, entry 32): which the call has,
// and the state they share, built from the course's journal. Until the course's goal is confirmed
// they are the chat's; once it is, change_route too, on the route as the journal leaves it,
// start_lesson, on the lessons the journal holds, give_verdict, on the open lesson and the runs of
// the call, propose_finish, on the route (entry 34), and the tools of execution, write_file, read_file and run, on the course's workspace/
// (entry 31).
//
// The tools of a call share its state: a change of the route is checked against the graph that the
// call's earlier changes left, a lesson is opened on a node of that graph, and write_file writes in
// the folder of the lesson open when it writes, which the call may have opened itself. In an API's
// loop the tools run in gradus, built here from the
// journal the tutor reads for the call. On an engine they run in gradus's MCP server, `gradus mcp`,
// which the engine starts with the course's folder, the call and gradus's cache, ServerArgs: the
// server reads the journal once, up to the call's start, reading only, builds the same tools here,
// and keeps what they do in its memory, which lives as long as the call. gradus alone writes the
// journal. The cache is given by the arguments, since the engine starts the server with an
// environment of its own.
package toolset

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strconv"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// Set is the tools of a call, and the route and the lessons they work on: nil until the goal is
// confirmed. They are the ones the journal leaves when the call starts, until the call's tools
// change them.
type Set struct {
	Tools   []provider.Tool
	Route   *route.Graph
	Lessons *lesson.Lessons
}

// Execution is what the tools of execution need besides the course: gradus's own cache, absolute,
// where the toolchain keeps its builds and temporary files — empty, and run is refused —, and
// gradus's own program, which sets the sandbox on Linux.
type Execution struct {
	Cache string
	Self  string
}

// For are the tools of a call on the course in the folder, whose journal holds the entries, up to
// the call's start: the chat's, and once the goal is confirmed change_route on the route the
// journal leaves, start_lesson on the lessons it holds, give_verdict on the open lesson and the runs
// of the call, propose_finish on the route, and write_file, read_file and run on the course's workspace/, whose work ends with
// the context each is run in, the call's. write_file writes in the folder of the lesson open when
// it writes.
func For(folder string, ex Execution, entries []journal.Entry) (Set, error) {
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
	lessons, err := lesson.Read(entries, graph)
	if err != nil {
		return Set{}, err
	}
	files := workspace.New(workspace.Env{
		Workspace: course.WorkspacePath(folder),
		Lesson:    lessons.Dir,
		Cache:     ex.Cache,
		Self:      ex.Self,
		Commands:  teacher.Commands,
	})
	tools = append(append(tools, graph.Tool(), lessons.Tool(course.WorkspacePath(folder)), lessons.VerdictTool(files.Ran), finish.Tool(graph)), files.Tools()...)
	return Set{Tools: tools, Route: graph, Lessons: lessons}, nil
}

// The flags of gradus's MCP server: the course's folder, the seq of the call's start, and gradus's
// cache.
const (
	courseFlag = "course"
	callFlag   = "call"
	cacheFlag  = "cache"
)

// ServerArgs are the arguments gradus's MCP server is started with for a call: the course's folder,
// absolute, the seq of the call's call.started, and gradus's cache, absolute or empty.
func ServerArgs(folder string, call int64, cache string) []string {
	return []string{"-" + courseFlag, folder, "-" + callFlag, strconv.FormatInt(call, 10), "-" + cacheFlag, cache}
}

// ParseServerArgs reads the arguments ServerArgs gives, the course and the call required, and
// nothing else.
func ParseServerArgs(args []string) (folder string, call int64, cache string, err error) {
	flags := flag.NewFlagSet("mcp", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&folder, courseFlag, "", "the course's folder, absolute")
	flags.Int64Var(&call, callFlag, 0, "the seq of the call's start in the course's journal")
	flags.StringVar(&cache, cacheFlag, "", "gradus's cache, absolute")
	if err := flags.Parse(args); err != nil {
		return "", 0, "", err
	}
	switch {
	case flags.NArg() > 0:
		return "", 0, "", fmt.Errorf("it takes only -%s, -%s and -%s, not %q", courseFlag, callFlag, cacheFlag, flags.Args())
	case folder == "" || !filepath.IsAbs(folder):
		return "", 0, "", fmt.Errorf("-%s names the course's folder, absolute, not %q", courseFlag, folder)
	case cache != "" && !filepath.IsAbs(cache):
		return "", 0, "", fmt.Errorf("-%s names gradus's cache, absolute, not %q", cacheFlag, cache)
	case call < 1:
		return "", 0, "", errors.New("-" + callFlag + " names the call by the seq of its start in the journal, from 1")
	}
	return folder, call, cache, nil
}

// Load are the tools of the call numbered call on the course in the folder: its journal read up to
// the call's start, and nothing after it, which gradus may be writing while it is read.
func Load(folder string, call int64, ex Execution) ([]provider.Tool, error) {
	entries, err := journal.ReadThrough(course.JournalPath(folder), call)
	if err != nil {
		return nil, err
	}
	set, err := For(folder, ex, entries)
	return set.Tools, err
}
