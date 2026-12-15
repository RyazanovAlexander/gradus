package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// called appends a call of a tool with its result to the course's journal, as a call of the model
// does, and returns the call's seq.
func called(t *testing.T, store *course.Store, id, name, input string, failed bool) int64 {
	t.Helper()
	call, err := store.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: name, Input: json.RawMessage(input)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: call.Seq, Text: "done", Failed: failed}); err != nil {
		t.Fatal(err)
	}
	return call.Seq
}

// opensChat fails unless the course's path, and its lesson's, send the browser on to its chat.
func opensChat(t *testing.T, handler http.Handler, id string) {
	t.Helper()
	for _, path := range []string{"/courses/" + id, "/courses/" + id + "/lesson"} {
		response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path)
		if response.StatusCode != http.StatusSeeOther || response.Header.Get("Location") != "/courses/"+id+"/chat" {
			t.Errorf("GET %s is %d to %q, want 303 to its chat", path, response.StatusCode, response.Header.Get("Location"))
		}
	}
}

func TestACourseWithNoRouteOpensItsChat(t *testing.T) {
	handler, store := courses(t)
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	var got courseRoute
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID+"/route"), http.StatusOK, &got)
	if got.Goal != nil || got.Nodes == nil || len(got.Nodes) != 0 {
		t.Errorf("the route of a new course is %+v, want no goal and an empty list of nodes", got)
	}
	opensChat(t, handler, created.ID)
}

func TestACourseWithARouteOpensItsPage(t *testing.T) {
	handler, store := courses(t)
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	draft := called(t, store, created.ID, widget.Goal, `{"subject":"Конкурентность в Go","why":"Писать конкурентный код","term":"T","finish":["Нахожу гонку","Объясняю модель памяти"]}`, false)
	if _, err := store.Append(created.ID, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft}); err != nil {
		t.Fatal(err)
	}
	// A change refused is not in the route; the one after it is.
	called(t, store, created.ID, route.Name, `{"reason":"r","add":[{"node":"x","title":"X"}]}`, true)
	called(t, store, created.ID, route.Name, `{"reason":"r","add":[{"node":"a","title":"Горутины"},{"node":"b","title":"Паттерны","area":true,"after":["a"]},{"node":"c","title":"sync.Cond","after":["a"],"from":"a"}],"said":["a"]}`, false)

	var got courseRoute
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID+"/route"), http.StatusOK, &got)
	if got.Goal == nil || got.Goal.Why != "Писать конкурентный код" || len(got.Goal.Finish) != 2 {
		t.Errorf("the goal is %+v, want the confirmed draft", got.Goal)
	}
	want := []route.Node{
		{Key: "a", Title: "Горутины", Said: true},
		{Key: "b", Title: "Паттерны", Area: true, After: []string{"a"}},
		{Key: "c", Title: "sync.Cond", After: []string{"a"}, From: "a"},
	}
	if len(got.Nodes) != len(want) {
		t.Fatalf("the nodes are %+v, want %+v", got.Nodes, want)
	}
	for i, n := range got.Nodes {
		w := want[i]
		if n.Key != w.Key || n.Title != w.Title || n.Area != w.Area || n.From != w.From || n.Said != w.Said || len(n.After) != len(w.After) ||
			(n.Known == route.SaidSo) != w.Said {
			t.Errorf("node %d is %+v, want %+v", i, n, w)
		}
	}
	_ = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+created.ID), "text/html; charset=utf-8")
	_ = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+created.ID+"/lesson"), "text/html; charset=utf-8")
	_ = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/courses/"+created.ID+"/chat"), "text/html; charset=utf-8")
}

func TestARouteThatCannotBeReadIsSaid(t *testing.T) {
	for name, add := range map[string]func(*course.Store, string) error{
		"a call of a tool that is not one": func(store *course.Store, id string) error {
			_, err := store.Append(id, journal.Model, widget.TypeTool, map[string]int{"name": 5})
			return err
		},
		"the result of no call": func(store *course.Store, id string) error {
			_, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Tool: 99})
			return err
		},
	} {
		handler, store := courses(t)
		created, err := store.Create("Go")
		if err != nil {
			t.Fatal(err)
		}
		if err := add(store, created.ID); err != nil {
			t.Fatal(err)
		}
		var failure struct{ Error string }
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID+"/route"), http.StatusInternalServerError, &failure)
		if failure.Error == "" {
			t.Errorf("%s: the route says nothing of why it cannot be read", name)
		}
		// The course opens its chat, which shows what it can.
		opensChat(t, handler, created.ID)
	}
}
