package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

func TestTheRouteGivesTheTokensOfTheOpenLessonAsItsCallsEnd(t *testing.T) {
	p := &fake.Provider{Events: []provider.Event{provider.Message{Text: "Да."}, provider.Usage{Input: 100, Output: 10, CacheRead: 5000}}}
	tu := newTutor(t, context.Background(), p)
	handler, store := signedIn(tu, testEnv(), testIDE(), testSettings()), tu.Store()
	id := routed(t, store)
	// The call that opens the lesson, as the tutor writes one, its tokens reported.
	call, err := store.Append(id, journal.Gradus, tutor.TypeCallStarted, tutor.CallStarted{Cause: 1, Provider: "fake"})
	if err != nil {
		t.Fatal(err)
	}
	tool, err := store.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: call.Seq, Name: lesson.Name,
		Input: json.RawMessage(`{"node":"memory","title":"тест падает","dir":"lessons/01","theory":"Т","task":"З"}`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: call.Seq, Tool: tool.Seq, Text: "done"}); err != nil {
		t.Fatal(err)
	}
	usage := &provider.Usage{Input: 6000, Output: 800, CacheWrite: 40}
	if _, err := store.Append(id, journal.Gradus, tutor.TypeCallEnded, tutor.CallEnded{Call: call.Seq, Outcome: tutor.OutcomeAnswered, Usage: usage}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(store.Folder(id)), "lessons", "01"), 0o700); err != nil {
		t.Fatal(err)
	}
	read := func() tutor.LessonTokens {
		var got courseRoute
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/route"), http.StatusOK, &got)
		if got.Lesson == nil {
			t.Fatal("no lesson is open")
		}
		return got.Lesson.Tokens
	}
	if got, want := read(), (tutor.LessonTokens{Opening: tutor.Part{Calls: 1, Tokens: 6840}, Last: 6840}); got != want {
		t.Errorf("the tokens of the lesson opened are %+v, want %+v", got, want)
	}

	var checked journal.Entry
	answer(t, postTo(t, handler, "/api/courses/"+id+"/lesson/check", `{"lesson": `+strconv.FormatInt(tool.Seq, 10)+`}`, nil), http.StatusCreated, &checked)
	ended(t, tu, id, checked.Seq+1)
	var sent journal.Entry
	answer(t, postTo(t, handler, "/api/courses/"+id+"/messages", `{"text": "Почему?"}`, nil), http.StatusCreated, &sent)
	ended(t, tu, id, sent.Seq+1)
	want := tutor.LessonTokens{
		Opening:   tutor.Part{Calls: 1, Tokens: 6840},
		Chat:      tutor.Part{Calls: 1, Tokens: 110},
		Checks:    tutor.Part{Calls: 1, Tokens: 110},
		CacheRead: 10000,
		Last:      110,
	}
	if got := read(); got != want {
		t.Errorf("the tokens after a check and a message are %+v, want %+v", got, want)
	}
}
