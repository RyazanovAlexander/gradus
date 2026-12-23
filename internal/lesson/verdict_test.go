package lesson

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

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
// in a folder whose name begins as a's, run-read in a, of a command that only reads.
func ran(id string) (workspace.Run, bool) {
	run, ok := map[string]workspace.Run{
		"run-a":    {ID: "run-a", Dir: "a", Code: 1},
		"run-deep": {ID: "run-deep", Dir: "a/racy", Code: 0},
		"run-b":    {ID: "run-b", Dir: "b"},
		"run-ab":   {ID: "run-ab", Dir: "ab"},
		"run-root": {ID: "run-root", Dir: "."},
		"run-read": {ID: "run-read", Dir: "a", Reads: true},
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
		// A run of a command that only reads checks nothing; one that checks beside it does.
		{verdict(true, "run-read"), route.Verdict{Passed: true, Mark: route.Judged}, false, "right, judged. The lesson is closed."},
		{verdict(false, "run-read"), route.Verdict{Passed: false, Mark: route.Judged}, true, "wrong, judged. The lesson stays open."},
		{verdict(true, "run-read", "run-a"), route.Verdict{Passed: true, Mark: route.Executed}, false, "right, executed"},
		{verdict(true, "run-a", "run-read"), route.Verdict{Passed: true, Mark: route.Executed}, false, "right, executed"},
	} {
		l := opened(t)
		text, failed := l.VerdictTool(ran).Run(context.Background(), c.input)
		if failed || !strings.Contains(text, c.saying) {
			t.Errorf("give_verdict %s = %q, %v; want it kept, saying %q", c.input, text, failed, c.saying)
		}
		// A verdict given in the call has no time until Read reads its result from the journal.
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
	if got := l.Verdicts()["memory"]; !reflect.DeepEqual(got, route.Verdict{Passed: true, Mark: route.Judged}) {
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
	if got := l.Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"memory": {Passed: true, Mark: route.Executed, At: at}}) {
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
	if got := l.Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"memory": {Passed: false, Mark: route.Judged, At: at}}) {
		t.Errorf("the verdicts are %+v", got)
	}

	// A verdict with no lesson open, which this gradus refused, is passed over too.
	if got := project(t, journalOf(t, buildRoute, call{VerdictName, verdict(true), false})).Verdicts(); len(got) != 0 {
		t.Errorf("a verdict with no lesson: %+v", got)
	}
}

func TestTheDateOfANodeIsThatOfItsLastVerdict(t *testing.T) {
	// Each entry a minute after the one before it: the call of a tool and its result differ.
	base := time.Date(2026, 12, 8, 15, 30, 0, 0, time.FixedZone("MSK", 3*60*60))
	timed := func(entries []journal.Entry) []journal.Entry {
		for i := range entries {
			entries[i].At = base.Add(time.Duration(entries[i].Seq) * time.Minute)
		}
		return entries
	}
	minute := func(n int) time.Time { return base.Add(time.Duration(n) * time.Minute) }

	entries := journalOf(t,
		buildRoute,                              // 2
		call{Name, start("memory", "a"), false}, // 4
		call{VerdictName, verdict(true), false}, // 6, its result 7
	)
	entries = appendCall(t, entries, route.Name, json.RawMessage(`{"reason":"r","said":["memory"]}`)) // 8: said
	entries = appendCall(t, entries, Name, start("memory", "b"))                                      // 10: opened again
	entries = skipped(t, entries, 10)                                                                 // 12: skipped
	entries = appendCall(t, entries, Name, start("sync", "c"))                                        // 13
	entries = appendCall(t, entries, VerdictName, verdict(false))                                     // 15, its result 16
	l := project(t, timed(entries))
	want := map[string]route.Verdict{
		"memory": {Passed: true, Mark: route.Judged, At: minute(7)},
		"sync":   {Passed: false, Mark: route.Judged, At: minute(16)},
	}
	if got := l.Verdicts(); !reflect.DeepEqual(got, want) {
		t.Errorf("said, opened and skipped since its verdict, the verdicts are %+v, want %+v", got, want)
	}

	// A later verdict that the solution is wrong dates the node, as one that it is right would; one
	// that fails does not.
	entries = appendCall(t, entries, Name, start("memory", "d"))      // 17
	entries = appendCall(t, entries, VerdictName, verdict(false))     // 19, its result 20
	entries = appendCall(t, entries, VerdictName, verdict(true, "x")) // 21: refused
	entries[len(entries)-1].Data, _ = json.Marshal(widget.Result{Call: 1, Tool: 21, Text: "…", Failed: true})
	want["memory"] = route.Verdict{Passed: false, Mark: route.Judged, At: minute(20)}
	if got := project(t, timed(entries)).Verdicts(); !reflect.DeepEqual(got, want) {
		t.Errorf("after a later verdict, the verdicts are %+v, want %+v", got, want)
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
	if open, err := l.Named(4, 0); err != nil || open.Node != "memory" {
		t.Errorf("Named(4) = %+v, %v", open, err)
	}
	if _, err := l.Named(2, 0); !errors.Is(err, ErrAnother) {
		t.Errorf("Named of another lesson: %v", err)
	}
	if _, err := project(t, skipped(t, entries, 4)).Named(4, 0); !errors.Is(err, ErrClosed) {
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

	// A task of a lesson of steps, handed in and skipped (entry 40).
	c.Step = 2
	if got := SayChecked(c); !strings.HasPrefix(got, "Asked to check the solution of the task 2 of the lesson t4: «Проверить».") {
		t.Errorf("SayChecked of a task = %q", got)
	}
	if got := SayCheckedShort(c, "is left out."); !strings.HasPrefix(got, "Asked to check the solution of the task 2 of the lesson t4: «Проверить».") {
		t.Errorf("SayCheckedShort of a task = %q", got)
	}
	if raw, _ := json.Marshal(c); !strings.HasPrefix(string(raw), `{"lesson":4,"step":2,"files":`) {
		t.Errorf("the entry's data is %s", raw)
	}
	if got := SaySkipped(Skipped{Lesson: 4, Step: 2}); got != "Skipped the task 2 of the lesson t4: «Пропустить». The next task is current, or, after the last one, the lesson is closed." {
		t.Errorf("SaySkipped of a task = %q", got)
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

func TestAllIsTheHistoryOfTheLessons(t *testing.T) {
	entries := journalOf(t,
		buildRoute,                                                      // 2
		call{Name, start("memory", "a"), false},                         // 4: judged wrong, then right by running
		call{VerdictName, verdict(false), false},                        // 6
		call{VerdictName, verdict(true, "r"), false},                    // 8
		call{Name, start("sync", "b"), true},                            // 10: refused, no lesson
		call{Name, json.RawMessage(`{"node":"sync","dir":"c"}`), false}, // 12: another gradus's, no lesson
		call{Name, start("sync", "d"), false},                           // 14: replaced
		call{Name, start("memory", "e"), false},                         // 16: skipped
	)
	entries = skipped(t, entries, 16)                                                                                                     // 18
	entries = appendCall(t, entries, Name, start("sync", "f"))                                                                            // 19: closed by the route
	entries = appendCall(t, entries, route.Name, json.RawMessage(`{"reason":"r","remove":["memory"]}`))                                   // 21: not its node
	entries = appendCall(t, entries, route.Name, json.RawMessage(`{"reason":"r","add":[{"node":"sync","title":"S"}],"remove":["sync"]}`)) // 23: refused by the checks
	entries = appendCall(t, entries, route.Name, json.RawMessage(`{"reason":"r","add":[{"node":"x","title":"X"}],"remove":["sync"]}`))    // 25
	entries = appendCall(t, entries, Name, start("x", "g"))                                                                               // 27: open, with a verdict
	entries = appendCall(t, entries, VerdictName, verdict(false))                                                                         // 29
	base := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	for i := range entries {
		entries[i].At = base.Add(time.Duration(entries[i].Seq) * time.Minute)
	}
	all := project(t, entries).All()
	var got []string
	for _, o := range all {
		line := fmt.Sprintf("%d %s %s %s:", o.Seq, o.Node, o.Dir, o.Closed)
		for _, v := range o.Verdicts {
			line += fmt.Sprintf(" %v/%s@%s", v.Passed, v.Mark, v.At.Format("15:04"))
		}
		got = append(got, line)
	}
	want := []string{
		"4 memory a right: false/judged@15:37 true/executed@15:39",
		"14 sync d replaced:",
		"16 memory e skipped:",
		"19 sync f route:",
		"27 x g : false/judged@16:00",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("All =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if all[0].Theory != "Гонка данных — …" || all[0].Title == "" {
		t.Errorf("the first lesson is %+v", all[0].Lesson)
	}
	// What All gives is a copy.
	l := project(t, entries)
	l.All()[0].Verdicts[0].Passed = true
	if l.All()[0].Verdicts[0].Passed {
		t.Error("All gives the history itself")
	}
	if got := project(t, journalOf(t, buildRoute)).All(); len(got) != 0 {
		t.Errorf("a course with no lesson has %+v", got)
	}
}

func TestSayCheckedShortGivesThePathsAndSizes(t *testing.T) {
	c := Checked{Lesson: 4, Snapshot: workspace.Snapshot{
		Files:   []workspace.Text{{Path: "a/counter.go", Text: "package counter\n"}, {Path: "a/c_test.go", Text: "пакет"}},
		Omitted: []workspace.File{{Path: "a/big", Size: 70000}},
		More:    2,
	}}
	if n := TextSize(c.Snapshot); n != 26 {
		t.Errorf("TextSize = %d", n)
	}
	got := SayCheckedShort(c, "[left out]")
	if !strings.Contains(got, "lesson t4: «Проверить»") || !strings.Contains(got, "Their text [left out]\n") ||
		!strings.HasSuffix(got, `{"files":[{"path":"a/counter.go","size":16},{"path":"a/c_test.go","size":10},{"path":"a/big","size":70000}],"more":2}`) {
		t.Errorf("SayCheckedShort = %q", got)
	}
	if strings.Contains(got, "package counter") {
		t.Error("the text of a file is given")
	}
}

func TestTheHistoryClosesALessonAsTheProjectionDoes(t *testing.T) {
	// A verdict whose result came after the change that removed the lesson's node is kept by the
	// projection: the history keeps it too, and the lesson closed by it.
	entries := journalOf(t, buildRoute, call{Name, start("memory", "a"), false}) // 4
	removal := json.RawMessage(`{"reason":"r","remove":["memory"]}`)
	entries = appendCall(t, entries, route.Name, removal)             // 6
	entries = appendCall(t, entries, VerdictName, verdict(true, "r")) // 8
	l := project(t, entries)
	all := l.All()
	if len(all) != 1 || all[0].Closed != ClosedRight || len(all[0].Verdicts) != 1 {
		t.Errorf("the history is %+v", all)
	}
	if got := l.Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"memory": {Passed: true, Mark: route.Executed}}) {
		t.Errorf("the verdicts are %+v", got)
	}
	// The node removed and nothing more: the last lesson is closed by the route, as Open says.
	l = project(t, appendCall(t, journalOf(t, buildRoute, call{Name, start("memory", "a"), false}), route.Name, removal))
	if all := l.All(); len(all) != 1 || all[0].Closed != ClosedRoute || isOpen(l) {
		t.Errorf("the history is %+v", all)
	}
}

func TestAllIsInTheOrderOfTheCalls(t *testing.T) {
	// Two lessons opened in one call, the second's result written first: the second, of the later call,
	// is the last and the open one, and the first is replaced by it.
	entries := journalOf(t, buildRoute)
	at := entries[len(entries)-1].At
	for _, e := range []struct {
		typ  string
		data any
	}{
		{widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: start("memory", "a")}}, // 4
		{widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: start("sync", "b")}},   // 5
		{widget.TypeResult, widget.Result{Call: 1, Tool: 5, Text: "…"}},
		{widget.TypeResult, widget.Result{Call: 1, Tool: 4, Text: "…"}},
	} {
		raw, _ := json.Marshal(e.data)
		entries = append(entries, journal.Entry{Seq: int64(len(entries) + 1), At: at, Type: e.typ, Data: raw})
	}
	l := project(t, entries)
	all := l.All()
	if len(all) != 2 || all[0].Seq != 4 || all[0].Closed != ClosedReplaced || all[1].Seq != 5 || all[1].Closed != "" {
		t.Errorf("the history is %+v", all)
	}
	if open, ok := l.Open(); !ok || open.Seq != 5 {
		t.Errorf("the open lesson is %+v, %v", open, ok)
	}
	// A verdict that the solution is right on the open one closes it: no lesson is left open.
	l = project(t, ordered(t, entries, entry{name: VerdictName, input: verdict(true)}, entry{tool: 8, text: kept("b", true)}))
	if got, want := history(l), []string{"4 a replaced:", "5 b right: true/judged"}; !reflect.DeepEqual(got, want) || isOpen(l) {
		t.Errorf("the history is %q, want %q; open: %v", got, want, isOpen(l))
	}
	// A verdict on the first, whose result comes last, is on it, though it was replaced.
	l = project(t, ordered(t, entries, entry{name: VerdictName, input: verdict(false)}, entry{tool: 8, text: kept("a", false)}))
	if got, want := history(l), []string{"4 a replaced: false/judged", "5 b :"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the history is %q, want %q", got, want)
	}
}

// summarising is the input of start_lesson on the node, in the folder, with the summary of the lesson
// before it.
func summarising(node, dir, previous string) json.RawMessage {
	var in map[string]any
	_ = json.Unmarshal(start(node, dir), &in)
	in["previous"] = previous
	raw, _ := json.Marshal(in)
	return raw
}

func TestALessonHasTheSummaryTheNextOneGaveOfIt(t *testing.T) {
	entries := journalOf(t,
		buildRoute,
		call{Name, start("memory", "a"), false}, // 4: summarised by the next
		call{Name, summarising("sync", "b", "Урок a: гонка найдена"), false}, // 6: summarised by none
		call{Name, start("memory", "c"), false},                              // 8: refused below, so no lesson
		call{Name, summarising("sync", "d", strings.Repeat("я", 2001)), false},
		call{Name, summarising("sync", "e", "Урок c, которого нет"), true},
		call{Name, summarising("memory", "f", "Урок c"), false}, // 14: the last, summarised by none
	)
	var got []string
	for _, o := range project(t, entries).All() {
		got = append(got, o.Dir+":"+o.Summary)
	}
	if want := []string{"a:Урок a: гонка найдена", "b:", "c:Урок c", "f:"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the summaries are %q, want %q", got, want)
	}
	l := &Lessons{graph: graph(t)}
	if text, failed := l.Tool(t.TempDir()).Run(context.Background(), summarising("sync", "g", strings.Repeat("я", 2001))); !failed || !strings.Contains(text, "previous is longer than 2000") {
		t.Errorf("a summary past its bound gives %q, %v", text, failed)
	}
}

// The journal holds the runs a verdict names, not whether their commands only read: the mark is the one
// the verdict's result says, so that a verdict is read as it was given.
func TestAVerdictIsReadWithTheMarkItWasGiven(t *testing.T) {
	for _, runs := range [][]string{{}, {"run-a"}, {"run-read"}, {"run-read", "run-a"}} {
		l := opened(t)
		text, failed := l.VerdictTool(ran).Run(context.Background(), verdict(true, runs...))
		if failed {
			t.Fatalf("the verdict on %q is refused: %s", runs, text)
		}
		entries := ordered(t, journalOf(t, buildRoute, call{Name, start("memory", "a"), false}),
			entry{name: VerdictName, input: verdict(true, runs...)}, entry{tool: 6, text: text})
		read := project(t, entries).Verdicts()["memory"]
		if given := l.Verdicts()["memory"]; read.Mark != given.Mark || read.Passed != given.Passed {
			t.Errorf("the verdict on %q is given as %+v and read as %+v", runs, given, read)
		}
	}
	// On a lesson of tasks, the node is proven by a task checked by running, not by one read.
	for run, want := range map[string]string{"run-read": route.Judged, "run-a": route.Executed} {
		l := &Lessons{graph: graph(t)}
		if _, failed := l.Tool(t.TempDir()).Run(context.Background(), startWithSteps("memory", "a", "один", "два")); failed {
			t.Fatal("the lesson is refused")
		}
		entries := journalOf(t, buildRoute, call{Name, startWithSteps("memory", "a", "один", "два"), false})
		for _, input := range []json.RawMessage{verdict(true, run), verdict(true, "run-read")} {
			text, _ := l.VerdictTool(ran).Run(context.Background(), input)
			entries = ordered(t, entries, entry{name: VerdictName, input: input}, entry{tool: int64(len(entries) + 1), text: text})
		}
		if given, read := l.Verdicts()["memory"], project(t, entries).Verdicts()["memory"]; given.Mark != want || read.Mark != want {
			t.Errorf("with %s on the first task the node is given %+v and read %+v, want %s", run, given, read, want)
		}
	}
}

func TestVerdictMark(t *testing.T) {
	for text, want := range map[string]string{
		`The verdict is kept on the lesson in the folder "a": the solution is right, judged. The lesson is closed.`:                            route.Judged,
		`The verdict is kept on the lesson in the folder "a", on its task 1 of 3: the solution is wrong, executed. The task stays current.`:    route.Executed,
		`The verdict is kept on the lesson in the folder "the solution is right, executed.": the solution is wrong, judged. The lesson stays…`: route.Judged,
		"The verdict is kept: the solution is right, executed. The lesson is closed.":                                                          route.Executed, // an earlier gradus's
		"The verdict is kept: the solution is right.":                                                                                          "",
		"The verdict is kept on the lesson in the folder a: the solution is right, judged.":                                                    "",
		"No verdict is given: the solution is right, judged.":                                                                                  "",
		"…": "",
	} {
		if mark, ok := VerdictMark(text); ok != (want != "") || (ok && mark != want) {
			t.Errorf("VerdictMark(%q) = %q, %v; want %q", text, mark, ok, want)
		}
	}
	// A result that says no mark: by whether the verdict names runs, as every gradus marked it then.
	for _, c := range []struct {
		runs []string
		want string
	}{{nil, route.Judged}, {[]string{"run-x"}, route.Executed}} {
		l := project(t, journalOf(t, buildRoute, call{Name, start("memory", "a"), false}, call{VerdictName, verdict(true, c.runs...), false}))
		if got := l.Verdicts()["memory"].Mark; got != c.want {
			t.Errorf("a verdict on %q whose result says no mark is read as %q, want %q", c.runs, got, c.want)
		}
	}
}
