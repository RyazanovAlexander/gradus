package server

import (
	"context"
	"net/http"
	"reflect"
	"strconv"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

func TestTheFinishIsConfirmed(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{})
	handler, store := Handler(tu), tu.Store()
	id := routed(t, store)
	path := "/api/courses/" + id + "/finish"
	earlier := called(t, store, id, finish.Name, `{"summary":"Готово."}`, false)
	latest := called(t, store, id, finish.Name, `{"summary":"Готово."}`, false)
	refused := called(t, store, id, finish.Name, `{"summary":"Готово."}`, true)
	var before courseRoute
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/route"), http.StatusOK, &before)

	for _, c := range []struct {
		name, body string
		status     int
		why        error
	}{
		{"no proposal", `{"tool": 3}`, http.StatusBadRequest, finish.ErrNoProposal},
		{"a proposal refused", `{"tool": ` + itoa(refused) + `}`, http.StatusBadRequest, finish.ErrNoProposal},
		{"an earlier proposal", `{"tool": ` + itoa(earlier) + `}`, http.StatusConflict, finish.ErrNotLatest},
		{"no tool", `{}`, http.StatusBadRequest, nil},
		{"a field", `{"tool": 1, "x": 1}`, http.StatusBadRequest, nil},
	} {
		var failure struct{ Error string }
		answer(t, postTo(t, handler, path, c.body, nil), c.status, &failure)
		if failure.Error == "" || (c.why != nil && failure.Error != c.why.Error()) {
			t.Errorf("%s: the answer says %q", c.name, failure.Error)
		}
	}
	var confirmed journal.Entry
	answer(t, postTo(t, handler, path, `{"tool": `+itoa(latest)+`}`, nil), http.StatusCreated, &confirmed)
	if confirmed.Type != finish.TypeConfirmed || confirmed.By != journal.Learner || string(confirmed.Data) != `{"tool":`+itoa(latest)+`}` {
		t.Errorf("the entry is %+v", confirmed)
	}
	var failure struct{ Error string }
	answer(t, postTo(t, handler, path, `{"tool": `+itoa(latest)+`}`, nil), http.StatusConflict, &failure)
	if failure.Error != finish.ErrConfirmed.Error() {
		t.Errorf("a finish confirmed again: %q", failure.Error)
	}
	// A proposal before the latest goal confirmed was about another goal.
	late := called(t, store, id, finish.Name, `{"summary":"Готово."}`, false)
	draft := called(t, store, id, widget.Goal, `{"subject":"Go","why":"W2","term":"T","finish":["F"]}`, false)
	if _, err := store.Append(id, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft}); err != nil {
		t.Fatal(err)
	}
	answer(t, postTo(t, handler, path, `{"tool": `+itoa(late)+`}`, nil), http.StatusConflict, &failure)
	if failure.Error != finish.ErrBeforeGoal.Error() {
		t.Errorf("a proposal before the latest goal: %q", failure.Error)
	}
	// No model was called, and nothing else was written.
	entries, err := store.Entries(id)
	if err != nil || entries[len(entries)-1].Type != widget.TypeConfirmed {
		t.Errorf("the journal ends with %+v, %v", entries[len(entries)-1], err)
	}
	// The route the page reads is the same as before the finish: the finish locks nothing.
	var after courseRoute
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/route"), http.StatusOK, &after)
	if !reflect.DeepEqual(after.Nodes, before.Nodes) || after.Lesson != nil || after.Begun {
		t.Errorf("the route after the finish is %+v, before %+v", after.Nodes, before.Nodes)
	}
}

func TestNoFinishWhileTheTutorAnswers(t *testing.T) {
	hold := make(chan struct{})
	tu := newTutor(t, context.Background(), &fake.Provider{Hold: hold})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	var failure struct{ Error string }
	answer(t, postTo(t, Handler(tu), "/api/courses/"+created.ID+"/finish", `{"tool": 1}`, nil), http.StatusConflict, &failure)
	close(hold)
	ended(t, tu, created.ID, 2)
	answer(t, postTo(t, Handler(tu), "/api/courses/2026-12-08-153012-zzzz/finish", `{"tool": 1}`, nil), http.StatusNotFound, &failure)
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
