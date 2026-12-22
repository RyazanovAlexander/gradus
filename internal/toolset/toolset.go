// Package toolset is the tools of a call of the model (DECISIONS.md, entry 32): which the call has,
// and the state they share, built from the course's journal. From the opening on they are the
// chat's, remember, on the course's memory (entry 43), and those the caller adds, More; once the
// course's goal is confirmed, change_route too, on the route as the journal leaves it,
// start_lesson, on the lessons the journal holds, give_verdict, on the open lesson and the runs of
// the call, show_page, the page of the open lesson (entry 24), propose_finish, on the route (entry
// 34), and the tools of execution, write_file, read_file and run, on the course's workspace/, run's
// commands in the course's container (entry 35).
//
// The tools of a call share its state: a change of the route is checked against the graph that the
// call's earlier changes left, a lesson is opened on a node of that graph, and write_file writes in
// the folder of the lesson open when it writes, which the call may have opened itself. In an API's
// loop the tools run in gradus, built here from the journal the tutor reads for the call, and run
// reaches the course's container through gradus's own containers. On an engine they run in
// gradus's MCP server, `gradus mcp`, which the engine starts with the course's folder, the call and
// gradus's own address, ServerArgs: the server reads the journal once, up to the call's start,
// reading only, builds the same tools here, and keeps what they do in its memory, which lives as
// long as the call; its run asks gradus, at that address, to run the command in the course's
// container (Remote). gradus alone writes the journal and keeps the containers. The address is
// given by the arguments, since the engine starts the server with an environment of its own.
package toolset

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strconv"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/memory"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// Set is the tools of a call, and the route and the lessons they work on: nil until the goal is
// confirmed. They are the ones the journal leaves when the call starts, until the call's tools
// change them. Kit is the course's kit, the one its goal confirmed last names (DECISIONS.md, entry
// 41): nil until the goal is confirmed, and while that goal names no kit this gradus has.
type Set struct {
	Tools   []provider.Tool
	Route   *route.Graph
	Lessons *lesson.Lessons
	Kit     *kits.Kit
}

// More are the tools a caller adds to those of a call, built on the same journal and on the set, whose
// route and lessons are nil until the goal is confirmed: the tutor's search of the journal, which
// tells a lesson as the context of a call tells it (package tutor). They follow remember. A nil More
// adds none.
type More func(entries []journal.Entry, set Set) []provider.Tool

// of are the tools more adds.
func (more More) of(entries []journal.Entry, set Set) []provider.Tool {
	if more == nil {
		return nil
	}
	return more(entries, set)
}

// Containers runs a command of the model in the container of the course with the id, from its
// kit's image, on its workspace/, in the folder dir of it, for at most limit: *container.Manager is
// it.
type Containers interface {
	Exec(ctx context.Context, id string, kit kits.Kit, workspace, dir string, argv []string, limit time.Duration) (container.Result, error)
}

// Execution is how run reaches the course's container: in gradus itself, its Containers; in gradus
// mcp, gradus's own address, Gradus, `http://127.0.0.1:PORT`, whose API runs the command. With
// neither, run is refused.
type Execution struct {
	Containers Containers
	Gradus     string
}

// exec is how run of the course in the folder, of the kit, reaches its container, nil if it does
// not; in gradus itself a command runs in the container of the kit's image for at most the kit's
// limit, and through gradus's API in the container and for the limit gradus gives it.
func (ex Execution) exec(folder string, kit kits.Kit) workspace.Exec {
	id := filepath.Base(folder)
	switch {
	case ex.Containers != nil:
		work := course.WorkspacePath(folder)
		return func(ctx context.Context, dir string, argv []string) (container.Result, error) {
			return ex.Containers.Exec(ctx, id, kit, work, dir, argv, kit.Commands.Limit)
		}
	case ex.Gradus != "":
		return Remote(ex.Gradus, id)
	}
	return nil
}

// For are the tools of a call on the course in the folder, whose journal holds the entries, up to
// the call's start: the chat's, remember on the memory the journal leaves, those more adds, and
// once the goal is confirmed change_route on the route the journal leaves, start_lesson on the
// lessons it holds, give_verdict on the open lesson and the runs of the call, show_page on the open
// lesson, propose_finish on the route, and write_file, read_file and run on the course's workspace/,
// whose work ends with the context each is run in, the call's. write_file writes in the folder of the
// lesson open when it writes. The draft of the goal names one of the kits, all, and run runs the
// commands of the course's kit, its list and its limit: with no kit, as with a kit of no command, the
// call has no run (DECISIONS.md, entry 41).
func For(folder string, ex Execution, all []kits.Kit, entries []journal.Entry, more More) (Set, error) {
	widgets, err := widget.Read(entries)
	if err != nil {
		return Set{}, err
	}
	notes, err := memory.Read(entries)
	if err != nil {
		return Set{}, err
	}
	tools := append(widget.Tools(kits.IDs(all)), notes.Tool())
	if !widgets.Confirmed() {
		return Set{Tools: append(tools, more.of(entries, Set{})...)}, nil
	}
	graph, err := route.Read(entries)
	if err != nil {
		return Set{}, err
	}
	lessons, err := lesson.Read(entries, graph)
	if err != nil {
		return Set{}, err
	}
	var kit *kits.Kit
	var found kits.Kit
	if id, ok := widgets.Kit(); ok {
		if found, ok = kits.Find(all, id); ok {
			kit = &found
		}
	}
	files := workspace.New(workspace.Env{
		Workspace: course.WorkspacePath(folder),
		Lesson:    lessons.Dir,
		Exec:      ex.exec(folder, found),
		Commands:  found.Commands,
	})
	set := Set{Route: graph, Lessons: lessons, Kit: kit}
	tools = append(tools, more.of(entries, set)...)
	set.Tools = append(append(tools, graph.Tool(), lessons.Tool(course.WorkspacePath(folder)), lessons.VerdictTool(files.Ran), pages.Tool(lessons), finish.Tool(graph)), files.Tools()...)
	return set, nil
}

// The flags of gradus's MCP server: the course's folder, the seq of the call's start, and gradus's
// own address.
const (
	courseFlag = "course"
	callFlag   = "call"
	gradusFlag = "gradus"
)

// ServerArgs are the arguments gradus's MCP server is started with for a call: the course's folder,
// absolute, the seq of the call's call.started, and gradus's own address, or empty.
func ServerArgs(folder string, call int64, gradus string) []string {
	return []string{"-" + courseFlag, folder, "-" + callFlag, strconv.FormatInt(call, 10), "-" + gradusFlag, gradus}
}

// ParseServerArgs reads the arguments ServerArgs gives, the course and the call required, and
// nothing else; gradus's address, if given, is http:// and a host and port of the loopback.
func ParseServerArgs(args []string) (folder string, call int64, gradus string, err error) {
	flags := flag.NewFlagSet("mcp", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&folder, courseFlag, "", "the course's folder, absolute")
	flags.Int64Var(&call, callFlag, 0, "the seq of the call's start in the course's journal")
	flags.StringVar(&gradus, gradusFlag, "", "gradus's own address, http://127.0.0.1:PORT")
	if err := flags.Parse(args); err != nil {
		return "", 0, "", err
	}
	switch {
	case flags.NArg() > 0:
		return "", 0, "", fmt.Errorf("it takes only -%s, -%s and -%s, not %q", courseFlag, callFlag, gradusFlag, flags.Args())
	case folder == "" || !filepath.IsAbs(folder):
		return "", 0, "", fmt.Errorf("-%s names the course's folder, absolute, not %q", courseFlag, folder)
	case gradus != "" && !loopback(gradus):
		return "", 0, "", fmt.Errorf("-%s names gradus's own address, http://127.0.0.1:PORT, not %q", gradusFlag, gradus)
	case call < 1:
		return "", 0, "", errors.New("-" + callFlag + " names the call by the seq of its start in the journal, from 1")
	}
	return folder, call, gradus, nil
}

// loopback says whether address is gradus's own as it gives it: http://, an address of the loopback
// or localhost and a port, and nothing else.
func loopback(address string) bool {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" || u.Port() == "" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	return u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost"
}

// Load are the tools of the call numbered call on the course in the folder: its journal read up to
// the call's start, and nothing after it, which gradus may be writing while it is read; the kits,
// all, are those a course may take, and more adds its own, as For has them.
func Load(folder string, call int64, ex Execution, all []kits.Kit, more More) ([]provider.Tool, error) {
	entries, err := journal.ReadThrough(course.JournalPath(folder), call)
	if err != nil {
		return nil, err
	}
	set, err := For(folder, ex, all, entries, more)
	return set.Tools, err
}
