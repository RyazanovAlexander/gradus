package lesson

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// entry is an entry of a journal that ordered writes: a call of a tool, when name is set, or the
// result, text, of the call numbered tool.
type entry struct {
	name  string
	input json.RawMessage
	tool  int64
	text  string
}

// ordered is the journal with the entries appended in their order, each at the time at.
func ordered(t *testing.T, entries []journal.Entry, more ...entry) []journal.Entry {
	t.Helper()
	for _, e := range more {
		var data any = widget.Result{Call: 1, Tool: e.tool, Text: e.text}
		typ, by := widget.TypeResult, journal.Gradus
		if e.name != "" {
			data, typ, by = widget.ToolCall{Call: 1, Name: e.name, Input: e.input}, widget.TypeTool, journal.Model
		}
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, journal.Entry{Seq: int64(len(entries) + 1), At: at, By: by, Type: typ, Data: raw})
	}
	return entries
}

// kept is the result of a verdict kept on the lesson in the folder, as VerdictTool says it.
func kept(dir string, passed bool) string {
	right := "wrong"
	if passed {
		right = "right"
	}
	return fmt.Sprintf("The verdict is kept on the lesson in the folder %q: the solution is %s, judged.", dir, right)
}

// history is the history of the lessons in short: each lesson's seq, folder, how it closed and its
// verdicts.
func history(l *Lessons) []string {
	var out []string
	for _, o := range l.All() {
		line := fmt.Sprintf("%d %s %s:", o.Seq, o.Dir, o.Closed)
		for _, v := range o.Verdicts {
			line += fmt.Sprintf(" %v/%s", v.Passed, v.Mark)
		}
		out = append(out, line)
	}
	return out
}

func TestTheResultOfAVerdictNamesItsLessonsFolder(t *testing.T) {
	l := &Lessons{graph: graph(t)}
	if _, failed := l.Tool(t.TempDir()).Run(context.Background(), start("memory", "lessons/01 «гонка»/")); failed {
		t.Fatal("the lesson is refused")
	}
	text, failed := l.VerdictTool(ran).Run(context.Background(), verdict(false))
	if failed || text != `The verdict is kept on the lesson in the folder "lessons/01 «гонка»": the solution is wrong, judged. The lesson stays open.` {
		t.Fatalf("give_verdict = %q, %v", text, failed)
	}
	if dir, ok := VerdictFolder(text); !ok || dir != "lessons/01 «гонка»" {
		t.Errorf("VerdictFolder = %q, %v", dir, ok)
	}
	for _, text := range []string{
		"The verdict is kept: the solution is right, judged. The lesson is closed.", // an earlier gradus's
		"The verdict is kept on the lesson in the folder a: …",
		"No verdict is given: no lesson is open.",
	} {
		if dir, ok := VerdictFolder(text); ok {
			t.Errorf("VerdictFolder(%q) = %q", text, dir)
		}
	}
}

// A verdict given in the call that opened a lesson, whose result the provider wrote before the
// lesson's: the verdict is on the lesson its result names, the new one, as gradus kept it.
func TestAVerdictIsOnTheLessonItsResultNamesThoughItComesFirst(t *testing.T) {
	entries := journalOf(t, buildRoute, call{Name, start("memory", "a"), false}) // 4
	entries = ordered(t, entries,
		entry{name: Name, input: start("sync", "b")}, // 6
		entry{name: VerdictName, input: verdict(true)},
		entry{tool: 7, text: kept("b", true)},
		entry{tool: 6, text: "The lesson is open…"},
	)
	l := project(t, entries)
	if got, want := history(l), []string{"4 a replaced:", "6 b right: true/judged"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the history is %q, want %q", got, want)
	}
	if _, open := l.Open(); open {
		t.Error("the lesson whose solution is right is open")
	}
	if got := l.Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"sync": {Passed: true, Mark: route.Judged, At: at}}) {
		t.Errorf("the verdicts are %+v", got)
	}
}

// A verdict on the open lesson, then a next lesson, in one call, the lesson's result written first:
// the verdict is on the lesson it was given on, closed by it, and the next one is open.
func TestAVerdictIsOnTheLessonItsResultNamesThoughItComesLast(t *testing.T) {
	entries := journalOf(t, buildRoute, call{Name, start("memory", "a"), false}) // 4
	entries = ordered(t, entries,
		entry{name: VerdictName, input: verdict(true)}, // 6
		entry{name: Name, input: start("sync", "b")},   // 7
		entry{tool: 7, text: "The lesson is open…"},
		entry{tool: 6, text: kept("a", true)},
	)
	l := project(t, entries)
	if got, want := history(l), []string{"4 a right: true/judged", "7 b :"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the history is %q, want %q", got, want)
	}
	if open, ok := l.Open(); !ok || open.Dir != "b" {
		t.Errorf("the open lesson is %+v, %v", open, ok)
	}
	if got := l.Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"memory": {Passed: true, Mark: route.Judged, At: at}}) {
		t.Errorf("the verdicts are %+v", got)
	}
	// Two lessons on one node: the node's verdict is that of its last lesson, whatever the order of
	// the results.
	entries = ordered(t, journalOf(t, buildRoute, call{Name, start("memory", "a"), false}),
		entry{name: VerdictName, input: verdict(false)}, // 6
		entry{name: Name, input: start("memory", "b")},  // 7
		entry{name: VerdictName, input: verdict(true)},  // 8
		entry{tool: 8, text: kept("b", true)},
		entry{tool: 7, text: "The lesson is open…"},
		entry{tool: 6, text: kept("a", false)},
	)
	if got := project(t, entries).Verdicts(); !reflect.DeepEqual(got, map[string]route.Verdict{"memory": {Passed: true, Mark: route.Judged, At: at}}) {
		t.Errorf("the verdicts of two lessons of a node are %+v", got)
	}
}

// A result written by an earlier gradus, which names no folder, is on the last lesson opened while
// it is not closed, in the order of the results.
func TestAVerdictThatNamesNoFolderIsReadInOrder(t *testing.T) {
	entries := journalOf(t, buildRoute, call{Name, start("memory", "a"), false}) // 4
	entries = ordered(t, entries,
		entry{name: Name, input: start("sync", "b")}, // 6
		entry{name: VerdictName, input: verdict(true)},
		entry{tool: 7, text: "The verdict is kept: the solution is right, judged. The lesson is closed."},
		entry{tool: 6, text: "The lesson is open…"},
	)
	if got, want := history(project(t, entries)), []string{"4 a right: true/judged", "6 b :"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the history is %q, want %q", got, want)
	}
}

// A change of the route that removed a node, whose result the provider wrote before that of a
// lesson opened on the node: the lesson is closed by the route in its history, as Open says.
func TestALessonOnANodeRemovedIsClosedWhateverTheOrder(t *testing.T) {
	entries := ordered(t, journalOf(t, buildRoute),
		entry{name: Name, input: start("memory", "a")}, // 4
		entry{name: route.Name, input: json.RawMessage(`{"reason":"r","remove":["memory"]}`)},
		entry{tool: 5, text: "The route is changed…"},
		entry{tool: 4, text: "The lesson is open…"},
	)
	l := project(t, entries)
	if got, want := history(l), []string{"4 a route:"}; !reflect.DeepEqual(got, want) || isOpen(l) {
		t.Errorf("the history is %q, want %q; open: %v", got, want, isOpen(l))
	}
	// Replaced by the next lesson, it is closed by the route all the same: its node went first.
	entries = appendCall(t, entries, Name, start("sync", "b"))
	if got, want := history(project(t, entries)), []string{"4 a route:", "8 b :"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the history is %q, want %q", got, want)
	}
}

// A change of the route that removes the node a lesson is being opened on waits until the lesson is
// opened: it comes before the check of the node, or after the lesson opened, never between.
func TestAChangeOfTheRouteWaitsForALessonBeingOpened(t *testing.T) {
	g := graph(t)
	l := &Lessons{graph: g}
	changed := make(chan error, 1)
	inside := false
	real := makeDir
	t.Cleanup(func() { makeDir = real })
	makeDir = func(workspaceDir, dir string) (string, error) {
		go func() {
			_, err := g.Change(json.RawMessage(`{"reason":"r","remove":["memory"]}`))
			changed <- err
		}()
		select {
		case err := <-changed:
			inside = true
			changed <- err
		case <-time.After(200 * time.Millisecond):
		}
		return real(workspaceDir, dir)
	}
	text, failed := l.Tool(t.TempDir()).Run(context.Background(), start("memory", "a"))
	if inside {
		t.Fatal("the route changed while the lesson was being opened")
	}
	if err := <-changed; err != nil {
		t.Fatal(err)
	}
	if failed || !strings.Contains(text, "The lesson is open") {
		t.Errorf("start_lesson = %q, %v", text, failed)
	}
	// The node removed after the lesson opened closes it.
	if _, open := l.Open(); open || !l.Begun() {
		t.Error("the lesson of a node removed is open")
	}
}
