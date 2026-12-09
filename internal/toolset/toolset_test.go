package toolset

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

const goal = `{"subject":"Конкурентность в Go","why":"Собеседование","term":"Месяц","finish":["Нахожу гонку"]}`

// newCourse is a course whose journal holds a draft of the goal, shown, and, if confirmed, the
// draft confirmed and the start of the call that builds the route.
func newCourse(t *testing.T, confirmed bool) (store *course.Store, id string, call int64) {
	t.Helper()
	store = course.NewStore(t.TempDir())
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
	tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: started, Name: widget.Goal, Input: json.RawMessage(goal)})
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
	chat := names(widget.Tools())
	store, id, _ := newCourse(t, false)
	entries, err := store.Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	set, err := For(store.Folder(id), Execution{}, entries)
	if err != nil || !slices.Equal(names(set.Tools), chat) || set.Route != nil {
		t.Errorf("For before the goal is confirmed = %v, %v, %v", names(set.Tools), set.Route, err)
	}

	store, id, _ = newCourse(t, true)
	entries, err = store.Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	set, err = For(store.Folder(id), Execution{}, entries)
	if err != nil || !slices.Equal(names(set.Tools), append(chat, route.Name, lesson.Name, lesson.VerdictName, finish.Name, workspace.WriteName, workspace.ReadName, workspace.RunName)) || set.Route == nil {
		t.Errorf("For once the goal is confirmed = %v, %v", names(set.Tools), err)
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
	tools, err := Load(store.Folder(id), started.Seq, Execution{})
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
	tools, err := Load(store.Folder(id), call, Execution{})
	if err != nil || len(tools) != len(widget.Tools())+7 {
		t.Errorf("Load = %v, %v", names(tools), err)
	}
	// Up to an earlier entry, before the goal was confirmed.
	tools, err = Load(store.Folder(id), call-2, Execution{})
	if err != nil || len(tools) != len(widget.Tools()) {
		t.Errorf("Load before the confirmation = %v, %v", names(tools), err)
	}
	if _, err := Load(store.Folder(id), call+1, Execution{}); err == nil {
		t.Error("Load of a call past the journal's end")
	}
	if _, err := Load(filepath.Join(t.TempDir(), "none"), 1, Execution{}); err == nil {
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
	if _, err := For(store.Folder(id), Execution{}, entries); err == nil {
		t.Error("For took a result of no call")
	}
}

func TestTheServerArgsAreReadBack(t *testing.T) {
	args := ServerArgs("/home/a/gradus/courses/2026-12-08-153012-k7f2", 12, "/home/a/.cache/gradus")
	if want := []string{"-course", "/home/a/gradus/courses/2026-12-08-153012-k7f2", "-call", "12", "-cache", "/home/a/.cache/gradus"}; !slices.Equal(args, want) {
		t.Errorf("ServerArgs = %q", args)
	}
	folder, call, cache, err := ParseServerArgs(args)
	if err != nil || folder != "/home/a/gradus/courses/2026-12-08-153012-k7f2" || call != 12 || cache != "/home/a/.cache/gradus" {
		t.Errorf("ParseServerArgs = %q, %d, %q, %v", folder, call, cache, err)
	}
	if _, _, cache, err := ParseServerArgs(ServerArgs("/c", 3, "")); err != nil || cache != "" {
		t.Errorf("no cache: %q, %v", cache, err)
	}
	refused := map[string][]string{
		"no arguments":     nil,
		"no call":          {"-course", "/c"},
		"no course":        {"-call", "3"},
		"a relative path":  {"-course", "c", "-call", "3"},
		"call zero":        {"-course", "/c", "-call", "0"},
		"no number":        {"-course", "/c", "-call", "three"},
		"a flag unknown":   {"-course", "/c", "-call", "3", "-x"},
		"an argument":      {"-course", "/c", "-call", "3", "more"},
		"a relative cache": {"-course", "/c", "-call", "3", "-cache", "cache"},
	}
	for name, args := range refused {
		if _, _, _, err := ParseServerArgs(args); err == nil {
			t.Errorf("%s: ParseServerArgs(%q) took them", name, args)
		}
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
// write_file writes nothing, and with no cache run runs nothing.
func TestTheToolsOfExecutionWorkOnTheCoursesWorkspace(t *testing.T) {
	store, id, call := newCourse(t, true)
	folder := store.Folder(id)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(course.WorkspacePath(folder), "lesson", "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tools, err := Load(folder, call, Execution{})
	if err != nil {
		t.Fatal(err)
	}
	if text, failed := byName(t, tools, workspace.ReadName).Run(context.Background(), json.RawMessage(`{"path":"lesson/main.go"}`)); failed || text != "package main\n" {
		t.Errorf("read_file = %q, %v", text, failed)
	}
	if text, failed := byName(t, tools, workspace.WriteName).Run(context.Background(), json.RawMessage(`{"path":"lesson/main.go","content":""}`)); !failed || !strings.Contains(text, "no lesson is open") {
		t.Errorf("write_file = %q, %v", text, failed)
	}
	if text, failed := byName(t, tools, workspace.RunName).Run(context.Background(), json.RawMessage(`{"command":["go","vet","."],"dir":"lesson"}`)); !failed || !strings.Contains(text, "Nothing is run") {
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

	tools, err := Load(folder, started(), Execution{})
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
	tools, err = Load(folder, started(), Execution{})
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
