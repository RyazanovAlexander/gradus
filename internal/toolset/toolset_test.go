package toolset

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/memory"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// goal is the draft of the goal of the tests' course, which names the kit of the tests.
const goal = `{"subject":"Устный счёт","why":"Считать в уме","term":"Месяц","finish":["Складываю на счётах"],"kit":"` + kittest.ID + `"}`

// newCourse is a course whose journal holds a draft of the goal, shown, and, if confirmed, the
// draft confirmed and the start of the call that builds the route.
func newCourse(t *testing.T, confirmed bool) (store *course.Store, id string, call int64) {
	t.Helper()
	return courseOf(t, goal, confirmed)
}

// courseOf is newCourse with the draft of the goal given.
func courseOf(t *testing.T, draft string, confirmed bool) (store *course.Store, id string, call int64) {
	t.Helper()
	store = course.NewStore(t.TempDir())
	if _, err := token.Load(store.Dir(), t.Errorf); err != nil {
		t.Fatal(err)
	}
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	add := func(by journal.Author, typ string, data any) int64 {
		entry, err := store.Append(created.ID, by, typ, data)
		if err != nil {
			t.Fatal(err)
		}
		return entry.Seq
	}
	started := add(journal.Gradus, "call.started", map[string]any{"cause": 1, "provider": "fake"})
	tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: started, Name: widget.Goal, Input: json.RawMessage(draft)})
	add(journal.Gradus, widget.TypeResult, widget.Result{Call: started, Tool: tool, Text: "shown"})
	add(journal.Gradus, "call.ended", map[string]any{"call": started, "outcome": "answered"})
	if !confirmed {
		return store, created.ID, add(journal.Gradus, "call.started", map[string]any{"cause": 1, "provider": "fake"})
	}
	cause := add(journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: tool})
	return store, created.ID, add(journal.Gradus, "call.started", map[string]any{"cause": cause, "provider": "fake"})
}

func names(tools []provider.Tool) []string {
	out := make([]string, len(tools))
	for i, tool := range tools {
		out[i] = tool.Name
	}
	return out
}

func TestTheChatHasItsToolsUntilTheGoalIsConfirmed(t *testing.T) {
	// The chat's, the memory's and those the caller adds, given the set as the call has it.
	chat := append(names(widget.Tools([]string{kittest.ID})), memory.Name, "more")
	var given []Set
	more := func(entries []journal.Entry, set Set) []provider.Tool {
		if len(entries) == 0 {
			t.Error("the tools added are given no journal")
		}
		given = append(given, set)
		return []provider.Tool{{Name: "more"}}
	}
	store, id, _ := newCourse(t, false)
	entries, err := store.Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	set, err := For(store.Folder(id), Execution{}, kittest.Registry(t).Now(), entries, more)
	if err != nil || !slices.Equal(names(set.Tools), append(slices.Clone(chat), draft.ReadName, draft.WriteName, draft.ShowName)) || set.Route != nil {
		t.Errorf("For before the goal is confirmed = %v, %v, %v", names(set.Tools), set.Route, err)
	}

	store, id, _ = newCourse(t, true)
	entries, err = store.Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	set, err = For(store.Folder(id), Execution{}, kittest.Registry(t).Now(), entries, more)
	if err != nil || !slices.Equal(names(set.Tools), append(chat, route.Name, lesson.Name, lesson.VerdictName, pages.Name, finish.Name, workspace.WriteName, workspace.ReadName, workspace.RunName)) || set.Route == nil {
		t.Errorf("For once the goal is confirmed = %v, %v", names(set.Tools), err)
	}
	if len(given) != 2 || given[0].Route != nil || given[1].Route != set.Route || given[1].Lessons != set.Lessons {
		t.Errorf("the tools added are given the sets %+v", given)
	}
}

func TestTheToolsOfACallShareItsRoute(t *testing.T) {
	store, id, call := newCourse(t, true)
	// A change of an earlier call, in the journal.
	earlier := `{"reason":"r","add":[{"node":"a","title":"A"}]}`
	tool, err := store.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: route.Name, Input: json.RawMessage(earlier)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: tool.Seq, Text: "changed"}); err != nil {
		t.Fatal(err)
	}
	started, err := store.Append(id, journal.Gradus, "call.started", map[string]any{"cause": 1, "provider": "fake"})
	if err != nil {
		t.Fatal(err)
	}
	tools, err := Load(Server{Folder: store.Folder(id), Call: started.Seq}, kittest.Registry(t).Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	run := func(in json.RawMessage) (string, bool) {
		return byName(t, tools, route.Name).Run(context.Background(), in)
	}
	if text, failed := run(json.RawMessage(`{"reason":"r","add":[{"node":"b","title":"B","after":["a"]}]}`)); failed {
		t.Fatalf("a change on the route of the journal failed: %s", text)
	}
	if text, failed := run(json.RawMessage(`{"reason":"r","add":[{"node":"c","title":"C","after":["b"]}]}`)); failed || text != "The route is changed: it has 3 nodes." {
		t.Errorf("a change on the call's earlier change = %q, %v", text, failed)
	}
	if text, failed := run(json.RawMessage(`{"reason":"r","add":[{"node":"b","title":"B"}]}`)); !failed || !strings.Contains(text, "was given before") {
		t.Errorf("a key the call gave, given again = %q, %v", text, failed)
	}
}

func TestLoadReadsTheJournalUpToTheCallAlone(t *testing.T) {
	store, id, call := newCourse(t, true)
	path := course.JournalPath(store.Folder(id))
	// gradus writing the next line while the server reads.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(`{"seq":`); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	tools, err := Load(Server{Folder: store.Folder(id), Call: call}, kittest.Registry(t).Now(), nil)
	if err != nil || len(tools) != len(widget.Tools([]string{kittest.ID}))+9 {
		t.Errorf("Load = %v, %v", names(tools), err)
	}
	// Up to an earlier entry, before the goal was confirmed.
	tools, err = Load(Server{Folder: store.Folder(id), Call: call - 2}, kittest.Registry(t).Now(), nil)
	if err != nil || len(tools) != len(widget.Tools([]string{kittest.ID}))+4 {
		t.Errorf("Load before the confirmation = %v, %v", names(tools), err)
	}
	if _, err := Load(Server{Folder: store.Folder(id), Call: call + 1}, kittest.Registry(t).Now(), nil); err == nil {
		t.Error("Load of a call past the journal's end")
	}
	if _, err := Load(Server{Folder: filepath.Join(t.TempDir(), "none"), Call: 1}, kittest.Registry(t).Now(), nil); err == nil {
		t.Error("Load of no course")
	}
}

func TestForFailsOnAJournalItCannotTrust(t *testing.T) {
	store, id, _ := newCourse(t, true)
	entries, err := store.Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	entries[3].Data = json.RawMessage(`{"tool":99}`)
	if _, err := For(store.Folder(id), Execution{}, kittest.Registry(t).Now(), entries, nil); err == nil {
		t.Error("For took a result of no call")
	}
}

func TestTheServerArgsAreReadBack(t *testing.T) {
	args := Server{Folder: "/home/a/gradus/courses/2026-12-08-153012-k7f2", Call: 12, Gradus: "http://127.0.0.1:8158", Tools: []string{"remember", "run"}}.Args()
	if want := []string{"-course", "/home/a/gradus/courses/2026-12-08-153012-k7f2", "-call", "12", "-gradus", "http://127.0.0.1:8158", "-tools", "remember,run"}; !slices.Equal(args, want) {
		t.Errorf("the arguments are %q", args)
	}
	for _, want := range []Server{
		{Folder: "/home/a/gradus/courses/2026-12-08-153012-k7f2", Call: 12, Gradus: "http://127.0.0.1:8158", Tools: []string{"remember", "run"}},
		{Folder: "/c", Call: 3},
		{Folder: "/c", Call: 3, Gradus: "http://localhost:1/"},
	} {
		if got, err := ParseServerArgs(want.Args()); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("read back it is %+v, %v, want %+v", got, err, want)
		}
	}
	refused := map[string][]string{
		"no arguments":        nil,
		"no call":             {"-course", "/c"},
		"no course":           {"-call", "3"},
		"a relative path":     {"-course", "c", "-call", "3"},
		"call zero":           {"-course", "/c", "-call", "0"},
		"no number":           {"-course", "/c", "-call", "three"},
		"a flag unknown":      {"-course", "/c", "-call", "3", "-x"},
		"an argument":         {"-course", "/c", "-call", "3", "more"},
		"another host":        {"-course", "/c", "-call", "3", "-gradus", "http://example.com:8158"},
		"https":               {"-course", "/c", "-call", "3", "-gradus", "https://127.0.0.1:8158"},
		"no port":             {"-course", "/c", "-call", "3", "-gradus", "http://127.0.0.1"},
		"a path":              {"-course", "/c", "-call", "3", "-gradus", "http://127.0.0.1:8158/api"},
		"a user":              {"-course", "/c", "-call", "3", "-gradus", "http://a@127.0.0.1:8158"},
		"a query":             {"-course", "/c", "-call", "3", "-gradus", "http://127.0.0.1:8158?x"},
		"a fragment":          {"-course", "/c", "-call", "3", "-gradus", "http://127.0.0.1:8158#x"},
		"no address":          {"-course", "/c", "-call", "3", "-gradus", "%"},
		"the cache of before": {"-course", "/c", "-call", "3", "-cache", "/home/a/.cache/gradus"},
	}
	for name, args := range refused {
		if _, err := ParseServerArgs(args); err == nil {
			t.Errorf("%s: ParseServerArgs(%q) took them", name, args)
		}
	}
}

// In gradus itself run reaches the course's container through gradus's own way, given the course by its
// id, the command and the folder cleaned: the kit is that way's to take as it is then.
func TestRunInGradusReachesTheCoursesContainer(t *testing.T) {
	store, id, call := newCourse(t, true)
	folder := store.Folder(id)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	var ran []string
	inGradus := func(_ context.Context, id string, in workspace.RunInput) (container.Result, error) {
		ran = append(ran, fmt.Sprintf("%s %s: %s", id, in.Dir, strings.Join(in.Command, " ")))
		return container.Result{Code: 1, Output: "FAIL\n"}, nil
	}
	entries, err := journal.ReadThrough(course.JournalPath(folder), call)
	if err != nil {
		t.Fatal(err)
	}
	set, err := For(folder, Execution{Run: inGradus, Gradus: "http://127.0.0.1:1"}, kittest.Registry(t).Now(), entries, nil)
	if err != nil {
		t.Fatal(err)
	}
	text, failed := byName(t, set.Tools, workspace.RunName).Run(context.Background(), json.RawMessage(`{"command":["abacus","count","."],"dir":"lesson/."}`))
	if failed || !strings.HasSuffix(text, "abacus count . exited with code 1. Its output:\nFAIL\n") {
		t.Errorf("run = %q, %v", text, failed)
	}
	if want := id + " lesson: abacus count ."; !slices.Equal(ran, []string{want}) {
		t.Errorf("gradus ran %q, want %q", ran, want)
	}
}

// A run of a command the kit's list says only reads makes the verdict that names it one judged by eye, and
// the next call, which reads the journal, is told the node so (DECISIONS.md, entry 32).
func TestAVerdictOnARunThatOnlyReadsIsJudged(t *testing.T) {
	now := kittest.Registry(t).Now()
	now.Kits = slices.Clone(now.Kits)
	for i, kit := range now.Kits {
		if kit.ID == kittest.ID {
			commands := slices.Clone(kit.Commands.Commands)
			commands[0].Reads = true
			now.Kits[i].Commands.Commands = commands
		}
	}
	passes := func(context.Context, string, workspace.RunInput) (container.Result, error) {
		return container.Result{}, nil
	}
	for command, want := range map[string]string{"count": route.Judged, "check": route.Executed} {
		store, id, _ := newCourse(t, true)
		folder := store.Folder(id)
		read := func() Set {
			t.Helper()
			entries, err := store.Entries(id)
			if err != nil {
				t.Fatal(err)
			}
			set, err := For(folder, Execution{Run: passes}, now, entries, nil)
			if err != nil {
				t.Fatal(err)
			}
			return set
		}
		tools := read().Tools
		use := func(name, input string) string {
			t.Helper()
			text, failed := byName(t, tools, name).Run(context.Background(), json.RawMessage(input))
			if failed {
				t.Fatalf("%s = %q", name, text)
			}
			call, err := store.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: name, Input: json.RawMessage(input)})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: call.Seq, Text: text}); err != nil {
				t.Fatal(err)
			}
			return text
		}
		use(route.Name, `{"reason":"r","add":[{"node":"a","title":"A"}]}`)
		use(lesson.Name, `{"node":"a","title":"T","dir":"one","theory":"Теория","task":"Задача"}`)
		_, ran, _ := strings.Cut(use(workspace.RunName, `{"command":["abacus","`+command+`","."],"dir":"one"}`), "Run ")
		run, _, _ := strings.Cut(ran, ":")
		if text := use(lesson.VerdictName, `{"passed":true,"runs":["`+run+`"]}`); !strings.Contains(text, "right, "+want+".") {
			t.Errorf("the verdict on %s = %q, want it %s", command, text, want)
		}
		if got := read().Lessons.Verdicts()["a"]; !got.Passed || got.Mark != want {
			t.Errorf("the next call reads the verdict on %s as %+v, want it %s", command, got, want)
		}
	}
}

// In gradus mcp run asks gradus's own API to run the command, and says what it answered: how the
// command ended, or why it did not run.
func TestRunInTheMCPServerAsksGradus(t *testing.T) {
	store, id, call := newCourse(t, true)
	folder := store.Folder(id)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	var asked []string
	answer := func(w http.ResponseWriter, status int, body string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
	status, body := http.StatusOK, `{"code":0,"output":"ok\n","truncated":false,"timedOut":false}`
	gradus := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		asked = append(asked, r.Method+" "+r.URL.Path+" "+r.Header.Get("Content-Type")+" "+string(raw))
		answer(w, status, body)
	}))
	defer gradus.Close()
	tools, err := Load(Server{Folder: folder, Call: call, Gradus: gradus.URL}, kittest.Registry(t).Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	run := func() (string, bool) {
		return byName(t, tools, workspace.RunName).Run(context.Background(), json.RawMessage(`{"command":["abacus","check","-strict","."],"dir":"lesson/."}`))
	}
	if text, failed := run(); failed || !strings.HasSuffix(text, "abacus check -strict . exited with code 0. Its output:\nok\n") {
		t.Errorf("run = %q, %v", text, failed)
	}
	if want := "POST /api/courses/" + id + `/run application/json {"command":["abacus","check","-strict","."],"dir":"lesson"}`; !slices.Equal(asked, []string{want}) {
		t.Errorf("gradus was asked %q, want %q", asked, want)
	}
	for _, refusal := range []struct {
		status    int
		body, why string
	}{
		{http.StatusConflict, `{"error":"the course's environment is not built yet"}`, "Nothing is run: the course's environment is not built yet."},
		{http.StatusInternalServerError, `not JSON`, "Nothing is run: gradus answered 500 Internal Server Error."},
		{http.StatusOK, `not JSON`, "Nothing is run: gradus's answer is no run's"},
	} {
		status, body = refusal.status, refusal.body
		if text, failed := run(); !failed || !strings.HasPrefix(text, refusal.why) {
			t.Errorf("an answer %d %s: run = %q, %v", refusal.status, refusal.body, text, failed)
		}
	}
	gradus.Close()
	if text, failed := run(); !failed || !strings.Contains(text, "gradus, which runs it, did not answer") {
		t.Errorf("with no gradus: run = %q, %v", text, failed)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Remote(gradus.URL, folder)(ctx, "lesson", []string{"abacus", "count"}); !errors.Is(err, context.Canceled) {
		t.Errorf("a run whose call ended = %v", err)
	}
}

// byName is the tool of the name among tools.
func byName(t *testing.T, tools []provider.Tool, name string) provider.Tool {
	t.Helper()
	for _, tool := range tools {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("no tool %s among %v", name, names(tools))
	return provider.Tool{}
}

// The tools of execution of a call work on the course's workspace/; with no lesson open
// write_file writes nothing, and with no way to the course's container run runs nothing.
func TestTheToolsOfExecutionWorkOnTheCoursesWorkspace(t *testing.T) {
	store, id, call := newCourse(t, true)
	folder := store.Folder(id)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(course.WorkspacePath(folder), "lesson", "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tools, err := Load(Server{Folder: folder, Call: call}, kittest.Registry(t).Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if text, failed := byName(t, tools, workspace.ReadName).Run(context.Background(), json.RawMessage(`{"path":"lesson/main.go"}`)); failed || !strings.HasSuffix(text, ", page 1 of 1:\npackage main\n") {
		t.Errorf("read_file = %q, %v", text, failed)
	}
	if text, failed := byName(t, tools, workspace.WriteName).Run(context.Background(), json.RawMessage(`{"path":"lesson/main.go","content":""}`)); !failed || !strings.Contains(text, "no lesson is open") {
		t.Errorf("write_file = %q, %v", text, failed)
	}
	if text, failed := byName(t, tools, workspace.RunName).Run(context.Background(), json.RawMessage(`{"command":["abacus","count","."],"dir":"lesson"}`)); !failed || !strings.Contains(text, "Nothing is run") {
		t.Errorf("run = %q, %v", text, failed)
	}
}

// A lesson the call opens is open for the call's later writes; one the journal holds, before the
// call, is open from its start; a change of the route that removes its node closes it.
func TestTheToolsOfACallShareItsLesson(t *testing.T) {
	store, id, call := newCourse(t, true)
	folder := store.Folder(id)
	appendCall := func(name, input string) {
		t.Helper()
		tool, err := store.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: name, Input: json.RawMessage(input)})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: tool.Seq, Text: "done"}); err != nil {
			t.Fatal(err)
		}
	}
	started := func() int64 {
		t.Helper()
		entry, err := store.Append(id, journal.Gradus, "call.started", map[string]any{"cause": 1, "provider": "fake"})
		if err != nil {
			t.Fatal(err)
		}
		return entry.Seq
	}
	appendCall(route.Name, `{"reason":"r","add":[{"node":"a","title":"A"},{"node":"b","title":"B"}]}`)

	tools, err := Load(Server{Folder: folder, Call: started()}, kittest.Registry(t).Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	write := func(in json.RawMessage) (string, bool) {
		return byName(t, tools, workspace.WriteName).Run(context.Background(), in)
	}
	if text, failed := write(json.RawMessage(`{"path":"one/main.go","content":"package one\n"}`)); !failed || !strings.Contains(text, "no lesson is open") {
		t.Fatalf("write_file before a lesson = %q, %v", text, failed)
	}
	open := `{"node":"a","title":"T","dir":"one","theory":"Теория","task":"Задача"}`
	if text, failed := byName(t, tools, lesson.Name).Run(context.Background(), json.RawMessage(open)); failed {
		t.Fatalf("start_lesson = %q", text)
	}
	if text, failed := write(json.RawMessage(`{"path":"one/main.go","content":"package one\n"}`)); failed {
		t.Fatalf("write_file in the lesson the call opened = %q", text)
	}
	if data, err := os.ReadFile(filepath.Join(course.WorkspacePath(folder), "one", "main.go")); err != nil || string(data) != "package one\n" {
		t.Fatalf("the file is %q, %v", data, err)
	}

	// The lesson in the journal, before the next call.
	appendCall(lesson.Name, open)
	tools, err = Load(Server{Folder: folder, Call: started()}, kittest.Registry(t).Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if text, failed := byName(t, tools, workspace.WriteName).Run(context.Background(), json.RawMessage(`{"path":"one/test.go","content":""}`)); failed {
		t.Fatalf("write_file in the lesson of the journal = %q", text)
	}
	// A verdict is on the call's lesson and names the call's runs alone: this call ran none.
	verdict := func(in json.RawMessage) (string, bool) {
		return byName(t, tools, lesson.VerdictName).Run(context.Background(), in)
	}
	if text, failed := verdict(json.RawMessage(`{"passed":true,"runs":["run-0123456789abcdef"]}`)); !failed || !strings.Contains(text, "no run of this call") {
		t.Errorf("give_verdict on a run of no call = %q, %v", text, failed)
	}
	if text, failed := verdict(json.RawMessage(`{"passed":false,"runs":[]}`)); failed || !strings.Contains(text, "wrong, judged") {
		t.Errorf("give_verdict judged = %q, %v", text, failed)
	}
	if _, failed := byName(t, tools, route.Name).Run(context.Background(), json.RawMessage(`{"reason":"r","remove":["a"]}`)); failed {
		t.Fatal("the node is not removed")
	}
	if text, failed := byName(t, tools, workspace.WriteName).Run(context.Background(), json.RawMessage(`{"path":"one/test.go","content":""}`)); !failed || !strings.Contains(text, "no lesson is open") {
		t.Errorf("write_file once the lesson's node is removed = %q, %v", text, failed)
	}
	if text, failed := byName(t, tools, lesson.Name).Run(context.Background(), json.RawMessage(`{"node":"b","title":"T","dir":"one/two","theory":"Т","task":"З"}`)); !failed || !strings.Contains(text, "earlier lesson") {
		t.Errorf("start_lesson in the folder of the journal's lesson = %q, %v", text, failed)
	}
}

// What the tutor saw of the open lesson's files in earlier calls, and what the learner's checks gave it,
// the journal holds: a file as it was then is written over with no reading of it, one that has changed
// since, or that no result says was seen, is not (DECISIONS.md, entry 38).
func TestAWriteKnowsWhatEarlierCallsSaw(t *testing.T) {
	store, id, call := newCourse(t, true)
	folder := store.Folder(id)
	add := func(by journal.Author, typ string, data any) int64 {
		t.Helper()
		entry, err := store.Append(id, by, typ, data)
		if err != nil {
			t.Fatal(err)
		}
		return entry.Seq
	}
	called := func(name string, input map[string]any) int64 {
		t.Helper()
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		return add(journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: name, Input: raw})
	}
	result := func(tool int64, text string, failed bool) {
		t.Helper()
		add(journal.Gradus, widget.TypeResult, widget.Result{Call: call, Tool: tool, Text: text, Failed: failed})
	}
	wrote := func(path, content string, failed bool) {
		t.Helper()
		result(called(workspace.WriteName, map[string]any{"path": path, "content": content}), "said", failed)
	}
	load := func() []provider.Tool {
		t.Helper()
		call = add(journal.Gradus, "call.started", map[string]any{"cause": 1, "provider": "fake"})
		tools, err := Load(Server{Folder: folder, Call: call}, kittest.Registry(t).Now(), nil)
		if err != nil {
			t.Fatal(err)
		}
		return tools
	}
	result(called(route.Name, map[string]any{"reason": "r", "add": []map[string]string{{"node": "a", "title": "A"}}}), "done", false)
	opened := called(lesson.Name, map[string]any{"node": "a", "title": "T", "dir": "one", "theory": "Т", "task": "З"})
	result(opened, "done", false)

	long := strings.Repeat("a line of the file\n", 3000)
	files := map[string]string{
		"wrote": "tutor's", "edited": "learner's", "unseen": "learner's", "handed": "learner's", "refused": "learner's",
		"lost": "tutor's", "long": long, "late": "second",
	}
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "one"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(course.WorkspacePath(folder), "one", name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	wrote("one/wrote", "tutor's", false)
	wrote("one/edited", "tutor's", false)
	// Written by the learner, handed in, and a write of the tutor's after it refused.
	add(journal.Learner, lesson.TypeChecked, lesson.Checked{Lesson: opened, Snapshot: workspace.Snapshot{Files: []workspace.Text{{Path: "one/handed", Text: "learner's"}}}})
	wrote("one/handed", "tutor's", true)
	wrote("one/refused", "learner's", true)
	// A write whose result never came, and two whose results came in another order.
	called(workspace.WriteName, map[string]any{"path": "one/lost", "content": "tutor's"})
	first := called(workspace.WriteName, map[string]any{"path": "one/late", "content": "first"})
	second := called(workspace.WriteName, map[string]any{"path": "one/late", "content": "second"})
	result(second, "said", false)
	result(first, "said", false)
	// A long file, a page a call.
	for page := 1; page <= 2; page++ {
		read := map[string]any{"path": "one/long", "page": page}
		raw, err := json.Marshal(read)
		if err != nil {
			t.Fatal(err)
		}
		text, failed := byName(t, load(), workspace.ReadName).Run(context.Background(), raw)
		if failed {
			t.Fatal(text)
		}
		result(called(workspace.ReadName, read), text, false)
	}

	tools := load()
	for name, why := range map[string]string{
		"wrote": "", "handed": "", "lost": "", "late": "", "long": "", "new": "",
		"edited": "has changed since", "unseen": "have not seen", "refused": "have not seen",
	} {
		text, failed := byName(t, tools, workspace.WriteName).Run(context.Background(), json.RawMessage(`{"path":"one/`+name+`","content":"next"}`))
		if failed != (why != "") || !strings.Contains(text, why) {
			t.Errorf("%s: %q, failed %v, want %q", name, text, failed, why)
		}
	}
}

// The course's kit is the one its goal names, and run runs its commands, for its limit; a goal
// that names no kit — confirmed before the kits — or a kit of no gradus leaves the course with
// no kit and no run (DECISIONS.md, entry 41).
func TestRunRunsTheCommandsOfTheCoursesKit(t *testing.T) {
	abacus, ok := kits.Find(kittest.Kits(t), kittest.ID)
	if !ok {
		t.Fatal("no kit of the tests")
	}
	store, id, call := newCourse(t, true)
	entries, err := journal.ReadThrough(course.JournalPath(store.Folder(id)), call)
	if err != nil {
		t.Fatal(err)
	}
	set, err := For(store.Folder(id), Execution{}, kittest.Registry(t).Now(), entries, nil)
	if err != nil || set.Kit.Standing != kits.Ready || set.Kit.Kit.ID != kittest.ID {
		t.Fatalf("the course's kit is %v, %v", set.Kit, err)
	}
	if run := byName(t, set.Tools, workspace.RunName); !strings.Contains(run.Description, abacus.Commands.String()) ||
		!strings.Contains(run.Description, "killed after 30s") {
		t.Errorf("run is %q", run.Description)
	}
	for name, draft := range map[string]string{
		"no kit":         `{"subject":"S","why":"W","term":"T","finish":["F"]}`,
		"a kit of none":  `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"slide-rule"}`,
		"the tests' kit": goal,
	} {
		store, id, call := courseOf(t, draft, true)
		entries, err := journal.ReadThrough(course.JournalPath(store.Folder(id)), call)
		if err != nil {
			t.Fatal(err)
		}
		// The binary's kits alone: the kit of the tests is not among them.
		set, err := For(store.Folder(id), Execution{}, kits.NewRegistry(kits.Builtin, "").Now(), entries, nil)
		if err != nil || set.Kit.Standing == kits.Ready || set.Route == nil || slices.Contains(names(set.Tools), workspace.RunName) {
			t.Errorf("%s: the course's kit is %v, its tools %v, %v", name, set.Kit, names(set.Tools), err)
		}
	}
}

// gradus's MCP server serves the tools the call was given, whatever has become of the course's kit in
// the moment between (DECISIONS.md, entry 45): an engine that held others would be stopped. One the kit
// no longer gives refuses, with why; one it gives since is left out.
func TestTheServerServesTheToolsOfTheCall(t *testing.T) {
	store, id, call := newCourse(t, true)
	folder := store.Folder(id)
	all, none := kittest.Registry(t).Now(), kits.NewRegistry(kits.Builtin, "").Now()
	names := func(tools []provider.Tool) []string {
		var names []string
		for _, tool := range tools {
			names = append(names, tool.Name)
		}
		return names
	}
	given := func(now kits.Snapshot) []string {
		t.Helper()
		tools, err := Load(Server{Folder: folder, Call: call}, now, nil)
		if err != nil {
			t.Fatal(err)
		}
		return names(tools)
	}
	with, without := given(all), given(none)
	if !slices.Contains(with, workspace.RunName) || slices.Contains(without, workspace.RunName) {
		t.Fatalf("the tools are %v with the kit and %v without", with, without)
	}
	tools, err := Load(Server{Folder: folder, Call: call, Tools: with}, none, nil)
	if err != nil || !slices.Equal(names(tools), with) {
		t.Fatalf("the kit gone since, the tools are %v, %v, want %v", names(tools), err, with)
	}
	run := byName(t, tools, workspace.RunName)
	const why = `the goal confirmed last names the kit "abacus", which this gradus does not have`
	if text, failed := run.Run(t.Context(), json.RawMessage(`{"command":["abacus","count","."],"dir":"."}`)); !failed || !strings.Contains(text, why) || !strings.Contains(run.Description, why) {
		t.Errorf("the kit gone since, run says %q, %v; it is described as %q", text, failed, run.Description)
	}
	if tools, err := Load(Server{Folder: folder, Call: call, Tools: without}, all, nil); err != nil || !slices.Equal(names(tools), without) {
		t.Errorf("the kit there since, the tools are %v, %v, want %v", names(tools), err, without)
	}
}
