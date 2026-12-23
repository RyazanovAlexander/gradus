package server

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// asking is what the fake model does on every call: it shows a scale and drafts the goal. In the
// first call they are the entries 3 and 5, in the second 10 and 12.
var asking = []provider.Event{
	provider.ToolUse{ID: "a", Name: widget.Scale, Input: json.RawMessage(`{"title":"Темы","steps":["не знаком","слышал"],"topics":["Каналы","context"]}`)},
	provider.ToolResult{ID: "a", Text: "shown"},
	provider.ToolUse{ID: "b", Name: widget.Goal, Input: json.RawMessage(`{"subject":"Конкурентность в Go","why":"W","term":"T","finish":["F"]}`)},
	provider.ToolResult{ID: "b", Text: "shown"},
}

func TestAWidgetIsAnsweredAndTheGoalConfirmed(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{Events: asking})
	handler := signedIn(tu, testEnv(), testIDE(), testSettings())
	var created course.Course
	answer(t, post(t, handler, `{"request": "Go"}`, nil), http.StatusCreated, &created)
	ended(t, tu, created.ID, 2)
	answers := "/api/courses/" + created.ID + "/answers"
	goal := "/api/courses/" + created.ID + "/goal"

	var answered journal.Entry
	answer(t, postTo(t, handler, answers, `{"tool": 3, "answer": {"steps": [1, 0]}}`, nil), http.StatusCreated, &answered)
	if answered.Seq != 8 || answered.By != journal.Learner || answered.Type != widget.TypeAnswered ||
		string(answered.Data) != `{"tool":3,"answer":{"steps":[1,0]}}` {
		t.Errorf("the answer is %+v", answered)
	}
	ended(t, tu, created.ID, 9)

	var failure struct{ Error string }
	answer(t, postTo(t, handler, goal, `{"tool": 5}`, nil), http.StatusConflict, &failure)
	if !strings.Contains(failure.Error, "later draft") {
		t.Errorf("a draft replaced is refused with %q", failure.Error)
	}
	var confirmed journal.Entry
	answer(t, postTo(t, handler, goal, `{"tool": 12}`, nil), http.StatusCreated, &confirmed)
	if confirmed.Seq != 15 || confirmed.Type != widget.TypeConfirmed || string(confirmed.Data) != `{"tool":12}` {
		t.Errorf("the confirmation is %+v", confirmed)
	}
	// The confirmation calls the model, which builds the route (entry 32).
	ended(t, tu, created.ID, 16)
	answer(t, postTo(t, handler, goal, `{"tool": 12}`, nil), http.StatusConflict, &failure)

	var got course.Course
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID), http.StatusOK, &got)
	if got.Name != "Конкурентность в Go" {
		t.Errorf("the course's name is %q, want the subject of its goal", got.Name)
	}
}

func TestAnAnswerOrAConfirmationThatIsNotOneIsRefused(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{Events: asking})
	handler := signedIn(tu, testEnv(), testIDE(), testSettings())
	var created course.Course
	answer(t, post(t, handler, `{"request": "Go"}`, nil), http.StatusCreated, &created)
	ended(t, tu, created.ID, 2)
	form := map[string]string{"Content-Type": "application/x-www-form-urlencoded"}
	cases := []struct {
		name, path, body string
		header           map[string]string
		status           int
	}{
		{"no widget", "answers", `{"tool": 5, "answer": {}}`, nil, http.StatusBadRequest},
		{"an answer that misfits", "answers", `{"tool": 3, "answer": {"steps": [9, 9]}}`, nil, http.StatusBadRequest},
		{"a null answer", "answers", `{"tool": 3, "answer": null}`, nil, http.StatusBadRequest},
		{"no answer", "answers", `{"tool": 3}`, nil, http.StatusBadRequest},
		{"no tool", "answers", `{"answer": {"steps": [0, 0]}}`, nil, http.StatusBadRequest},
		{"an unknown field", "answers", `{"tool": 3, "answer": {"steps": [0, 0]}, "x": 1}`, nil, http.StatusBadRequest},
		{"a body too large", "answers", `{"tool": 3, "answer": {"text": "` + strings.Repeat("a", maxBody) + `"}}`, nil, http.StatusRequestEntityTooLarge},
		{"a form", "answers", `tool=3`, form, http.StatusUnsupportedMediaType},
		{"no draft", "goal", `{"tool": 3}`, nil, http.StatusBadRequest},
		{"no tool to confirm", "goal", `{}`, nil, http.StatusBadRequest},
		{"a goal as a form", "goal", `tool=5`, form, http.StatusUnsupportedMediaType},
	}
	for _, c := range cases {
		var failure struct{ Error string }
		answer(t, postTo(t, handler, "/api/courses/"+created.ID+"/"+c.path, c.body, c.header), c.status, &failure)
		if failure.Error == "" {
			t.Errorf("%s: the answer says nothing of why", c.name)
		}
	}
	for path, body := range map[string]string{"answers": `{"tool": 3, "answer": {"steps": [0, 0]}}`, "goal": `{"tool": 5}`} {
		var failure struct{ Error string }
		answer(t, postTo(t, handler, "/api/courses/2026-12-08-153012-aaaa/"+path, body, nil), http.StatusNotFound, &failure)
	}
	if entries, err := tu.Store().Entries(created.ID); err != nil || len(entries) != 7 {
		t.Fatalf("a refused answer is in the journal: %d entries, %v", len(entries), err)
	}
}

// TestAGoalConfirmedTellsTheIDEItsKit: the goal confirmed names the course's kit to its IDE, which
// stops a container of another kit and tells the course's page (DECISIONS.md, entry 41); a refused
// confirmation tells it nothing.
func TestAGoalConfirmedTellsTheIDEItsKit(t *testing.T) {
	drafting := []provider.Event{
		provider.ToolUse{ID: "b", Name: widget.Goal, Input: json.RawMessage(`{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"` + kittest.ID + `"}`)},
		provider.ToolResult{ID: "b", Text: "shown"},
	}
	tu := newTutor(t, context.Background(), &fake.Provider{Events: drafting})
	ide := testIDE()
	handler := signedIn(tu, testEnv(), ide, testSettings())
	var created course.Course
	answer(t, post(t, handler, `{"request": "Go"}`, nil), http.StatusCreated, &created)
	ended(t, tu, created.ID, 2)
	goal := "/api/courses/" + created.ID + "/goal"

	var failure struct{ Error string }
	answer(t, postTo(t, handler, goal, `{"tool": 99}`, nil), http.StatusBadRequest, &failure)
	var confirmed journal.Entry
	answer(t, postTo(t, handler, goal, `{"tool": 3}`, nil), http.StatusCreated, &confirmed)
	ide.mu.Lock()
	rekitted := slices.Clone(ide.rekitted)
	ide.mu.Unlock()
	if !slices.Equal(rekitted, []string{created.ID + " " + kittest.ID}) {
		t.Errorf("the IDE was told the kits %q", rekitted)
	}
	ended(t, tu, created.ID, 6)
}
