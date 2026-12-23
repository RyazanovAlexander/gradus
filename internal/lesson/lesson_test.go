package lesson

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// graph is a route of two nodes, sync and memory.
func graph(t *testing.T) *route.Graph {
	t.Helper()
	g := route.New()
	if _, err := g.Change(json.RawMessage(`{"reason":"r","add":[{"node":"sync","title":"sync"},{"node":"memory","title":"Модель памяти","after":["sync"]}]}`)); err != nil {
		t.Fatal(err)
	}
	return g
}

// start is the input of start_lesson on the node, in the folder.
func start(node, dir string) json.RawMessage {
	raw, _ := json.Marshal(map[string]string{
		"node": node, "title": "тест падает под детектором гонок", "dir": dir,
		"theory": "Гонка данных — …", "task": "Исправьте counter.go.",
	})
	return raw
}

func TestTheSchemaIsReadAndGiven(t *testing.T) {
	if !json.Valid(compactSchema) || startSchema == nil {
		t.Fatal("the schema is not read")
	}
	tool := (&Lessons{graph: route.New()}).Tool(t.TempDir())
	if tool.Name != Name || tool.Description == "" || string(tool.Schema) != string(compactSchema) {
		t.Errorf("the tool is %+v", tool)
	}
}

func TestStartOpensTheLessonAndMakesItsFolder(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "workspace")
	l := &Lessons{graph: graph(t)}
	run := func(in json.RawMessage) (string, bool) { return l.Tool(ws).Run(context.Background(), in) }
	if _, ok := l.Open(); ok || l.Dir() != "" || l.Begun() {
		t.Fatal("a lesson is open before any is opened")
	}
	if got := l.Say(); got != "No lesson is open." {
		t.Errorf("Say = %q", got)
	}
	text, failed := run(start("memory", "lessons/01-race/"))
	if failed || !strings.Contains(text, "lessons/01-race") {
		t.Fatalf("start_lesson = %q, %v", text, failed)
	}
	if info, err := os.Stat(filepath.Join(ws, "lessons", "01-race")); err != nil || !info.IsDir() {
		t.Fatalf("the folder is not made: %v", err)
	}
	open, ok := l.Open()
	if !ok || open.Node != "memory" || open.Dir != "lessons/01-race" || open.Seq != 0 || l.Dir() != "lessons/01-race" || !l.Begun() {
		t.Fatalf("the open lesson is %+v, %v", open, ok)
	}
	// A new lesson replaces the open one.
	if text, failed := run(start("sync", "lessons/02-sync")); failed {
		t.Fatalf("a second lesson: %q", text)
	}
	if open, _ := l.Open(); open.Node != "sync" || l.Dir() != "lessons/02-sync" {
		t.Errorf("the open lesson is %+v", open)
	}
}

func TestStartRefuses(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "workspace")
	l := &Lessons{graph: graph(t)}
	run := func(in json.RawMessage) (string, bool) { return l.Tool(ws).Run(context.Background(), in) }
	if _, failed := run(start("memory", "a/b")); failed {
		t.Fatal("the first lesson is refused")
	}
	if err := os.MkdirAll(filepath.Join(ws, "there"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(ws, "link")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		input json.RawMessage
		why   string
	}{
		{json.RawMessage(`{"node":"memory"}`), `has no "title"`},
		{json.RawMessage(`not json`), ""},
		{start("nothing", "c"), `there is no node "nothing" in the route`},
		{start("memory", "a/b"), "holds or lies in the folder of an earlier lesson"},
		{start("memory", "a/b/c"), "holds or lies in the folder of an earlier lesson"},
		{start("memory", "a/b/../b/c"), "holds or lies in the folder of an earlier lesson"},
		{start("memory", "A/B/c"), "holds or lies in the folder of an earlier lesson"},
		{start("memory", "there"), "there already"},
		{start("memory", "a"), "holds or lies in the folder of an earlier lesson"},
		{start("memory", "../out"), "no path inside the workspace"},
		{start("memory", "link/x"), "is a link"},
	} {
		text, failed := run(c.input)
		if !failed || !strings.HasPrefix(text, "No lesson is opened: ") || !strings.Contains(text, c.why) {
			t.Errorf("start_lesson %s = %q, %v; want it refused with %q", c.input, text, failed, c.why)
		}
	}
	// The learner deleted the folders: one made anew that holds an earlier lesson's is refused all
	// the same.
	if err := os.RemoveAll(filepath.Join(ws, "a")); err != nil {
		t.Fatal(err)
	}
	if text, failed := run(start("memory", "a")); !failed || !strings.Contains(text, "earlier lesson") {
		t.Errorf("a folder that holds an earlier lesson's = %q, %v", text, failed)
	}
	if open, _ := l.Open(); open.Dir != "a/b" {
		t.Errorf("a refusal changed the open lesson: %+v", open)
	}
}

// A theory of 32768 characters, room for pictures of SVG beside its words, opens a lesson; one
// longer is refused.
func TestTheTheoryHoldsPictures(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "workspace")
	l := &Lessons{graph: graph(t)}
	with := func(theory, dir string) json.RawMessage {
		raw, _ := json.Marshal(map[string]string{"node": "memory", "title": "t", "dir": dir, "theory": theory, "task": "З"})
		return raw
	}
	if text, failed := l.Tool(ws).Run(context.Background(), with(strings.Repeat("я", 32768), "a")); failed {
		t.Errorf("a theory of 32768 characters is refused: %s", text)
	}
	if text, failed := l.Tool(ws).Run(context.Background(), with(strings.Repeat("я", 32769), "b")); !failed ||
		!strings.HasPrefix(text, "No lesson is opened: ") {
		t.Errorf("a theory of 32769 characters = %q, %v; want it refused", text, failed)
	}
}

func TestRemovingTheNodeClosesTheLesson(t *testing.T) {
	g := graph(t)
	l := &Lessons{graph: g}
	if _, failed := l.Tool(t.TempDir()).Run(context.Background(), start("memory", "a")); failed {
		t.Fatal("the lesson is refused")
	}
	if _, err := g.Change(json.RawMessage(`{"reason":"r","remove":["memory"]}`)); err != nil {
		t.Fatal(err)
	}
	if _, ok := l.Open(); ok || l.Dir() != "" || !l.Begun() {
		t.Error("the lesson of a node removed is open")
	}
}

func TestToolIsSafeToRunAtOnce(t *testing.T) {
	ws := t.TempDir()
	l := &Lessons{graph: graph(t)}
	run := func(in json.RawMessage) (string, bool) { return l.Tool(ws).Run(context.Background(), in) }
	var wg sync.WaitGroup
	opened := make([]bool, 20)
	for i := range 20 {
		wg.Go(func() {
			// Two lessons in each folder: only one of them is opened.
			_, failed := run(start("memory", fmt.Sprintf("l%d", i/2)))
			opened[i] = !failed
			_ = l.Dir()
			_ = l.Say()
		})
	}
	wg.Wait()
	n := 0
	for _, ok := range opened {
		if ok {
			n++
		}
	}
	if n != 10 {
		t.Errorf("%d lessons opened in 10 folders", n)
	}
}

// journalOf is a journal of the route's graph and then the calls of tools, each a name, an input
// and whether its result failed.
type call struct {
	name   string
	input  json.RawMessage
	failed bool
}

// at is the time of every entry journalOf writes.
var at = time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)

// journalOf is a journal of the calls, each with its result, every entry at the same time, at.
func journalOf(t *testing.T, calls ...call) []journal.Entry {
	t.Helper()
	out := []journal.Entry{{Seq: 1, At: at, By: journal.Learner, Type: "course.created", Data: json.RawMessage(`{"request":"Go"}`)}}
	add := func(by journal.Author, typ string, data any) int64 {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		seq := int64(len(out) + 1)
		out = append(out, journal.Entry{Seq: seq, At: at, By: by, Type: typ, Data: raw})
		return seq
	}
	for _, c := range calls {
		tool := add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: c.name, Input: c.input})
		add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: tool, Text: "…", Failed: c.failed})
	}
	return out
}

// project is the lessons of the journal, as Read reads them, once a Reader is seen to give what Read
// gives at every point of it.
func project(t *testing.T, entries []journal.Entry) *Lessons {
	t.Helper()
	routes := route.NewReader()
	reader := NewReader(routes.Applied)
	points := []*Lessons{reader.Lessons(routes.Graph())}
	for _, entry := range entries {
		if err := errors.Join(routes.Add(entry), reader.Add(entry)); err != nil {
			t.Fatal(err)
		}
		points = append(points, reader.Lessons(routes.Graph()))
	}
	// Compared once the walk is over: what is read after a point does not change it.
	var l *Lessons
	for i, got := range points {
		g, err := route.Read(entries[:i])
		if err != nil {
			t.Fatal(err)
		}
		if l, err = Read(entries[:i], g); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, l) {
			t.Errorf("after %d entries the reader gives %+v, a reading of them %+v", i, got.All(), l.All())
		}
	}
	return l
}

var buildRoute = call{route.Name, json.RawMessage(`{"reason":"r","add":[{"node":"sync","title":"sync"},{"node":"memory","title":"M"}]}`), false}

func TestReadIsTheProjection(t *testing.T) {
	entries := journalOf(t,
		buildRoute,
		call{Name, start("memory", "a/"), false},
		call{Name, start("sync", "b"), true}, // refused: passed over
		call{Name, json.RawMessage(`{"node":"sync","dir":"c"}`), false}, // another gradus's input
		call{widget.Goal, json.RawMessage(`{}`), false},
	)
	l := project(t, entries)
	open, ok := l.Open()
	if !ok || !reflect.DeepEqual(open, Lesson{Seq: 4, Node: "memory", Title: "тест падает под детектором гонок", Dir: "a", Theory: "Гонка данных — …", Task: "Исправьте counter.go."}) {
		t.Fatalf("the open lesson is %+v, %v", open, ok)
	}
	if got := l.Say(); !strings.HasSuffix(got, `{"lesson":"t4","node":"memory","title":"тест падает под детектором гонок","dir":"a"}`) {
		t.Errorf("Say = %q", got)
	}
	// The folder of the lesson read is an earlier lesson's for the next one.
	if text, failed := l.Tool(t.TempDir()).Run(context.Background(), start("sync", "a/x")); !failed || !strings.Contains(text, "earlier lesson") {
		t.Errorf("a lesson inside a folder of the journal's: %q, %v", text, failed)
	}

	// A later change of the route that removes the node closes the lesson.
	closed := project(t, journalOf(t,
		buildRoute,
		call{Name, start("memory", "a"), false},
		call{route.Name, json.RawMessage(`{"reason":"r","remove":["memory"]}`), false},
	))
	if _, ok := closed.Open(); ok || !closed.Begun() {
		t.Error("the lesson of a node removed is open")
	}
	if none := project(t, journalOf(t, buildRoute)); none.Begun() {
		t.Error("a course with no lesson has begun")
	}
}

func TestReadFailsOnAnEntryItCannotRead(t *testing.T) {
	for _, typ := range []string{widget.TypeTool, widget.TypeResult, TypeSkipped} {
		entries := []journal.Entry{{Seq: 1, Type: typ, Data: json.RawMessage(`[]`)}}
		if _, err := Read(entries, route.New()); err == nil || !strings.Contains(err.Error(), "entry 1") {
			t.Errorf("%s that cannot be read: %v", typ, err)
		}
	}
}

func TestSayAsked(t *testing.T) {
	if !strings.Contains(SayAsked(), "«Продолжить урок»") {
		t.Errorf("SayAsked = %q", SayAsked())
	}
}
