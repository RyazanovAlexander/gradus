package tutor

import (
	"reflect"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider/engine"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// callEnds are the lengths of the journal at the end of each call, from the entry numbered after on.
func callEnds(entries []journal.Entry, after int64) []int {
	var ends []int
	for i, entry := range entries {
		if entry.Type == TypeCallEnded && entry.Seq > after {
			ends = append(ends, i+1)
		}
	}
	return ends
}

// lessonStarts are the seqs of the calls of start_lesson, in order.
func lessonStarts(t *testing.T, entries []journal.Entry) []int64 {
	t.Helper()
	widgets, err := widget.Read(entries)
	if err != nil {
		t.Fatal(err)
	}
	var starts []int64
	for _, entry := range entries {
		if call, ok := widgets.Call(entry.Seq); ok && entry.Type == widget.TypeTool && call.Name == lesson.Name {
			starts = append(starts, entry.Seq)
		}
	}
	return starts
}

func TestTheTurnsBeforeTheCurrentLessonAreSettled(t *testing.T) {
	entries := writeLongCourse(t, 6, false)
	starts := lessonStarts(t, entries)
	name := func(name string) string { return name }

	// Before the first lesson nothing is settled: the opening still grows.
	if req := longRequest(t, entries[:firstLesson(t, entries)]); req.Settled != 0 {
		t.Errorf("the opening settles %d turns", req.Settled)
	}

	// Every call of the last lesson, from the one after it opened to the last, settles the same
	// turns, byte for byte, and they end where the lesson begins.
	var system string
	var settled int
	for _, end := range callEnds(entries, starts[5]) {
		req := longRequest(t, entries[:end])
		if req.Settled == 0 || req.Settled >= len(req.Turns) {
			t.Fatalf("the call after %d entries settles %d turns of %d", end, req.Settled, len(req.Turns))
		}
		if first := req.Turns[req.Settled]; first.Tool == nil || first.Tool.Name != lesson.Name {
			t.Errorf("the call after %d entries settles up to %+v, not up to the lesson's start", end, first)
		}
		got := engine.System(req, name)
		if system == "" {
			system, settled = got, req.Settled
			continue
		}
		if got != system || req.Settled != settled {
			t.Errorf("the call after %d entries settles other turns than the lesson's first call", end)
		}
	}

	// A call of the lesson before settles other turns: once the next lesson opens, the lesson before it
	// is shortened, and one more is a line.
	before := longRequest(t, entries[:callEnds(entries, starts[4])[1]])
	if before.Settled == 0 || engine.System(before, name) == system {
		t.Errorf("a call of the lesson before settles none, or the turns of the last lesson's calls: %d", before.Settled)
	}
	last := longRequest(t, entries)
	if !reflect.DeepEqual(last.Turns[:last.Settled], longRequest(t, entries[:callEnds(entries, starts[5])[0]]).Turns[:last.Settled]) {
		t.Error("the settled turns of the lesson's last call differ from those of its first")
	}
}
