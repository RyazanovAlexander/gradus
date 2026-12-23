package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/kits"
)

// fakeEnv is the environment of the kits with no Docker: the state of each kit's image is what the
// test sets, and a build gives the state the test chose; the kits asked for are kept.
type fakeEnv struct {
	mu      sync.Mutex
	kits    []string
	state   image.State
	onBuild image.State
	builds  int
	asked   int
	// built is the kit built last.
	built kits.Kit
	// building is called as a build is asked for, before Docker has answered.
	building func()
	// watched are the kits watched, in their order.
	watched  []string
	watchers map[chan struct{}]struct{}
	waitErr  error
	// example is that of every kit, and examples how many times it was asked to run, which it does if
	// runs says so.
	example  *example.State
	examples int
	runs     bool
	// previous is the version of every kit of the learner's own that can be put back.
	previous *kits.Previous
	// deleted are the kits asked to be deleted, and left and deleteErr what is answered.
	deleted   []string
	left      *image.Left
	deleteErr error
}

const testImage = "gradus-course:1000-1000-abacus-0123456789ab"

// testEnv is an environment whose image is not built, and whose build starts.
func testEnv() *fakeEnv {
	return &fakeEnv{
		state:    image.State{State: image.NotBuilt, Image: testImage},
		onBuild:  image.State{State: image.Building, Image: testImage},
		watchers: map[chan struct{}]struct{}{},
	}
}

func (e *fakeEnv) Building(string) bool { return e.state.State == image.Building }

func (e *fakeEnv) Delete(id string) (*image.Left, error) {
	e.deleted = append(e.deleted, id)
	return e.left, e.deleteErr
}

func (e *fakeEnv) State(_ context.Context, kit kits.Kit) image.State {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.asked++
	e.kits = append(e.kits, kit.ID)
	return e.state
}

func (e *fakeEnv) Build(_ context.Context, kit kits.Kit) image.State {
	if e.building != nil {
		e.building()
	}
	e.mu.Lock()
	e.builds++
	e.built = kit
	e.kits = append(e.kits, kit.ID)
	if e.onBuild.State == image.Building {
		e.state = e.onBuild
	}
	state := e.onBuild
	e.mu.Unlock()
	e.notify()
	return state
}

func (e *fakeEnv) Example(kits.Kit) *example.State {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.example
}

// Failure is the state the test set, if it is of a build that failed.
func (e *fakeEnv) Failure(kits.Kit) (image.State, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.state, e.state.State == image.Failed && e.state.ExitCode != nil
}

func (e *fakeEnv) Previous(context.Context, kits.Kit) *kits.Previous {
	return e.previous
}

func (e *fakeEnv) RunExample(_ context.Context, _ kits.Kit) (image.State, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.examples++
	if e.runs {
		e.example = &example.State{State: example.Running}
	}
	return e.state, e.runs
}

func (e *fakeEnv) Watch(kit string) (<-chan struct{}, func()) {
	changed := make(chan struct{}, 1)
	e.mu.Lock()
	e.watched = append(e.watched, kit)
	e.watchers[changed] = struct{}{}
	e.mu.Unlock()
	return changed, func() {
		e.mu.Lock()
		delete(e.watchers, changed)
		e.mu.Unlock()
	}
}

func (e *fakeEnv) Wait(context.Context) error {
	return e.waitErr
}

// set changes the state, as a build does, and says so to the watchers.
func (e *fakeEnv) set(state image.State) {
	e.mu.Lock()
	e.state = state
	e.mu.Unlock()
	e.notify()
}

func (e *fakeEnv) notify() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for changed := range e.watchers {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
}

func (e *fakeEnv) counts() (builds, asked int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.builds, e.asked
}

func environmentHandler(t *testing.T, env *fakeEnv) http.Handler {
	t.Helper()
	return signedIn(newTutor(t, context.Background(), &fake.Provider{}), env, testIDE(), testSettings())
}

func TestTheEnvironmentIsAskedAnewOnEachRead(t *testing.T) {
	env := testEnv()
	handler := environmentHandler(t, env)
	response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/environment/abacus")
	body := served(t, response, "application/json; charset=utf-8")
	if want := `{"state":"not-built","image":"` + testImage + `"}` + "\n"; string(body) != want {
		t.Errorf("the state is %s, want %s", body, want)
	}

	code := 1
	failed := image.State{
		State: image.Failed, Image: testImage,
		Step:      &image.Step{N: 3, Of: 8, Name: "Костяшки"},
		StartedAt: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC),
		Output:    []string{"#7 ERROR: process did not complete"},
		ExitCode:  &code,
		Error:     "ERROR: failed to build",
	}
	env.set(failed)
	body = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/environment/abacus"), "application/json; charset=utf-8")
	want := `{"state":"failed","image":"` + testImage + `","step":{"n":3,"of":8,"name":"Beads"},` +
		`"startedAt":"2026-12-10T09:00:00Z","output":["#7 ERROR: process did not complete"],"exitCode":1,"error":"ERROR: failed to build"}` + "\n"
	if string(body) != want {
		t.Errorf("the state is\n%s\nwant\n%s", body, want)
	}
	// In Russian, the step is named as the Dockerfile names it.
	body = served(t, getFrom(t, signedIn(newTutor(t, context.Background(), &fake.Provider{}), env, testIDE(), inRussian()), http.MethodGet, "127.0.0.1:8158", "/api/environment/abacus"), "application/json; charset=utf-8")
	if !strings.Contains(string(body), `"name":"Костяшки"`) {
		t.Errorf("the state in Russian is %s", body)
	}
	if _, asked := env.counts(); asked != 3 {
		t.Errorf("the environment was asked %d times, want 3: once for each read", asked)
	}
}

func TestABuildIsAnsweredByTheStateItLeaves(t *testing.T) {
	cases := []struct {
		state  string
		status int
	}{
		{image.Building, http.StatusAccepted},
		{image.Built, http.StatusOK},
		{image.NoDocker, http.StatusConflict},
		{image.NoAccess, http.StatusConflict},
		{image.Unsupported, http.StatusConflict},
		{image.Failed, http.StatusConflict},
	}
	for _, c := range cases {
		env := testEnv()
		env.onBuild = image.State{State: c.state, Image: testImage}
		var got image.State
		answer(t, postTo(t, environmentHandler(t, env), "/api/environment/abacus/build", `{}`, nil), c.status, &got)
		if got.State != c.state {
			t.Errorf("%s: the answer says %q", c.state, got.State)
		}
		if builds, _ := env.counts(); builds != 1 {
			t.Errorf("%s: the build was asked for %d times, want 1", c.state, builds)
		}
	}
}

func TestABuildIsRefusedToAnotherSiteAndToABodyNotJSON(t *testing.T) {
	env := testEnv()
	handler := environmentHandler(t, env)
	cases := []struct {
		body   string
		header map[string]string
		status int
	}{
		{`{}`, map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, http.StatusForbidden},
		{``, map[string]string{"Content-Type": "text/plain"}, http.StatusUnsupportedMediaType},
		{`{"force": true}`, nil, http.StatusBadRequest},
		{`{} {}`, nil, http.StatusBadRequest},
	}
	for _, c := range cases {
		response := postTo(t, handler, "/api/environment/abacus/build", c.body, c.header)
		if response.StatusCode != c.status {
			t.Errorf("%q %v: the answer is %d, want %d", c.body, c.header, response.StatusCode, c.status)
		}
	}
	if builds, _ := env.counts(); builds != 0 {
		t.Errorf("a refused request started %d builds", builds)
	}
	response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/environment/abacus/build")
	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET of the build is %d, want 405", response.StatusCode)
	}
}

// liveEnvironment serves the environment on a free port and gives its address.
func liveEnvironment(t *testing.T, env *fakeEnv) string {
	t.Helper()
	srv := httptest.NewServer(environmentHandler(t, env))
	t.Cleanup(srv.Close)
	return strings.TrimPrefix(srv.URL, "http://")
}

// stateOf is the state an event of the environment's stream gives.
func stateOf(t *testing.T, event sse) image.State {
	t.Helper()
	if event.name != "state" {
		t.Fatalf("the event is %+v, want a state", event)
	}
	var state image.State
	if err := json.Unmarshal([]byte(event.data), &state); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestTheStreamOfTheEnvironmentGivesItsStateAtMostFourTimesASecond(t *testing.T) {
	saved := minInterval
	minInterval = 300 * time.Millisecond
	t.Cleanup(func() { minInterval = saved })

	env := testEnv()
	s := watchPath(t, liveEnvironment(t, env), "/api/environment/abacus/events", nil)
	if s.response.Header.Get("Content-Type") != "text/event-stream" {
		t.Errorf("the stream's type is %q", s.response.Header.Get("Content-Type"))
	}
	first, _ := s.next(t)
	if got := stateOf(t, first); got.State != image.NotBuilt {
		t.Fatalf("the stream begins with %+v, want the state not built", got)
	}

	// A build that writes fifty lines at once: the page is given far fewer states, the last one
	// among them.
	began := time.Now()
	for i := 1; i <= 50; i++ {
		env.set(image.State{State: image.Building, Image: testImage, Step: &image.Step{N: 2, Of: 8}, Output: []string{strings.Repeat("x", i)}})
	}
	var got []image.State
	for {
		event, _ := s.next(t)
		state := stateOf(t, event)
		got = append(got, state)
		if len(state.Output) == 1 && len(state.Output[0]) == 50 {
			break
		}
	}
	if len(got) > 2 {
		t.Errorf("fifty changes at once gave %d states, want at most two", len(got))
	}
	if elapsed := time.Since(began); len(got) == 2 && elapsed < minInterval {
		t.Errorf("two states came %v apart, want at least %v", elapsed, minInterval)
	}

	env.set(image.State{State: image.Built, Image: testImage})
	event, _ := s.next(t)
	if state := stateOf(t, event); state.State != image.Built {
		t.Errorf("the end of the build is %+v, want built", state)
	}
}

func TestTheStreamOfTheEnvironmentKeepsItsConnection(t *testing.T) {
	saved := heartbeat
	heartbeat = 100 * time.Millisecond
	t.Cleanup(func() { heartbeat = saved })

	addr := liveEnvironment(t, testEnv())
	s := watchPath(t, addr, "/api/environment/abacus/events", nil)
	s.next(t)
	if event, _ := s.next(t); event.comment != "ping" {
		t.Errorf("after a while with nothing to say the stream gave %+v, want the comment ping", event)
	}

	request, err := http.NewRequest(http.MethodHead, "http://"+addr+"/api/environment/abacus/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	body, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusOK || len(body) != 0 {
		t.Errorf("HEAD of the stream is %d with %q, want 200 and the headers alone", response.StatusCode, body)
	}
}

func TestAStopWaitsForTheBuild(t *testing.T) {
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	env := testEnv()
	env.waitErr = errors.New("the build of the image did not end")
	served := make(chan error, 1)
	go func() {
		served <- Serve(ctx, listener, newTutor(t, ctx, &fake.Provider{}), env, testIDE(), testSettings(), testToken)
	}()
	cancel()
	select {
	case err := <-served:
		if err == nil || !strings.Contains(err.Error(), "the build of the image did not end") {
			t.Errorf("the stop says %v, want the build that did not end", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Serve did not return")
	}
}

func TestABuildIsKilledBeforeAStopEnds(t *testing.T) {
	// A stop waits shutdownTimeout for a build; docker's group is killed before that.
	if docker.StopDelay >= shutdownTimeout {
		t.Errorf("docker is killed %v after a cancel, and a stop waits %v", docker.StopDelay, shutdownTimeout)
	}
}

// The environment is the kit's of the address: its state and its build are asked of that kit, and a
// kit gradus does not have is not found.
func TestTheEnvironmentIsOfTheKitOfTheAddress(t *testing.T) {
	env := testEnv()
	handler := environmentHandler(t, env)
	served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/environment/abacus"), "application/json; charset=utf-8")
	answer(t, postTo(t, handler, "/api/environment/abacus/build", `{}`, nil), http.StatusAccepted, &image.State{})
	env.mu.Lock()
	asked := slices.Clone(env.kits)
	env.mu.Unlock()
	if !slices.Equal(asked, []string{"abacus", "abacus"}) {
		t.Errorf("the kits asked for are %q", asked)
	}
	for _, path := range []string{"/api/environment/none", "/api/environment/none/events"} {
		if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", path); response.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s is %d, want 404", path, response.StatusCode)
		}
	}
	if response := postTo(t, handler, "/api/environment/none/build", `{}`, nil); response.StatusCode != http.StatusNotFound {
		t.Errorf("a build of no kit is %d, want 404", response.StatusCode)
	}
	if builds, _ := env.counts(); builds != 1 {
		t.Errorf("the builds are %d, want 1", builds)
	}
}
