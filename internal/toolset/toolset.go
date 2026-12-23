// Package toolset is the tools of a call of the model (DECISIONS.md, entry 32): which the call has,
// and the state they share, built from the course's journal. From the opening on they are the
// chat's, remember, on the course's memory (entry 43), those the caller adds, More, and read_kit,
// write_kit and show_kit, on the drafts of kits in the course's folder (entry 45), which a course on a kit of the
// binary has no more; once the course's goal is confirmed, change_route too, on the route as the
// journal leaves it, start_lesson, on the lessons the journal holds, give_verdict, on the open lesson and the runs of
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
// given by the arguments, since the engine starts the server with an environment of its own; the token
// gradus asks for is in neither, but in its file, beside the course's folder (entry 46).
package toolset

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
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
// change them. Kit is the course's kit, the one its goal confirmed last names, as the call's kits have
// it (DECISIONS.md, entries 41 and 45): kits.NoKit until the goal is confirmed; it is one the call may
// use only when it is kits.Ready.
type Set struct {
	Tools   []provider.Tool
	Route   *route.Graph
	Lessons *lesson.Lessons
	Kit     kits.Named
}

// WritesKits says whether the call has the tools that write a kit: before the goal, and on a course of
// no kit or of one of the learner's own (DECISIONS.md, entry 45).
func (s Set) WritesKits() bool {
	return s.Kit.Standing != kits.Ready || s.Kit.Kit.Own()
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

// Execution is how run reaches the course's container: in gradus itself, Run, which runs a command of
// the model in the course with the id, (*tutor.Tutor).Run; in gradus mcp, gradus's own address, Gradus,
// `http://127.0.0.1:PORT`, whose API runs the command by the same Run. Either takes the course's kit
// as it is when the command comes, not as the call began with it, and checks the command against its
// list again (DECISIONS.md, entry 45). With neither, run is refused.
type Execution struct {
	Run    func(ctx context.Context, id string, in workspace.RunInput) (container.Result, error)
	Gradus string
}

// exec is how run of the course in the folder reaches its container, nil if it does not.
func (ex Execution) exec(folder string) workspace.Exec {
	id := filepath.Base(folder)
	switch {
	case ex.Run != nil:
		return func(ctx context.Context, dir string, argv []string) (container.Result, error) {
			return ex.Run(ctx, id, workspace.RunInput{Command: argv, Dir: dir})
		}
	case ex.Gradus != "":
		return Remote(ex.Gradus, folder)
	}
	return nil
}

// For are the tools of a call on the course in the folder, whose journal holds the entries, up to
// the call's start: the chat's, remember on the memory the journal leaves, those more adds, and
// once the goal is confirmed change_route on the route the journal leaves, start_lesson on the
// lessons it holds, give_verdict on the open lesson and the runs of the call, show_page on the open
// lesson, propose_finish on the route, and write_file, read_file and run on the course's workspace/,
// whose work ends with the context each is run in, the call's. write_file writes in the folder of the
// lesson open when it writes. The draft of the goal names one of the kits a course may take, as now has
// them, and run runs the commands of the course's kit, its list and its limit: with no kit that is
// kits.Ready, as with a kit of no command, the call has no run (DECISIONS.md, entries 41 and 45). The
// tools that write a kit are given until the goal is confirmed, and after it unless the course is on a
// kit of the binary.
func For(folder string, ex Execution, now kits.Snapshot, entries []journal.Entry, more More) (Set, error) {
	widgets, err := widget.Read(entries)
	if err != nil {
		return Set{}, err
	}
	notes, err := memory.Read(entries)
	if err != nil {
		return Set{}, err
	}
	tools := append(widget.Tools(kits.IDs(now.Kits)), notes.Tool())
	if !widgets.Confirmed() {
		return Set{Tools: slices.Concat(tools, more.of(entries, Set{}), draft.Tools(kits.NewDrafts(folder, now)))}, nil
	}
	graph, err := route.Read(entries)
	if err != nil {
		return Set{}, err
	}
	lessons, err := lesson.Read(entries, graph)
	if err != nil {
		return Set{}, err
	}
	seen, err := seenBefore(entries, lessons)
	if err != nil {
		return Set{}, err
	}
	id, _ := widgets.Kit()
	named := now.Named(id)
	files := workspace.New(workspace.Env{
		Workspace: course.WorkspacePath(folder),
		Lesson:    lessons.Dir,
		Exec:      ex.exec(folder),
		Commands:  named.Kit.Commands,
		Seen:      seen,
	})
	set := Set{Route: graph, Lessons: lessons, Kit: named}
	tools = append(tools, more.of(entries, set)...)
	if set.WritesKits() {
		tools = append(tools, draft.Tools(kits.NewDrafts(folder, now))...)
	}
	set.Tools = append(append(tools, graph.Tool(), lessons.Tool(course.WorkspacePath(folder)), lessons.VerdictTool(files.Ran), pages.Tool(lessons), finish.Tool(graph)), files.Tools()...)
	return set, nil
}

// seenBefore is what the tutor saw of the files of the open lesson before the call, by the journal
// (DECISIONS.md, entry 38): those its earlier calls wrote and read, and those the learner's checks gave
// it, whose text the context of a call holds whole while the lesson is the current one. With no lesson
// open it is nothing: a lesson the call opens has a new folder. A call is taken where it stands, by its
// result, which the provider may give in another order; one that failed shows nothing. Of a write
// whose result never came the tutor knows its own words, and a file that holds others is another version.
func seenBefore(entries []journal.Entry, lessons *lesson.Lessons) (*workspace.Seen, error) {
	seen := workspace.NewSeen()
	open, ok := lessons.Open()
	if !ok {
		return seen, nil
	}
	first := sort.Search(len(entries), func(i int) bool { return entries[i].Seq >= open.Seq })
	results := map[int64]widget.Result{}
	for _, entry := range entries[first:] {
		if entry.Type != widget.TypeResult {
			continue
		}
		var data widget.Result
		if err := json.Unmarshal(entry.Data, &data); err != nil {
			return nil, fmt.Errorf("the journal's entry %d: %w", entry.Seq, err)
		}
		results[data.Tool] = data
	}
	for _, entry := range entries[first:] {
		switch entry.Type {
		case widget.TypeTool:
			var data widget.ToolCall
			if err := json.Unmarshal(entry.Data, &data); err != nil {
				return nil, fmt.Errorf("the journal's entry %d: %w", entry.Seq, err)
			}
			if result := results[entry.Seq]; !result.Failed {
				seen.Called(data.Name, data.Input, result.Text)
			}
		case lesson.TypeChecked:
			var data lesson.Checked
			if err := json.Unmarshal(entry.Data, &data); err != nil {
				return nil, fmt.Errorf("the journal's entry %d: %w", entry.Seq, err)
			}
			for _, file := range data.Files {
				seen.Given(file.Path, file.Text)
			}
		}
	}
	return seen, nil
}

// The flags of gradus's MCP server: the course's folder, the seq of the call's start, and gradus's
// own address.
const (
	courseFlag = "course"
	callFlag   = "call"
	gradusFlag = "gradus"
	toolsFlag  = "tools"
)

// Server is what gradus's MCP server is started with for a call: the course's folder, absolute; Call,
// the seq of the call's call.started; Gradus, gradus's own address, or empty; and Tools, the names of
// the tools the call was given, which the server serves, whatever has become of the course's kit since
// — an engine is stopped if it holds others —; none for all that the journal gives.
type Server struct {
	Folder string
	Call   int64
	Gradus string
	Tools  []string
}

// Args are the arguments the server is started with.
func (s Server) Args() []string {
	args := []string{"-" + courseFlag, s.Folder, "-" + callFlag, strconv.FormatInt(s.Call, 10), "-" + gradusFlag, s.Gradus}
	if len(s.Tools) > 0 {
		args = append(args, "-"+toolsFlag, strings.Join(s.Tools, ","))
	}
	return args
}

// ParseServerArgs reads the arguments Server.Args gives, the course and the call required, and
// nothing else; gradus's address, if given, is http:// and a host and port of the loopback.
func ParseServerArgs(args []string) (Server, error) {
	var s Server
	var tools string
	flags := flag.NewFlagSet("mcp", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&s.Folder, courseFlag, "", "the course's folder, absolute")
	flags.Int64Var(&s.Call, callFlag, 0, "the seq of the call's start in the course's journal")
	flags.StringVar(&s.Gradus, gradusFlag, "", "gradus's own address, http://127.0.0.1:PORT")
	flags.StringVar(&tools, toolsFlag, "", "the names of the call's tools, with commas between them")
	if err := flags.Parse(args); err != nil {
		return Server{}, err
	}
	switch {
	case flags.NArg() > 0:
		return Server{}, fmt.Errorf("it takes only -%s, -%s, -%s and -%s, not %q", courseFlag, callFlag, gradusFlag, toolsFlag, flags.Args())
	case s.Folder == "" || !filepath.IsAbs(s.Folder):
		return Server{}, fmt.Errorf("-%s names the course's folder, absolute, not %q", courseFlag, s.Folder)
	case s.Gradus != "" && !loopback(s.Gradus):
		return Server{}, fmt.Errorf("-%s names gradus's own address, http://127.0.0.1:PORT, not %q", gradusFlag, s.Gradus)
	case s.Call < 1:
		return Server{}, errors.New("-" + callFlag + " names the call by the seq of its start in the journal, from 1")
	}
	if tools != "" {
		s.Tools = strings.Split(tools, ",")
	}
	return s, nil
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

// Load are the tools of the server's call: the journal of its course read up to the call's start, and
// nothing after it, which gradus may be writing while it is read; now are the kits, and more adds its
// own, as For has them. They are the ones the call was given, by their names: gradus built them from
// the kits a moment before, and one of the learner's own may have been confirmed or changed since
// (DECISIONS.md, entry 45). A tool of now alone is left out, and one the call has and now does not
// give is there and refuses, with why.
func Load(s Server, now kits.Snapshot, more More) ([]provider.Tool, error) {
	entries, err := journal.ReadThrough(course.JournalPath(s.Folder), s.Call)
	if err != nil {
		return nil, err
	}
	set, err := For(s.Folder, Execution{Gradus: s.Gradus}, now, entries, more)
	if err != nil || len(s.Tools) == 0 {
		return set.Tools, err
	}
	tools := make([]provider.Tool, 0, len(s.Tools))
	for _, name := range s.Tools {
		at := slices.IndexFunc(set.Tools, func(tool provider.Tool) bool { return tool.Name == name })
		if at < 0 {
			tools = append(tools, gone(name, set.Kit))
			continue
		}
		tools = append(tools, set.Tools[at])
	}
	return tools, nil
}

// gone is a tool of the call that the kits, as they are by now, do not give it.
func gone(name string, kit kits.Named) provider.Tool {
	why := kit.Why()
	if why == "" {
		why = "the course's kit is another version than the one the call began with, and has no such tool"
	}
	return provider.Tool{
		Name:        name,
		Description: "Nothing is done by this tool now: " + why + ".",
		Schema:      json.RawMessage(`{"type":"object"}`),
		Run: func(context.Context, json.RawMessage) (string, bool) {
			return "Nothing is done: " + why + ".", true
		},
	}
}
