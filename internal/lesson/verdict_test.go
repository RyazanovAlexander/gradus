package lesson

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// verdict is the input of give_verdict.
func verdict(passed bool, runs ...string) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{"passed": passed, "runs": append([]string{}, runs...)})
	return raw
}

// ran are the runs of a call: run-a in the lesson's folder a, run-deep below it, run-b in b, run-ab
// in a folder whose name begins as a's.
func ran(id string) (workspace.Run, bool) {
	run, ok := map[string]workspace.Run{
		"run-a":    {ID: "run-a", Dir: "a", Code: 1},
		"run-deep": {ID: "run-deep", Dir: "a/racy", Code: 0},
		"run-b":    {ID: "run-b", Dir: "b"},
		"run-ab":   {ID: "run-ab", Dir: "ab"},
		"run-root": {ID: "run-root", Dir: "."},
	}[id]
	return run, ok
}

// opened is lessons on the graph with a lesson open on memory, in the folder a.
func opened(t *testing.T) *Lessons {
	t.Helper()
	l := &Lessons{graph: graph(t)}
	if _, failed := l.Tool(t.TempDir()).Run(context.Background(), start("memory", "a")); failed {
		t.Fatal("the lesson is refused")
	}
	return l
}

func TestTheVerdictSchemaIsReadAndGiven(t *testing.T) {
	if !json.Valid(compactVerdictSchema) || verdictSchema == nil {
		t.Fatal("the schema is not read")
	}
	tool := (&Lessons{graph: route.New()}).VerdictTool(ran)
	if tool.Name != VerdictName || tool.Description == "" || string(tool.Schema) != string(compactVerdictSchema) {
		t.Errorf("the tool is %+v", tool)
	}
}

func TestAVerdictIsMarkedByItsRuns(t *testing.T) {
	for _, c := range []struct {
		input  json.RawMessage
		want   route.Verdict
		open   bool
		saying string
	}{
		{verdict(true, "run-a"), route.Verdict{Passed: true, Mark: route.Executed}, false, "right, executed. The lesson is closed."},
		{verdict(true, "run-a", "run-deep"), route.Verdict{Passed: true, Mark: route.Executed}, false, "right, executed"},
		{verdict(false, "run-a"), route.Verdict{Passed: false, Mark: route.Executed}, true, "wrong, executed. The lesson stays open."},
		{verdict(true), route.Verdict{Passed: true, Mark: route.Judged}, false, "right, judged"},
		{verdict(false), route.Verdict{Passed: false, Mark: route.Judged}, true, "wrong, judged"},
	} {
		l := opened(t)
		text, failed := l.VerdictTool(ran).Run(context.Background(), c.input)
		if failed || !strings.Contains(text, c.saying) {
			t.Errorf("give_verdict %s = %q, %v; want it kept, saying %q", c.input, text, failed, c.saying)
		}
		if got := l.Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"memory": c.want}) {
			t.Errorf("give_verdict %s: the verdicts are %+v, want %+v on memory", c.input, got, c.want)
		}
		if _, open := l.Open(); open != c.open {
			t.Errorf("give_verdict %s: the lesson open is %v, want %v", c.input, open, c.open)
		}
	}
}

func TestAVerdictIsRefused(t *testing.T) {
	for _, c := range []struct {
		input json.RawMessage
		why   string
	}{
		{json.RawMessage(`{"passed":true}`), `has no "runs"`},
		{json.RawMessage(`{"passed":"yes","runs":[]}`), "passed"},
		{verdict(true, "run-none"), `"run-none" is no run of this call`},
		{verdict(true, "run-a", "run-b"), `the run run-b ran in "b", not in the open lesson's folder, "a"`},
		{verdict(true, "run-ab"), `ran in "ab"`},
		{verdict(true, "run-root"), `ran in "."`},
	} {
		l := opened(t)
		text, failed := l.VerdictTool(ran).Run(context.Background(), c.input)
		if !failed || !strings.HasPrefix(text, "No verdict is given: ") || !strings.Contains(text, c.why) {
			t.Errorf("give_verdict %s = %q, %v; want it refused with %q", c.input, text, failed, c.why)
		}
		if _, open := l.Open(); !open || len(l.Verdicts()) != 0 {
			t.Errorf("give_verdict %s refused changed the lesson", c.input)
		}
	}
	// With no runs given to the tools, any id is refused.
	if text, failed := opened(t).VerdictTool(nil).Run(context.Background(), verdict(true, "run-a")); !failed || !strings.Contains(text, "no run of this call") {
		t.Errorf("a verdict with no runs known = %q, %v", text, failed)
	}
	// With no lesson open — none opened, or the last one closed by a verdict that it is right.
	l := &Lessons{graph: graph(t)}
	if text, failed := l.VerdictTool(ran).Run(context.Background(), verdict(true)); !failed || !strings.Contains(text, "no lesson is open") {
		t.Errorf("a verdict with no lesson = %q, %v", text, failed)
	}
	l = opened(t)
	tool := l.VerdictTool(ran)
	if _, failed := tool.Run(context.Background(), verdict(true)); failed {
		t.Fatal("the first verdict is refused")
	}
	if text, failed := tool.Run(context.Background(), verdict(false, "run-a")); !failed || !strings.Contains(text, "no lesson is open") {
		t.Errorf("a verdict after the lesson closed = %q, %v", text, failed)
	}
	if got := l.Verdicts()["memory"]; got != (route.Verdict{Passed: true, Mark: route.Judged}) {
		t.Errorf("a refused verdict changed the node's: %+v", got)
	}
}

func TestANewLessonOpensAfterAVerdict(t *testing.T) {
	l := opened(t)
	if _, failed := l.VerdictTool(ran).Run(context.Background(), verdict(true, "run-a")); failed {
		t.Fatal("the verdict is refused")
	}
	if _, failed := l.Tool(t.TempDir()).Run(context.Background(), start("sync", "b")); failed {
		t.Fatal("the next lesson is refused")
	}
	if open, ok := l.Open(); !ok || open.Node != "sync" {
		t.Errorf("the next lesson is %+v, %v", open, ok)
	}
	if got := l.Verdicts(); len(got) != 1 || !got["memory"].Passed {
		t.Errorf("the verdicts are %+v", got)
	}
}

func TestVerdictIsSafeToRunAtOnce(t *testing.T) {
	l := opened(t)
	tool := l.VerdictTool(ran)
	var wg sync.WaitGroup
	kept := make([]bool, 20)
	for i := range 20 {
		wg.Go(func() {
			_, failed := tool.Run(context.Background(), verdict(true, "run-a"))
			kept[i] = !failed
			_ = l.Verdicts()
		})
	}
	wg.Wait()
	n := 0
	for _, ok := range kept {
		if ok {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d verdicts that the solution is right kept on one lesson", n)
	}
}

// skipped is the journal with a lesson.skipped of the lesson numbered seq appended.
func skipped(t *testing.T, entries []journal.Entry, seq int64) []journal.Entry {
	t.Helper()
	raw, err := json.Marshal(Skipped{Lesson: seq})
	if err != nil {
		t.Fatal(err)
	}
	return append(entries, journal.Entry{Seq: int64(len(entries) + 1), By: journal.Learner, Type: TypeSkipped, Data: raw})
}

func TestReadKeepsTheVerdicts(t *testing.T) {
	// A lesson on memory (seq 4) judged wrong, then right by running: closed, memory proven.
	l := project(t, journalOf(t,
		buildRoute,
		call{Name, start("memory", "a"), false},
		call{VerdictName, verdict(false, "run-a"), false},
		call{VerdictName, verdict(true, "run-a"), false},
	))
	if _, open := l.Open(); open {
		t.Error("a lesson whose solution is right is open")
	}
	if got := l.Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"memory": {Passed: true, Mark: route.Executed}}) {
		t.Errorf("the verdicts are %+v", got)
	}

	// A verdict refused, or whose input this gradus refuses, is passed over; the last verdict on the
	// node's lessons is the node's, the next lesson's on it too.
	l = project(t, journalOf(t,
		buildRoute,
		call{Name, start("memory", "a"), false},
		call{VerdictName, verdict(true), false},
		call{Name, start("memory", "b"), false},
		call{VerdictName, verdict(true, "run-b"), true},
		call{VerdictName, json.RawMessage(`{"passed":true,"runs":[],"why":"another gradus"}`), false},
		call{VerdictName, verdict(false), false},
	))
	if open, ok := l.Open(); !ok || open.Dir != "b" {
		t.Errorf("the open lesson is %+v, %v", open, ok)
	}
	if got := l.Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"memory": {Passed: false, Mark: route.Judged}}) {
		t.Errorf("the verdicts are %+v", got)
	}

	// A verdict with no lesson open, which this gradus refused, is passed over too.
	if got := project(t, journalOf(t, buildRoute, call{VerdictName, verdict(true), false})).Verdicts(); len(got) != 0 {
		t.Errorf("a verdict with no lesson: %+v", got)
	}
}

func TestReadClosesTheLessonSkipped(t *testing.T) {
	entries := journalOf(t, buildRoute, call{Name, start("memory", "a"), false})
	if l := project(t, skipped(t, entries, 2)); !isOpen(l) {
		t.Error("a skip of another lesson closed the open one")
	}
	l := project(t, skipped(t, entries, 4))
	if isOpen(l) || !l.Begun() || len(l.Verdicts()) != 0 {
		t.Error("the lesson skipped is open, or marked")
	}
	// A lesson opened after the skip is open.
	entries = appendCall(t, skipped(t, entries, 4), Name, start("sync", "b"))
	if open, ok := project(t, entries).Open(); !ok || open.Node != "sync" {
		t.Errorf("the lesson after the skip is %+v, %v", open, ok)
	}

	bad := []journal.Entry{{Seq: 1, Type: TypeSkipped, Data: json.RawMessage(`[]`)}}
	if _, err := Read(bad, route.New()); err == nil || !strings.Contains(err.Error(), "entry 1") {
		t.Errorf("a skip that cannot be read: %v", err)
	}
}

func isOpen(l *Lessons) bool {
	_, ok := l.Open()
	return ok
}

func TestNamed(t *testing.T) {
	entries := journalOf(t, buildRoute, call{Name, start("memory", "a"), false})
	l := project(t, entries)
	if open, err := l.Named(4); err != nil || open.Node != "memory" {
		t.Errorf("Named(4) = %+v, %v", open, err)
	}
	if _, err := l.Named(2); !errors.Is(err, ErrAnother) {
		t.Errorf("Named of another lesson: %v", err)
	}
	if _, err := project(t, skipped(t, entries, 4)).Named(4); !errors.Is(err, ErrClosed) {
		t.Errorf("Named of a lesson skipped: %v", err)
	}
}

func TestSayCheckedAndSkipped(t *testing.T) {
	c := Checked{Lesson: 4, Snapshot: workspace.Snapshot{
		Files:   []workspace.Text{{Path: "a/counter.go", Text: "package counter\n"}},
		Omitted: []workspace.File{{Path: "a/big", Size: 70000}},
		More:    2,
	}}
	got := SayChecked(c)
	if !strings.Contains(got, "lesson t4: «Проверить»") ||
		!strings.HasSuffix(got, `{"files":[{"path":"a/counter.go","text":"package counter\n"}],"omitted":[{"path":"a/big","size":70000}],"more":2}`) {
		t.Errorf("SayChecked = %q", got)
	}
	raw, _ := json.Marshal(c)
	if string(raw) != `{"lesson":4,"files":[{"path":"a/counter.go","text":"package counter\n"}],"omitted":[{"path":"a/big","size":70000}],"more":2}` {
		t.Errorf("the entry's data is %s", raw)
	}
	// Code as it is: a channel's <- and an & are not escaped for HTML.
	code := SayChecked(Checked{Lesson: 4, Snapshot: workspace.Snapshot{Files: []workspace.Text{{Path: "a/c.go", Text: "v := <-ch; f(&wg) > 0"}}}})
	if !strings.Contains(code, `"text":"v := <-ch; f(&wg) > 0"`) {
		t.Errorf("the code is given as %q", code)
	}
	if got := SaySkipped(Skipped{Lesson: 4}); got != "Skipped the lesson t4: «Пропустить». The lesson is closed." {
		t.Errorf("SaySkipped = %q", got)
	}
}

// appendCall is the journal with a call of a tool and its result, not failed, appended.
func appendCall(t *testing.T, entries []journal.Entry, name string, input json.RawMessage) []journal.Entry {
	t.Helper()
	tool := int64(len(entries) + 1)
	call, _ := json.Marshal(widget.ToolCall{Call: 1, Name: name, Input: input})
	result, _ := json.Marshal(widget.Result{Call: 1, Tool: tool, Text: "…"})
	return append(entries,
		journal.Entry{Seq: tool, By: journal.Model, Type: widget.TypeTool, Data: call},
		journal.Entry{Seq: tool + 1, By: journal.Gradus, Type: widget.TypeResult, Data: result})
}
