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
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

func TestTheFinishIsConfirmed(t *testing.T) {
	tu := newTutor(t, context.Background(), &fake.Provider{})
	handler, store := signedIn(tu, testEnv(), testIDE(), testSettings()), tu.Store()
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
		err        error
		why        string
	}{
		{"no proposal", `{"tool": 3}`, http.StatusBadRequest, finish.ErrNoProposal, ""},
		{"a proposal refused", `{"tool": ` + itoa(refused) + `}`, http.StatusBadRequest, finish.ErrNoProposal, ""},
		{"an earlier proposal", `{"tool": ` + itoa(earlier) + `}`, http.StatusConflict, finish.ErrNotLatest, "replaced"},
		{"no tool", `{}`, http.StatusBadRequest, nil, ""},
		{"a field", `{"tool": 1, "x": 1}`, http.StatusBadRequest, nil, ""},
	} {
		var failure struct{ Error, Why string }
		answer(t, postTo(t, handler, path, c.body, nil), c.status, &failure)
		if failure.Error == "" || (c.err != nil && failure.Error != c.err.Error()) || failure.Why != c.why {
			t.Errorf("%s: the answer says %q, why %q", c.name, failure.Error, failure.Why)
		}
	}
	var confirmed journal.Entry
	answer(t, postTo(t, handler, path, `{"tool": `+itoa(latest)+`}`, nil), http.StatusCreated, &confirmed)
	if confirmed.Type != finish.TypeConfirmed || confirmed.By != journal.Learner || string(confirmed.Data) != `{"tool":`+itoa(latest)+`}` {
		t.Errorf("the entry is %+v", confirmed)
	}
	var failure struct{ Error, Why string }
	answer(t, postTo(t, handler, path, `{"tool": `+itoa(latest)+`}`, nil), http.StatusConflict, &failure)
	if failure.Error != finish.ErrConfirmed.Error() || failure.Why != "confirmed" {
		t.Errorf("a finish confirmed again: %q, why %q", failure.Error, failure.Why)
	}
	// A proposal before the latest goal confirmed was about another goal.
	late := called(t, store, id, finish.Name, `{"summary":"Готово."}`, false)
	draft := called(t, store, id, widget.Goal, `{"subject":"Go","why":"W2","term":"T","finish":["F"]}`, false)
	if _, err := store.Append(id, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft}); err != nil {
		t.Fatal(err)
	}
	answer(t, postTo(t, handler, path, `{"tool": `+itoa(late)+`}`, nil), http.StatusConflict, &failure)
	if failure.Error != finish.ErrBeforeGoal.Error() || failure.Why != "before-goal" {
		t.Errorf("a proposal before the latest goal: %q, why %q", failure.Error, failure.Why)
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
	var failure struct{ Error, Why string }
	answer(t, postTo(t, signedIn(tu, testEnv(), testIDE(), testSettings()), "/api/courses/"+created.ID+"/finish", `{"tool": 1}`, nil), http.StatusConflict, &failure)
	// A call running is no refusal of the proposal: the answer names none.
	if failure.Why != "" {
		t.Errorf("a confirmation while the tutor answers: why %q", failure.Why)
	}
	close(hold)
	ended(t, tu, created.ID, 2)
	answer(t, postTo(t, signedIn(tu, testEnv(), testIDE(), testSettings()), "/api/courses/2026-12-08-153012-zzzz/finish", `{"tool": 1}`, nil), http.StatusNotFound, &failure)
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

// knownOf is what the nodes say is known of the learner on each, by the node's key.
func knownOf(nodes []routeNode) map[string]string {
	out := map[string]string{}
	for _, n := range nodes {
		out[n.Key] = n.Known
	}
	return out
}

// The route gives the finish of the goal confirmed last, with the nodes as they were when it was
// confirmed, and each proposal shown with the nodes its card shows (DECISIONS.md, entry 34).
func TestTheRouteGivesTheFinish(t *testing.T) {
	handler, store := courses(t)
	id := routed(t, store)
	read := func() courseRoute {
		t.Helper()
		var got courseRoute
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/route"), http.StatusOK, &got)
		return got
	}
	if got := read(); got.Finish != nil || got.Proposals == nil || len(got.Proposals) != 0 {
		t.Errorf("a course with no proposal gives %+v and %+v", got.Finish, got.Proposals)
	}
	replaced := called(t, store, id, finish.Name, `{"summary":"Готово."}`, false)
	called(t, store, id, finish.Name, `{"summary":"Готово."}`, true)
	called(t, store, id, route.Name, `{"reason":"r","said":["memory"]}`, false)
	latest := called(t, store, id, finish.Name, `{"summary":"Готово."}`, false)
	called(t, store, id, route.Name, `{"reason":"r","add":[{"node":"leaks","title":"Утечки"}]}`, false)
	got := read()
	if got.Finish != nil || len(got.Proposals) != 2 || got.Proposals[0].Tool != replaced || got.Proposals[1].Tool != latest {
		t.Fatalf("the proposals are %+v", got.Proposals)
	}
	// The replaced one as it was shown; the latest as the route stands.
	if k := knownOf(got.Proposals[0].Nodes); len(k) != 1 || k["memory"] != "" {
		t.Errorf("the replaced card shows %v", k)
	}
	if !reflect.DeepEqual(got.Proposals[1].Nodes, got.Nodes) || len(got.Nodes) != 2 {
		t.Errorf("the latest card shows %+v, the route is %+v", got.Proposals[1].Nodes, got.Nodes)
	}

	confirmed, err := store.Append(id, journal.Learner, finish.TypeConfirmed, finish.Confirmed{Tool: latest})
	if err != nil {
		t.Fatal(err)
	}
	called(t, store, id, route.Name, `{"reason":"r","said":["leaks"]}`, false)
	got = read()
	if got.Finish == nil || !got.Finish.At.Equal(confirmed.At) {
		t.Fatalf("the finish is %+v, want at %v", got.Finish, confirmed.At)
	}
	// What is known at the finish does not change after it; the route does.
	want := map[string]string{"memory": route.SaidSo, "leaks": ""}
	if k := knownOf(got.Finish.Nodes); !reflect.DeepEqual(k, want) {
		t.Errorf("the finish shows %v, want %v", k, want)
	}
	if k := knownOf(got.Proposals[1].Nodes); !reflect.DeepEqual(k, want) {
		t.Errorf("the confirmed card shows %v, want %v", k, want)
	}
	if k := knownOf(got.Nodes); k["leaks"] != route.SaidSo {
		t.Errorf("the route after the finish is %v", k)
	}

	// A new goal confirmed has no finish yet.
	draft := called(t, store, id, widget.Goal, `{"subject":"Go","why":"W2","term":"T","finish":["F"]}`, false)
	if _, err := store.Append(id, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft}); err != nil {
		t.Fatal(err)
	}
	if got := read(); got.Finish != nil || len(got.Proposals) != 2 {
		t.Errorf("after a new goal the finish is %+v, the proposals %+v", got.Finish, got.Proposals)
	}
}

// A confirmation of the finish that names no proposal is a journal that cannot be read: the route
// says so.
func TestAFinishThatCannotBeReadIsSaid(t *testing.T) {
	handler, store := courses(t)
	id := routed(t, store)
	if _, err := store.Append(id, journal.Learner, finish.TypeConfirmed, finish.Confirmed{Tool: 2}); err != nil {
		t.Fatal(err)
	}
	var failure struct{ Error string }
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/route"), http.StatusInternalServerError, &failure)
	if failure.Error == "" {
		t.Error("the route says nothing of why it cannot be read")
	}
	// The pages need the route and the lesson alone, not the finish: they read no more of it, and
	// the course's page opens, which says what it cannot read.
	_ = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+id), "text/html; charset=utf-8")
	_ = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+id+"/lesson"), "text/html; charset=utf-8")
}
