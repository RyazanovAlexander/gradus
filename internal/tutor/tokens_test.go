package tutor

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// written is a journal made of the entries, each of a type with its data, numbered in order.
type written []journal.Entry

func (w *written) add(by journal.Author, typ string, data any) int64 {
	raw, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	seq := int64(len(*w)) + 1
	*w = append(*w, journal.Entry{Seq: seq, At: time.Date(2026, 12, 17, 10, 0, int(seq), 0, time.UTC), By: by, Type: typ, Data: raw})
	return seq
}

// call writes a call caused by the entry numbered cause, with a call of a tool of the name if one
// is given, and its end with the usage, unless running; it returns the seq of the call and of its
// call of a tool.
func (w *written) call(cause int64, tool string, usage *provider.Usage, running bool) (call, called int64) {
	call = w.add(journal.Gradus, TypeCallStarted, CallStarted{Cause: cause, Provider: "fake"})
	w.add(journal.Model, TypeCallMessage, CallMessage{Call: call, Text: "…"})
	if tool != "" {
		called = w.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: call, Name: tool, Input: json.RawMessage(`{}`)})
	}
	if !running {
		w.add(journal.Gradus, TypeCallEnded, CallEnded{Call: call, Outcome: OutcomeAnswered, Usage: usage})
	}
	return call, called
}

func TestTheTokensOfALessonAreThoseOfItsCallsByWhatCalledThem(t *testing.T) {
	var w written
	created := w.add(journal.Learner, course.TypeCreated, course.Created{Request: "Go"})
	// A call before the lesson is not the lesson's.
	w.call(created, "", &provider.Usage{Input: 1000, Output: 1000}, false)
	asked := w.add(journal.Learner, lesson.TypeAsked, lesson.Asked{})
	_, opened := w.call(asked, lesson.Name, &provider.Usage{Input: 6000, Output: 800, CacheRead: 50000, CacheWrite: 40}, false)
	message := w.add(journal.Learner, course.TypeMessage, course.Message{Text: "Почему?"})
	w.call(message, "", &provider.Usage{Input: 3000, Output: 100, CacheRead: 60000}, false)
	answered := w.add(journal.Learner, widget.TypeAnswered, widget.Answered{Tool: 1, Answer: json.RawMessage(`"да"`)})
	w.call(answered, "", &provider.Usage{Input: 2000, Output: 5}, false)
	checked := w.add(journal.Learner, lesson.TypeChecked, lesson.Checked{Lesson: opened, Step: 1})
	w.call(checked, "", &provider.Usage{Input: 9000, Output: 400, CacheRead: 70000}, false)
	skipped := w.add(journal.Learner, lesson.TypeSkipped, lesson.Skipped{Lesson: opened, Step: 2})
	w.call(skipped, "", &provider.Usage{Input: 700, Output: 30}, false)
	// A call whose provider reported no tokens, and one under way.
	again := w.add(journal.Learner, course.TypeMessage, course.Message{Text: "Ещё"})
	w.call(again, "", nil, false)
	last := w.add(journal.Learner, course.TypeMessage, course.Message{Text: "И ещё"})
	w.call(last, "", &provider.Usage{Input: 1, Output: 1}, true)

	tokens, err := Tokens(w, opened)
	if err != nil {
		t.Fatal(err)
	}
	want := LessonTokens{
		Opening:   Part{Calls: 1, Tokens: 6840},
		Chat:      Part{Calls: 2, Tokens: 5105},
		Checks:    Part{Calls: 1, Tokens: 9400},
		Skips:     Part{Calls: 1, Tokens: 730},
		CacheRead: 180000,
		Last:      730,
		Unknown:   1,
	}
	if tokens != want {
		t.Errorf("the tokens are\n%+v\nwant\n%+v", tokens, want)
	}
}

func TestALessonOpenedInAChatCallCountsThatCallAsItsOpening(t *testing.T) {
	var w written
	created := w.add(journal.Learner, course.TypeCreated, course.Created{Request: "Go"})
	message := w.add(journal.Learner, course.TypeMessage, course.Message{Text: "Дай урок"})
	_, opened := w.call(message, lesson.Name, &provider.Usage{Input: 10, Output: 2}, false)
	tokens, err := Tokens(w, opened)
	if err != nil {
		t.Fatal(err)
	}
	if want := (LessonTokens{Opening: Part{Calls: 1, Tokens: 12}, Last: 12}); tokens != want {
		t.Errorf("the tokens are %+v, want %+v", tokens, want)
	}
	if _, err := Tokens(w, created); err == nil {
		t.Error("an entry that is no call of a tool gave tokens")
	}
	if _, err := Tokens(w, 99); err == nil {
		t.Error("a seq past the journal gave tokens")
	}
}
