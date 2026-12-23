package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
)

// No kit of the learner's own is given to a course, built or run before the learner confirms it (DECISIONS.md, entry 45): gradus says that it is not confirmed, or cannot be read, and a
// course whose goal names it is as one with no kit, Docker not asked; its folder is no course.
func TestNoKitOfTheLearnersOwnIsBuiltOrRun(t *testing.T) {
	store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
	own := kits.OwnFolder(store.Dir())
	kittest.PutOwn(t, own, "haskell")
	kittest.PutOwn(t, own, "broken")
	if err := os.Remove(filepath.Join(own, "broken", "kit.yaml")); err != nil {
		t.Fatal(err)
	}
	registry := kits.NewRegistry(kittest.Kits(t), own)
	if now := registry.Now(); len(now.Own) != 2 || now.Own[0].Err == nil || now.Own[1].Err != nil {
		t.Fatalf("the learner's own kits are %+v", now.Own)
	}
	tu := newTutorOf(t, context.Background(), store, &fake.Provider{}, registry)
	env, ide := testEnv(), testIDE()
	tu.Execute(ide, "")
	handler := signedIn(tu, env, ide, testSettings())

	for _, id := range []string{"own-haskell", "own-broken", "haskell"} {
		// The learner confirms a kit of their own on its page, which says why it cannot be read too; the
		// kit describes nothing there until then.
		page := http.StatusOK
		if id == "haskell" {
			page = http.StatusNotFound
		}
		if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/kits/"+id); response.StatusCode != page {
			t.Errorf("the page of %s is %d, want %d", id, response.StatusCode, page)
		}
		// Its tile shows it, and its picture, of a kit gradus reads.
		picture := http.StatusNotFound
		if id == "own-haskell" {
			picture = http.StatusOK
		}
		if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/kits/"+id+"/picture"); response.StatusCode != picture {
			t.Errorf("the picture of %s is %d, want %d", id, response.StatusCode, picture)
		}
		for _, path := range []string{"/kits/" + id + "/environment", "/api/kits/" + id} {
			if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path); response.StatusCode != http.StatusNotFound {
				t.Errorf("%s is %d, want 404", path, response.StatusCode)
			}
		}
	}
	for id, want := range map[string]struct {
		status int
		why    string
	}{
		"own-haskell": {http.StatusConflict, "unconfirmed"}, "own-broken": {http.StatusConflict, "unreadable"},
		"haskell": {http.StatusNotFound, ""}, "own-none": {http.StatusNotFound, ""},
	} {
		for _, response := range []*http.Response{
			getFrom(t, handler, http.MethodGet, testHost, "/api/environment/"+id),
			getFrom(t, handler, http.MethodGet, testHost, "/api/environment/"+id+"/events"),
			postTo(t, handler, "/api/environment/"+id+"/build", `{}`, nil),
		} {
			var refused map[string]string
			answer(t, response, want.status, &refused)
			if refused["error"] == "" || refused["why"] != want.why {
				t.Errorf("the environment of %s is refused with %v, want %q", id, refused, want.why)
			}
		}
	}
	created, err := store.Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(created.ID, journal.Gradus, tutor.TypeCallStarted, tutor.CallStarted{Cause: 1, Provider: "fake"}); err != nil {
		t.Fatal(err)
	}
	writeGoal(t, store, created.ID, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"own-haskell"}`)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(store.Folder(created.ID)), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	var refused map[string]string
	answer(t, postTo(t, handler, "/api/courses/"+created.ID+"/run", `{"command":["abacus","count","."],"dir":"lesson"}`, nil), http.StatusConflict, &refused)
	if want := `the course has no kit to run it in: the goal confirmed last names the learner's own kit "own-haskell", whose files, as they are now, the learner has not confirmed`; refused["error"] != want {
		t.Errorf("the run is refused with %q, want %q", refused["error"], want)
	}
	path := "/api/courses/" + created.ID + "/ide"
	for status, response := range map[int]*http.Response{
		http.StatusConflict: postTo(t, handler, path, `{}`, nil),
		http.StatusOK:       getFrom(t, handler, http.MethodGet, testHost, path),
	} {
		var got ideState
		answer(t, response, status, &got)
		if got.State.State != container.NoKit || got.Kit != "own-haskell" || got.Why != kits.Unconfirmed {
			t.Errorf("the IDE is %+v", got)
		}
	}
	if builds, asked := env.counts(); builds != 0 || asked != 0 || len(ide.ran) != 0 || len(ide.kits) != 0 || len(ide.started) != 0 {
		t.Errorf("the environment was built %d times and asked %d, the container ran %q and was asked for the kits %q", builds, asked, ide.ran, ide.kits)
	}
	var listed []course.Listed
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses"), http.StatusOK, &listed)
	if len(listed) != 1 || listed[0].ID != created.ID {
		t.Errorf("the courses are %+v", listed)
	}
}

// The stream of a kit's environment is of the kit as it is at each state, and ends once no course may
// take it.
func TestTheStreamOfAnEnvironmentFollowsItsKit(t *testing.T) {
	saved := minInterval
	minInterval = 10 * time.Millisecond
	t.Cleanup(func() { minInterval = saved })

	// The kits are changed by the stream's own goroutine alone: at its first state, its second and third.
	first := withTheKitOfTheTests(t)
	second := first
	second.Prompt = "changed"
	versions := [][]kits.Kit{{first}, {first}, {second}, {}}
	var taken []string
	all := func() kits.Snapshot {
		now := versions[0]
		if len(versions) > 1 {
			versions = versions[1:]
		}
		if len(now) > 0 {
			taken = append(taken, now[0].Prompt)
		}
		return kits.Snapshot{Kits: now}
	}
	env := testEnv()
	mux := http.NewServeMux()
	routeEnvironment(mux, env, all, func() string { return "en" })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	s := watchPath(t, strings.TrimPrefix(srv.URL, "http://"), "/api/environment/abacus/events", nil)
	for range 2 {
		if _, ok := s.next(t); !ok {
			t.Fatal("the stream ended while the kit was there")
		}
		env.notify()
	}
	if event, ok := s.next(t); ok {
		t.Errorf("the kit gone, the stream says %+v", event)
	}
	if !slices.Equal(taken, []string{first.Prompt, first.Prompt, "changed"}) {
		t.Errorf("the states are of kits of the prompts %q", taken)
	}
}
