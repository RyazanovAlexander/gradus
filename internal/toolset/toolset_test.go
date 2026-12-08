package toolset

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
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
	set, err := For(entries)
	if err != nil || !slices.Equal(names(set.Tools), chat) || set.Route != nil {
		t.Errorf("For before the goal is confirmed = %v, %v, %v", names(set.Tools), set.Route, err)
	}

	store, id, _ = newCourse(t, true)
	entries, err = store.Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	set, err = For(entries)
	if err != nil || !slices.Equal(names(set.Tools), append(chat, route.Name)) || set.Route == nil {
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
	tools, err := Load(store.Folder(id), started.Seq)
	if err != nil {
		t.Fatal(err)
	}
	run := tools[len(tools)-1].Run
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
	tools, err := Load(store.Folder(id), call)
	if err != nil || len(tools) != len(widget.Tools())+1 {
		t.Errorf("Load = %v, %v", names(tools), err)
	}
	// Up to an earlier entry, before the goal was confirmed.
	tools, err = Load(store.Folder(id), call-2)
	if err != nil || len(tools) != len(widget.Tools()) {
		t.Errorf("Load before the confirmation = %v, %v", names(tools), err)
	}
	if _, err := Load(store.Folder(id), call+1); err == nil {
		t.Error("Load of a call past the journal's end")
	}
	if _, err := Load(filepath.Join(t.TempDir(), "none"), 1); err == nil {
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
	if _, err := For(entries); err == nil {
		t.Error("For took a result of no call")
	}
}

func TestTheServerArgsAreReadBack(t *testing.T) {
	args := ServerArgs("/home/a/gradus/courses/2026-12-08-153012-k7f2", 12)
	if want := []string{"-course", "/home/a/gradus/courses/2026-12-08-153012-k7f2", "-call", "12"}; !slices.Equal(args, want) {
		t.Errorf("ServerArgs = %q", args)
	}
	folder, call, err := ParseServerArgs(args)
	if err != nil || folder != "/home/a/gradus/courses/2026-12-08-153012-k7f2" || call != 12 {
		t.Errorf("ParseServerArgs = %q, %d, %v", folder, call, err)
	}
	refused := map[string][]string{
		"no arguments":    nil,
		"no call":         {"-course", "/c"},
		"no course":       {"-call", "3"},
		"a relative path": {"-course", "c", "-call", "3"},
		"call zero":       {"-course", "/c", "-call", "0"},
		"no number":       {"-course", "/c", "-call", "three"},
		"a flag unknown":  {"-course", "/c", "-call", "3", "-x"},
		"an argument":     {"-course", "/c", "-call", "3", "more"},
	}
	for name, args := range refused {
		if _, _, err := ParseServerArgs(args); err == nil {
			t.Errorf("%s: ParseServerArgs(%q) took them", name, args)
		}
	}
}
