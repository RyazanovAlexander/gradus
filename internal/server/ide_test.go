package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/settings"
	"github.com/RyazanovAlexander/gradus/kits"
)

// fakeIDE is the IDE of the courses with no Docker: the state of a course is what the test sets,
// the image built for one it has not; a start gives the state the test chose, and the bridge is the
// transport the test gives.
type fakeIDE struct {
	mu       sync.Mutex
	states   map[string]image.State
	onStart  image.State
	startErr error
	started  []string // "id workspace"
	// kits are the kits of the courses asked for, started, or run in, by their ids, "" for none.
	kits      []string
	pages     map[string]int
	transport http.RoundTripper
	watchers  map[chan struct{}]struct{}
	waitErr   error
	// ran are the commands run, "id workspace dir limit: argv", which give result, or execErr.
	ran     []string
	result  container.Result
	execErr error
	// shown are the paths shown, "id path", which give the area ide, or showErr; folders shows
	// folders too; hidden is a path the environment does not show, none with "".
	shown   []string
	showErr error
	folders bool
	hidden  string
	// repainted counts the themes the IDEs were turned to.
	repainted int
	// rekitted are the kits the courses' goals named, "id kit", each told to the watchers.
	rekitted []string
	// removed are the courses whose containers were removed, which gives removeErr.
	removed   []string
	removeErr error
	// living is the kit of the container every course lives from, the zero kit for none; woken counts
	// the times every page was told to take its state again.
	living kits.Kit
	woken  int
	// onStarting is called at each start with how many there were; its error is the start's.
	onStarting func(tries int) error
}

func (f *fakeIDE) Shows(_ kits.Kit, path string, dir bool) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return path != f.hidden && (!dir || f.folders)
}

func (f *fakeIDE) Show(_ context.Context, id, path string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.shown = append(f.shown, id+" "+path)
	if f.showErr != nil {
		return "", f.showErr
	}
	return container.AreaIDE, nil
}

func testIDE() *fakeIDE {
	return &fakeIDE{
		states:   map[string]image.State{},
		onStart:  image.State{State: container.Starting, Image: testImage},
		pages:    map[string]int{},
		watchers: map[chan struct{}]struct{}{},
	}
}

func (f *fakeIDE) State(_ context.Context, id string, kit kits.Kit) image.State {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.kits = append(f.kits, kit.ID)
	if state, ok := f.states[id]; ok {
		return state
	}
	return image.State{State: image.Built, Image: testImage}
}

func (f *fakeIDE) Start(_ context.Context, id string, kit kits.Kit, workspace string) (image.State, error) {
	f.mu.Lock()
	f.kits = append(f.kits, kit.ID)
	f.started = append(f.started, id+" "+workspace)
	tries, onStarting := len(f.started), f.onStarting
	state, err := f.onStart, f.startErr
	f.mu.Unlock()
	if onStarting != nil {
		if err := onStarting(tries); err != nil {
			return image.State{}, err
		}
	}
	return state, err
}

func (f *fakeIDE) Watch(string) (<-chan struct{}, func()) {
	changed := make(chan struct{}, 1)
	f.mu.Lock()
	f.watchers[changed] = struct{}{}
	f.mu.Unlock()
	return changed, func() {
		f.mu.Lock()
		delete(f.watchers, changed)
		f.mu.Unlock()
	}
}

// Rekit keeps the kit the goal of the course named, and tells the watchers.
func (f *fakeIDE) Rekit(id, kit string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rekitted = append(f.rekitted, id+" "+kit)
	f.tell()
}

// Living is the container the test says the course lives from, by its kit's id.
func (f *fakeIDE) Living(_, kit string) (image.State, kits.Kit, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if kit == "" || f.living.ID != kit {
		return image.State{}, kits.Kit{}, false
	}
	return image.State{State: container.Running, Image: testImage}, f.living, true
}

// Wake tells the watchers, and counts.
func (f *fakeIDE) Wake() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.woken++
	f.tell()
}

// tell tells the watchers; mu is held.
func (f *fakeIDE) tell() {
	for changed := range f.watchers {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
}

func (f *fakeIDE) Hold(id string) func() {
	f.mu.Lock()
	f.pages[id]++
	f.mu.Unlock()
	return func() {
		f.mu.Lock()
		f.pages[id]--
		f.mu.Unlock()
	}
}

func (f *fakeIDE) Remove(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removed = append(f.removed, id)
	return f.removeErr
}

func (f *fakeIDE) Transport(string) http.RoundTripper {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.transport
}

func (f *fakeIDE) Wait(context.Context) error {
	return f.waitErr
}

func (f *fakeIDE) Exec(_ context.Context, id string, kit kits.Kit, workspace, dir string, argv []string, limit time.Duration) (container.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.kits = append(f.kits, kit.ID)
	f.ran = append(f.ran, fmt.Sprintf("%s %s %s %v: %s", id, workspace, dir, limit, strings.Join(argv, " ")))
	return f.result, f.execErr
}

// set changes the state of the course, and says so to the watchers, as many times as given.
func (f *fakeIDE) set(id string, state image.State, times int) {
	f.mu.Lock()
	f.states[id] = state
	f.mu.Unlock()
	for range times {
		f.mu.Lock()
		for changed := range f.watchers {
			select {
			case changed <- struct{}{}:
			default:
			}
		}
		f.mu.Unlock()
	}
}

func (f *fakeIDE) pagesOf(id string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pages[id]
}

// withCourse is a handler of a tutor of the test's own with the IDE, and the id of a course made in
// it.
func withCourse(t *testing.T, ide *fakeIDE) (http.Handler, *course.Store, string) {
	t.Helper()
	tu := newTutor(t, context.Background(), &fake.Provider{})
	tu.Execute(ide, "")
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	return signedIn(tu, testEnv(), ide, testSettings()), tu.Store(), created.ID
}

// testHost is the host the tests ask gradus's own pages at.
const testHost = "127.0.0.1:8158"

// bridged is the path of the IDE of the course with the id, with the key of the tests' gradus in it.
func bridged(id string) string {
	return "/ide/" + id + "/" + testToken.Key("ide:"+id) + "/"
}

func ideStateOf(t *testing.T, data string) ideState {
	t.Helper()
	var state ideState
	if err := json.Unmarshal([]byte(data), &state); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return state
}

func TestTheStateOfTheIDEIsTheImagesUntilAContainerStarts(t *testing.T) {
	ide := testIDE()
	handler, _, id := withCourse(t, ide)

	var got ideState
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/ide"), http.StatusOK, &got)
	if got.State.State != image.Built || got.Address != "" {
		t.Errorf("with no container the IDE is %+v, want the image built and no address", got)
	}

	building := image.State{State: image.Building, Image: testImage, Step: &image.Step{N: 3, Of: 8, Name: "Go"}, Output: []string{"#7 [3/8] RUN …"}}
	ide.set(id, building, 0)
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/ide"), http.StatusOK, &got)
	if got.State.State != image.Building || got.Step == nil || got.Step.N != 3 || len(got.Output) != 1 || got.Address != "" {
		t.Errorf("while the image builds the IDE is %+v, want the build's step and output, and no address", got)
	}

	for _, state := range []string{container.Starting, container.Running, container.Crashed} {
		ide.set(id, image.State{State: state, Image: testImage}, 0)
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/ide"), http.StatusOK, &got)
		if got.State.State != state || got.Address != ideAddress(id, testHost, testToken) {
			t.Errorf("a container %s is %+v, want its address", state, got)
		}
	}

	// A container not started for want of Docker's limits has no address, and says which.
	ide.set(id, image.State{State: container.NoLimits, Image: testImage, Error: "Docker cannot", Lacks: []string{"memory", "pids"}}, 0)
	raw, err := io.ReadAll(getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+id+"/ide").Body)
	if body := string(raw); err != nil || !strings.Contains(body, `"state":"no-limits"`) || !strings.Contains(body, `"lacks":["memory","pids"]`) || strings.Contains(body, `"address"`) {
		t.Errorf("with no limits the IDE is %s", body)
	}
	ide.set(id, image.State{State: container.Running, Image: testImage}, 0)

	// The port of the address is that the page was asked for at, whichever gradus's name.
	for host, address := range map[string]string{
		"localhost:9000": "http://" + id + ".localhost:9000" + bridged(id),
		"localhost":      "http://" + id + ".localhost" + bridged(id),
	} {
		answer(t, getFrom(t, handler, http.MethodGet, host, "/api/courses/"+id+"/ide"), http.StatusOK, &got)
		if got.Address != address {
			t.Errorf("for a page at %s the address is %q, want %q", host, got.Address, address)
		}
	}

	var failure map[string]string
	answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/2026-12-10-120000-zzzz/ide"), http.StatusNotFound, &failure)
}

// The step of the build of the course's kit's image is named as the kit names it in the language of
// the interface.
func TestTheStepOfTheIDEIsNamedInTheLanguageOfTheInterface(t *testing.T) {
	building := image.State{State: image.Building, Image: testImage, Step: &image.Step{N: 1, Of: 2, Name: "Костяшки"}}
	kit := withTheKitOfTheTests(t)
	for _, c := range []struct {
		set  *fakeSettings
		name string
	}{{testSettings(), "Beads"}, {inRussian(), "Костяшки"}} {
		ide := testIDE()
		tu := newTutor(t, context.Background(), &fake.Provider{})
		created, err := tu.Store().Create("Go")
		if err != nil {
			t.Fatal(err)
		}
		writeGoal(t, tu.Store(), created.ID, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"`+kittest.ID+`"}`)
		handler := signedIn(tu, testEnv(), ide, c.set)
		ide.set(created.ID, building, 0)
		ide.onStart = building

		var got ideState
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID+"/ide"), http.StatusOK, &got)
		if got.Step == nil || got.Step.Name != c.name {
			t.Errorf("in %s the state is %+v, want the step %q", c.set.Language(), got, c.name)
		}
		answer(t, postTo(t, handler, "/api/courses/"+created.ID+"/ide", `{}`, nil), http.StatusConflict, &got)
		if got.Step == nil || got.Step.Name != c.name {
			t.Errorf("in %s the start is %+v, want the step %q", c.set.Language(), got, c.name)
		}
		states, stop := watchIDE(context.Background(), "http://x", ide, testEnv(), created.ID, func() kits.Named { return kits.Named{ID: kit.ID, Standing: kits.Ready, Kit: kit} }, c.set.Language)
		if state := <-states; state.Step == nil || state.Step.Name != c.name {
			t.Errorf("in %s the stream gives %+v, want the step %q", c.set.Language(), state, c.name)
		}
		stop()
		// The stored state keeps the Dockerfile's name: the language names only what is sent.
		if ide.State(context.Background(), created.ID, kit).Step.Name != "Костяшки" {
			t.Error("the state of the IDE was changed")
		}
	}
}

func TestTheIDEIsStartedByTheLessonsPage(t *testing.T) {
	ide := testIDE()
	handler, store, id := withCourse(t, ide)
	path := "/api/courses/" + id + "/ide"

	var got ideState
	answer(t, postTo(t, handler, path, `{}`, nil), http.StatusAccepted, &got)
	if got.State.State != container.Starting || got.Address != ideAddress(id, testHost, testToken) {
		t.Errorf("a start gave %+v, want starting with the address", got)
	}
	if want := id + " " + course.WorkspacePath(store.Folder(id)); len(ide.started) != 1 || ide.started[0] != want {
		t.Errorf("the starts are %q, want %q", ide.started, want)
	}

	ide.onStart = image.State{State: container.Running, Image: testImage}
	answer(t, postTo(t, handler, path, `{}`, nil), http.StatusOK, &got)
	if got.State.State != container.Running {
		t.Errorf("a start of one running gave %+v", got)
	}

	// With no image to start from nothing starts, and the page is told the image's state.
	for _, state := range []string{image.NotBuilt, image.Building, image.Failed, image.NoDocker, image.NoAccess, image.Unsupported} {
		ide.onStart = image.State{State: state, Image: testImage}
		got = ideState{}
		answer(t, postTo(t, handler, path, `{}`, nil), http.StatusConflict, &got)
		if got.State.State != state || got.Address != "" {
			t.Errorf("a start with the image %s gave %+v, want that state and no address", state, got)
		}
	}

	ide.startErr = container.ErrStopping
	var failure map[string]string
	answer(t, postTo(t, handler, path, `{}`, nil), http.StatusServiceUnavailable, &failure)
	ide.startErr = errors.New("a fault")
	answer(t, postTo(t, handler, path, `{}`, nil), http.StatusInternalServerError, &failure)
}

func TestAStartOfTheIDEThatIsNotOneIsRefused(t *testing.T) {
	ide := testIDE()
	handler, _, id := withCourse(t, ide)
	cases := []struct {
		path, body string
		header     map[string]string
		status     int
	}{
		{"/api/courses/" + id + "/ide", `{}`, map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, http.StatusForbidden},
		{"/api/courses/" + id + "/ide", ``, map[string]string{"Content-Type": "text/plain"}, http.StatusUnsupportedMediaType},
		{"/api/courses/" + id + "/ide", `{"now": true}`, nil, http.StatusBadRequest},
		{"/api/courses/2026-12-10-120000-zzzz/ide", `{}`, nil, http.StatusNotFound},
	}
	for _, c := range cases {
		response := postTo(t, handler, c.path, c.body, c.header)
		if response.StatusCode != c.status {
			t.Errorf("%s %q %v: the answer is %d, want %d", c.path, c.body, c.header, response.StatusCode, c.status)
		}
	}
	if len(ide.started) != 0 {
		t.Errorf("a refused request started %q", ide.started)
	}
}

func TestTheStreamOfACourseHoldsItsIDEAndGivesItsState(t *testing.T) {
	saved := minInterval
	minInterval = 50 * time.Millisecond
	t.Cleanup(func() { minInterval = saved })

	ide := testIDE()
	addr, tu, _, _ := liveWith(t, &fake.Provider{}, ide)
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	s := watch(t, addr, id, nil)
	first := nextIDE(t, s)
	if first.State.State != image.Built || first.Address != "" {
		t.Errorf("the stream's first state of the IDE is %+v, want the image built", first)
	}
	if pages := ide.pagesOf(id); pages != 1 {
		t.Errorf("with a stream open the course has %d pages, want 1", pages)
	}
	second := watch(t, addr, id, nil)
	nextIDE(t, second)
	if pages := ide.pagesOf(id); pages != 2 {
		t.Errorf("with two streams open the course has %d pages, want 2", pages)
	}

	// The same state again is not sent; a new one is.
	ide.set(id, image.State{State: image.Built, Image: testImage}, 3)
	ide.set(id, image.State{State: container.Running, Image: testImage}, 1)
	if got := nextIDE(t, s); got.State.State != container.Running || got.Address != ideAddress(id, addr, testToken) {
		t.Errorf("the next state is %+v, want the container running", got)
	}

	_ = second.response.Body.Close()
	deadline := time.Now().Add(5 * time.Second)
	for ide.pagesOf(id) != 1 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if pages := ide.pagesOf(id); pages != 1 {
		t.Errorf("a stream closed leaves %d pages, want 1", pages)
	}
}

func TestTheStateOfTheIDEComesAtMostOnceInTheInterval(t *testing.T) {
	saved := minInterval
	minInterval = 300 * time.Millisecond
	t.Cleanup(func() { minInterval = saved })

	ide := testIDE()
	addr, tu, _, _ := liveWith(t, &fake.Provider{}, ide)
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	s := watch(t, addr, created.ID, nil)
	nextIDE(t, s)
	began := time.Now()
	for i := 1; i <= 50; i++ {
		ide.set(created.ID, image.State{State: image.Building, Image: testImage, Output: []string{strings.Repeat("x", i)}}, 1)
	}
	var got []ideState
	for {
		state := nextIDE(t, s)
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
}

// nextIDE is the next state of the IDE the stream gives.
func nextIDE(t *testing.T, s *stream) ideState {
	t.Helper()
	select {
	case event, ok := <-s.ides:
		if !ok {
			t.Fatal("the stream ended")
		}
		return ideStateOf(t, event.data)
	case <-time.After(5 * time.Second):
		t.Fatal("the stream gave no state of the IDE for 5 s")
		return ideState{}
	}
}

func TestAStopWaitsForTheContainers(t *testing.T) {
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ide := testIDE()
	ide.waitErr = errors.New("the containers of the courses did not stop")
	served := make(chan error, 1)
	go func() {
		served <- Serve(ctx, listener, newTutor(t, ctx, &fake.Provider{}), testEnv(), ide, testSettings(), testToken)
	}()
	cancel()
	select {
	case err := <-served:
		if err == nil || !strings.Contains(err.Error(), "did not stop") {
			t.Errorf("the stop says %v, want the containers that did not stop", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Serve did not return")
	}
}

// codeServer is a server that answers as code-server would, for the bridge: a request with what it
// was sent, under code-server's own headers of a file, and a WebSocket that echoes each line.
func codeServer(t *testing.T) (http.RoundTripper, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") == "websocket" {
			conn, buf, err := http.NewResponseController(w).Hijack()
			if err != nil {
				return
			}
			defer func() { _ = conn.Close() }()
			_, _ = buf.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n")
			_ = buf.Flush()
			for {
				line, err := buf.ReadString('\n')
				if err != nil {
					return
				}
				_, _ = buf.WriteString(line)
				_ = buf.Flush()
			}
		}
		if r.URL.Path == "/slow" {
			w.Header().Set("X-Frame-Options", "DENY")
			_, _ = io.WriteString(w, "first ")
			_ = http.NewResponseController(w).Flush()
			time.Sleep(3 * writeTimeoutOfTest)
			_, _ = io.WriteString(w, "last")
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		w.Header().Set("Referrer-Policy", "unsafe-url")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Type", "text/html")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"path": r.URL.Path, "rawPath": r.URL.RawPath, "query": r.URL.RawQuery, "host": r.Host, "method": r.Method,
		})
	}))
	t.Cleanup(srv.Close)
	// The fake dialer: every connection of the bridge goes to the server, whatever address it is for.
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", srv.Listener.Addr().String())
	}}
	t.Cleanup(transport.CloseIdleConnections)
	return transport, srv
}

func TestTheBridgePassesCodeServerAsItIs(t *testing.T) {
	ide := testIDE()
	ide.transport, _ = codeServer(t)
	handler, _, id := withCourse(t, ide)

	host := id + ".localhost:8158"
	response := getFrom(t, handler, http.MethodGet, host, bridged(id)+"vscode-remote-resource?path=/workspace/x.html")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("the bridge is %d", response.StatusCode)
	}
	// code-server's headers, not gradus's: a file of workspace/ keeps its sandbox, and the
	// workbench is not refused its frame.
	// code-server's policy as it gave it, and the bridge's beside it: no site but gradus, at either
	// of its names, frames the IDE, and the IDE loads and sends nothing past its own origin.
	policies := []string{
		"default-src 'none'; sandbox",
		"frame-ancestors 'self' http://127.0.0.1:8158 http://localhost:8158",
		"default-src 'self' data: blob: 'unsafe-inline' 'unsafe-eval' https://*.vscode-resource.vscode-cdn.net; " +
			"connect-src 'self' data: blob: ws://" + host + " https://*.vscode-resource.vscode-cdn.net; form-action 'self'",
	}
	if got := response.Header.Values("Content-Security-Policy"); !slices.Equal(got, policies) {
		t.Errorf("Content-Security-Policy is %q, want %q", got, policies)
	}
	// The interface's own policy of the Referer first, and after it, which a browser takes, that no other
	// site is told the address, with the key in it.
	if got := response.Header.Values("Referrer-Policy"); !slices.Equal(got, []string{"unsafe-url", "same-origin"}) {
		t.Errorf("Referrer-Policy is %q", got)
	}
	if got := response.Header.Values("X-Frame-Options"); len(got) != 0 {
		t.Errorf("X-Frame-Options is %q, want none: it knows no other origin than the IDE's", got)
	}
	if got := response.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options is %q", got)
	}
	if got := response.Header.Get("Cache-Control"); got != "" {
		t.Errorf("gradus's own Cache-Control, %q, is on code-server's answer", got)
	}
	var sent map[string]string
	if err := json.NewDecoder(response.Body).Decode(&sent); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"path": "/vscode-remote-resource", "rawPath": "", "query": "path=/workspace/x.html", "host": host, "method": "GET"}
	if fmt.Sprint(sent) != fmt.Sprint(want) {
		t.Errorf("code-server was sent %v, want %v", sent, want)
	}

	// An escaped path stays escaped.
	response = getFrom(t, handler, http.MethodGet, host, bridged(id)+"a%2Fb/c")
	sent = map[string]string{}
	if err := json.NewDecoder(response.Body).Decode(&sent); err != nil {
		t.Fatal(err)
	}
	if sent["path"] != "/a/b/c" || sent["rawPath"] != "/a%2Fb/c" || sent["host"] != host {
		t.Errorf("an escaped path reached code-server as %v", sent)
	}

	// The course's address with no slash is sent to the one with it, whose relative addresses work.
	response = getFrom(t, handler, http.MethodGet, host, strings.TrimSuffix(bridged(id), "/")+"?folder=/workspace")
	if response.StatusCode != http.StatusPermanentRedirect || response.Header.Get("Location") != bridged(id)+"?folder=/workspace" {
		t.Errorf("/ide/{id}/{key} is %d to %q", response.StatusCode, response.Header.Get("Location"))
	}
}

func TestTheBridgeChecksTheHostAndTheSite(t *testing.T) {
	ide := testIDE()
	ide.transport, _ = codeServer(t)
	handler, _, id := withCourse(t, ide)

	for _, host := range []string{"evil.example:8158", "evil.example", "10.0.0.1:8158"} {
		if got := getFrom(t, handler, http.MethodGet, host, bridged(id)).StatusCode; got != http.StatusMisdirectedRequest {
			t.Errorf("the bridge at host %q is %d, want 421", host, got)
		}
	}
	for site, want := range map[string]int{"cross-site": http.StatusForbidden, "same-site": http.StatusForbidden, "same-origin": http.StatusOK} {
		request := httptest.NewRequest(http.MethodPost, bridged(id)+"mint-key", strings.NewReader("{}"))
		request.Host = id + ".localhost:8158"
		request.Header.Set("Sec-Fetch-Site", site)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Errorf("a %s POST through the bridge is %d, want %d", site, recorder.Code, want)
		}
	}
}

// The IDE and gradus are of two origins, and a course's IDE of another than another course's
// (DECISIONS.md, entry 45): gradus's names have no bridge, and the IDE's has nothing else.
func TestTheIDEHasAnOriginOfItsOwn(t *testing.T) {
	ide := testIDE()
	ide.transport, _ = codeServer(t)
	handler, store, id := withCourse(t, ide)
	other, err := store.Create("Rust")
	if err != nil {
		t.Fatal(err)
	}
	own := id + ".localhost"
	for _, c := range []struct {
		host, path string
		want       int
	}{
		// The IDE, by its name in any case, with the dot of the root, on any port and on none.
		{own + ":8158", bridged(id), http.StatusOK},
		{own + ":9000", bridged(id), http.StatusOK},
		{own, bridged(id), http.StatusOK},
		{strings.ToUpper(own) + ":8158", bridged(id), http.StatusOK},
		{own + ".:8158", bridged(id), http.StatusOK},
		{own + ".", bridged(id), http.StatusOK},
		// gradus's own names have none.
		{testHost, bridged(id), http.StatusNotFound},
		{"localhost:8158", bridged(id), http.StatusNotFound},
		{"localhost.:8158", bridged(id), http.StatusTemporaryRedirect}, // to localhost, where there is none
		{testHost, "/ide/" + id, http.StatusNotFound},
		// The IDE's has nothing of gradus's.
		{own + ":8158", "/", http.StatusNotFound},
		{own + ":8158", "/ide/", http.StatusNotFound},
		{own + ":8158", "/api/courses", http.StatusNotFound},
		{own + ":8158", "/api/courses/" + id + "/ide", http.StatusNotFound},
		{own + ":8158", "/courses/" + id + "/lesson", http.StatusNotFound},
		{own + ".:8158", "/api/settings", http.StatusNotFound},
		{strings.ToUpper(own), "/api/settings", http.StatusNotFound},
		// Nor another course's, nor a course of no such name.
		{own + ":8158", bridged(other.ID), http.StatusNotFound},
		{other.ID + ".localhost:8158", bridged(id), http.StatusNotFound},
		{"x." + own + ":8158", bridged(id), http.StatusNotFound},
		{own + ".localhost:8158", bridged(id), http.StatusNotFound},
		{"127.0.0.1.localhost:8158", "/api/courses", http.StatusNotFound},
		{".localhost:8158", "/ide//", http.StatusForbidden},
		{own + "..:8158", bridged(id), http.StatusMisdirectedRequest},
		{id + ".evil.example:8158", bridged(id), http.StatusMisdirectedRequest},
		{id + ":8158", bridged(id), http.StatusMisdirectedRequest},
	} {
		if got := getFrom(t, handler, http.MethodGet, c.host, c.path).StatusCode; got != c.want {
			t.Errorf("GET %s at %s is %d, want %d", c.path, c.host, got, c.want)
		}
	}

	// To gradus the IDE is another site: what changes anything is refused to it, a request a browser
	// sends with no preflight too.
	for _, site := range []string{"cross-site", "same-site"} {
		for _, contentType := range []string{"text/plain", "application/json"} {
			response := postTo(t, handler, "/api/courses", `{"request": "Go"}`, map[string]string{
				"Sec-Fetch-Site": site, "Origin": "http://" + own + ":8158", "Content-Type": contentType,
			})
			if response.StatusCode != http.StatusForbidden {
				t.Errorf("a %s POST of the IDE's as %s is %d, want 403", site, contentType, response.StatusCode)
			}
		}
	}
	if courses, err := store.List(); err != nil || len(courses) != 2 {
		t.Errorf("there are %d courses, %v, want the two of the test", len(courses), err)
	}
}

// What a GET of gradus's brings about, which a page of the IDE's origin may send though it reads no
// answer: none starts a container or a build, writes an entry or calls the model.
func TestAGETChangesNothing(t *testing.T) {
	ide, env := testIDE(), testEnv()
	model := &fake.Provider{}
	courses := filepath.Join(t.TempDir(), "courses")
	kittest.PutOwn(t, kits.OwnFolder(courses), "haskell")
	tu := newTutorOf(t, context.Background(), course.NewStore(courses), model, kits.NewRegistry(kittest.Kits(t), kits.OwnFolder(courses)))
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	before, err := tu.Store().Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	handler := signedIn(tu, env, ide, testSettings())
	for _, path := range []string{
		"/", "/courses", "/courses/" + id, "/courses/" + id + "/chat", "/courses/" + id + "/lesson", "/kits", "/kits/" + kittest.ID, "/kits/own-haskell", "/settings",
		"/kits/" + kittest.ID + "/environment", "/pages/" + id + "/1", "/api/courses", "/api/courses/" + id, "/api/courses/" + id + "/route",
		"/api/courses/" + id + "/ide", "/api/courses/" + id + "/paths", "/api/environment/" + kittest.ID, "/api/kits",
		"/api/kits/" + kittest.ID, "/api/kits/" + kittest.ID + "/picture", "/api/settings",
		"/api/kits/own-haskell/confirmation", "/api/kits/own-haskell/deletion", "/api/kits/own-haskell/picture", "/api/courses/" + id + "/kit/1",
	} {
		if got := getFrom(t, handler, http.MethodGet, testHost, path).StatusCode; got >= http.StatusInternalServerError {
			t.Errorf("GET %s is %d", path, got)
		}
	}
	// The streams, for as long as their page holds them.
	for _, path := range []string{"/api/courses/" + id + "/events", "/api/environment/" + kittest.ID + "/events"} {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		request := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		request.Host = testHost
		handler.ServeHTTP(httptest.NewRecorder(), request)
		cancel()
	}
	after, err := tu.Store().Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(courses, kits.MarksFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the GETs confirmed a kit: %v", err)
	}
	if held, err := os.ReadDir(kits.OwnFolder(courses)); err != nil || len(held) != 1 {
		t.Errorf("after the GETs the learner's folder holds %v, %v", held, err)
	}
	if len(env.deleted) != 0 {
		t.Errorf("the GETs deleted %q", env.deleted)
	}
	if len(after) != len(before) || len(ide.started) != 0 || env.builds != 0 || len(model.Requests()) != 0 || ide.pagesOf(id) != 0 {
		t.Errorf("the GETs wrote %d entries, started %q, built %d times, called the model %d times and left %d pages open",
			len(after)-len(before), ide.started, env.builds, len(model.Requests()), ide.pagesOf(id))
	}
}

func TestTheBridgeOfNoCourseOrOfNoContainerIsRefused(t *testing.T) {
	ide := testIDE()
	handler, _, id := withCourse(t, ide)
	if got := getFrom(t, handler, http.MethodGet, "2026-12-10-120000-zzzz.localhost:8158", bridged("2026-12-10-120000-zzzz")).StatusCode; got != http.StatusNotFound {
		t.Errorf("the bridge of no course is %d, want 404", got)
	}
	if got := getFrom(t, handler, http.MethodGet, id+".localhost:8158", "/ide/../api/courses").StatusCode; got != http.StatusNotFound {
		t.Errorf("the bridge of .. is %d, want 404", got)
	}
	if got := getFrom(t, handler, http.MethodGet, id+".localhost:8158", bridged(id)).StatusCode; got != http.StatusServiceUnavailable {
		t.Errorf("the bridge of a course with no container is %d, want 503", got)
	}
	// A container whose code-server does not answer.
	ide.transport = &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("no relay")
	}}
	if got := getFrom(t, handler, http.MethodGet, id+".localhost:8158", bridged(id)).StatusCode; got != http.StatusBadGateway {
		t.Errorf("the bridge to a code-server that does not answer is %d, want 502", got)
	}
}

// upgrade asks gradus at addr for a WebSocket at the path, at the host of the origin of the course's IDE,
// with the Origin given, none if empty, and gives the connection and the answer.
func upgrade(t *testing.T, addr, id, path, origin string) (net.Conn, *bufio.Reader, *http.Response) {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	request := "GET " + path + "?reconnectionToken=1 HTTP/1.1\r\nHost: " + ideHost(id, addr) + "\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n"
	if origin != "" {
		request += "Origin: " + origin + "\r\n"
	}
	if _, err := io.WriteString(conn, request+"\r\n"); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	response, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatal(err)
	}
	return conn, reader, response
}

func TestAWebSocketOfTheIDEComesOnlyFromTheIDEAndOutlivesTheWriteTimeout(t *testing.T) {
	saved := writeTimeout
	writeTimeout = 100 * time.Millisecond
	t.Cleanup(func() { writeTimeout = saved })

	ide := testIDE()
	ide.transport, _ = codeServer(t)
	addr, tu, _, _ := liveWith(t, &fake.Provider{}, ide)
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(addr)
	own := ideHost(created.ID, addr)
	for _, origin := range []string{
		"", "null", "http://127.0.0.1:1", "https://" + own, "http://evil.example:" + port,
		"http://" + addr, "http://localhost:" + port, "http://2026-12-10-120000-zzzz.localhost:" + port, "http://" + created.ID + ".localhost:1",
	} {
		if _, _, response := upgrade(t, addr, created.ID, bridged(created.ID), origin); response.StatusCode != http.StatusForbidden {
			t.Errorf("a WebSocket with the Origin %q is %d, want 403", origin, response.StatusCode)
		}
	}

	conn, reader, response := upgrade(t, addr, created.ID, bridged(created.ID), "http://"+own)
	if response.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("a WebSocket of the IDE's own page is %d, want 101", response.StatusCode)
	}
	for range 3 {
		if _, err := io.WriteString(conn, "ping\n"); err != nil {
			t.Fatal(err)
		}
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if line, err := reader.ReadString('\n'); err != nil || line != "ping\n" {
			t.Fatalf("the WebSocket gave %q, %v", line, err)
		}
		// Past the write timeout of the server, which a connection taken over no longer has.
		time.Sleep(2 * writeTimeout)
	}
}

// Without the key of the course nothing of its IDE opens, whatever a program says of itself: another user
// of the machine sends what they like in Host and Origin (DECISIONS.md, entry 46). A request with none is
// told nothing of the course, not even that there is one.
func TestTheIDEOpensByItsKeyAlone(t *testing.T) {
	ide := testIDE()
	ide.transport, _ = codeServer(t)
	addr, tu, _, _ := liveWith(t, &fake.Provider{}, ide)
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	other, err := tu.Store().Create("Rust")
	if err != nil {
		t.Fatal(err)
	}
	id, key := created.ID, testToken.Key("ide:"+created.ID)
	own := "http://" + ideHost(id, addr)
	for name, given := range map[string]string{
		"none":                  "",
		"no segment":            "x",
		"the start of the key":  key[:63],
		"the key and more":      key + "0",
		"the key in upper case": strings.ToUpper(key),
		"another course's":      testToken.Key("ide:" + other.ID),
		"another gradus's":      newToken().Key("ide:" + id),
		"the token":             testToken.Secret(),
		"the key of the id":     testToken.Key(id),
	} {
		for _, path := range []string{"/ide/" + id + "/" + given, "/ide/" + id + "/" + given + "/", "/ide/" + id + "/" + given + "/stable/a.js", "/ide/" + id + "//" + key + "/"} {
			if _, _, response := upgrade(t, addr, id, path, own); response.StatusCode != http.StatusForbidden {
				t.Errorf("a WebSocket at %s, with %s, is %d, want 403", path, name, response.StatusCode)
			}
			request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+path+"?key="+key, nil)
			if err != nil {
				t.Fatal(err)
			}
			request.Host = ideHost(id, addr)
			// The token opens gradus's own pages, not this origin, where it has no business.
			testToken.Authorize(request.Header)
			request.AddCookie(testToken.Cookie())
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(response.Body)
			_ = response.Body.Close()
			if response.StatusCode != http.StatusForbidden || strings.Contains(string(body), key) || strings.Contains(string(body), id) {
				t.Errorf("GET %s, with %s, is %d, want 403 and nothing of the course:\n%s", path, name, response.StatusCode, body)
			}
		}
	}
	if _, _, response := upgrade(t, addr, id, bridged(id), own); response.StatusCode != http.StatusSwitchingProtocols {
		t.Errorf("a WebSocket with the key is %d, want 101", response.StatusCode)
	}
	// Of a course that is not there the answer is the same as of one that is.
	_, _, there := upgrade(t, addr, id, "/ide/"+id+"/x/", own)
	_, _, gone := upgrade(t, addr, "2026-12-10-120000-zzzz", "/ide/2026-12-10-120000-zzzz/x/", "http://"+ideHost("2026-12-10-120000-zzzz", addr))
	if there.StatusCode != gone.StatusCode {
		t.Errorf("without the key a course is %d and none is %d", there.StatusCode, gone.StatusCode)
	}
}

// The address of an IDE that opens no more says where the new one is, in the language and the theme of
// the interface, in the lesson's frame too.
func TestAnOldAddressOfTheIDESaysWhereTheNewOneIs(t *testing.T) {
	ru := testSettings()
	ru.current = settings.Settings{Language: language.Russian, Theme: "light"}
	for _, c := range []struct {
		set        *fakeSettings
		says, page string
	}{
		{testSettings(), "<h1>This address no longer opens the IDE</h1>", "background: #0f1114"},
		{ru, "<h1>Этот адрес больше не открывает IDE</h1>", "background: #f7f8fa"},
	} {
		tu := newTutor(t, context.Background(), &fake.Provider{})
		created, err := tu.Store().Create("Go")
		if err != nil {
			t.Fatal(err)
		}
		response := getFrom(t, signedIn(tu, testEnv(), testIDE(), c.set), http.MethodGet, created.ID+".localhost:8158", "/ide/"+created.ID+"/"+newToken().Key("ide:"+created.ID)+"/")
		body, _ := io.ReadAll(response.Body)
		if response.StatusCode != http.StatusForbidden || !strings.Contains(string(body), c.says) || !strings.Contains(string(body), c.page) {
			t.Errorf("an old address is %d:\n%s", response.StatusCode, body)
		}
		want := gatePolicy + "frame-ancestors 'self' http://127.0.0.1:8158 http://localhost:8158"
		if got := response.Header.Values("Content-Security-Policy"); !slices.Equal(got, []string{want}) || response.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("an old address has the policies %q and is kept %q", got, response.Header.Get("Cache-Control"))
		}
	}
}

// What the bridge passes on has nothing of the key: the address of the request has none, nor the Referer,
// which holds the address of the page that asks.
func TestTheContainerIsNotSentTheKey(t *testing.T) {
	ide := testIDE()
	var got http.Header
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got, asked = r.Header.Clone(), r.RequestURI }))
	t.Cleanup(srv.Close)
	ide.transport = &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", srv.Listener.Addr().String())
	}}
	handler, store, id := withCourse(t, ide)
	other, err := store.Create("Rust")
	if err != nil {
		t.Fatal(err)
	}
	own := "http://" + id + ".localhost:8158"
	for referer, want := range map[string]string{
		"":                              "",
		own + bridged(id):               own + "/",
		own + bridged(id) + "a%2Fb?c=d": own + "/a%2Fb?c=d",
		// Any other address is none of the container's: a page of gradus's, another course's IDE, and
		// one of this origin that is not under the key.
		"http://127.0.0.1:8158/courses/" + id + "/lesson":            "",
		"http://" + other.ID + ".localhost:8158" + bridged(other.ID): "",
		own + "/" + testToken.Key("ide:"+id):                         "",
		"https://" + id + ".localhost:8158" + bridged(id):            "",
		"%zz": "",
	} {
		request := httptest.NewRequest(http.MethodGet, bridged(id)+"static/a.js?v=1", nil)
		request.Host = id + ".localhost:8158"
		request.Header.Set("Cookie", "theirs=1")
		if referer != "" {
			request.Header.Set("Referer", referer)
		}
		handler.ServeHTTP(httptest.NewRecorder(), request)
		if asked != "/static/a.js?v=1" || got.Get("Referer") != want || got.Get("Cookie") != "theirs=1" {
			t.Errorf("with the Referer %q the container was asked %s with %v, want the Referer %q", referer, asked, got, want)
		}
		if sent := fmt.Sprint(asked, got); strings.Contains(sent, testToken.Key("ide:"+id)) || strings.Contains(sent, testToken.Secret()) {
			t.Errorf("the container was sent the key or the token: %s", sent)
		}
	}
}

func TestAConnectionUpgradeIsAnUpgrade(t *testing.T) {
	cases := map[string]bool{"keep-alive, Upgrade": true, "upgrade": true, "keep-alive": false, "": false}
	for value, want := range cases {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		if value != "" {
			r.Header.Set("Connection", value)
		}
		if got := isUpgrade(r); got != want {
			t.Errorf("Connection: %q is an upgrade: %v, want %v", value, got, want)
		}
	}
}

// writeTimeoutOfTest is the server's write timeout in the test of a slow answer.
const writeTimeoutOfTest = 100 * time.Millisecond

func TestASlowAnswerOfTheIDEOutlivesTheTimeoutsOfTheServer(t *testing.T) {
	saved := writeTimeout
	writeTimeout = writeTimeoutOfTest
	t.Cleanup(func() { writeTimeout = saved })

	ide := testIDE()
	ide.transport, _ = codeServer(t)
	addr, tu, _, _ := liveWith(t, &fake.Provider{}, ide)
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+bridged(created.ID)+"slow", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Host = ideHost(created.ID, addr)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil || string(body) != "first last" {
		t.Errorf("an answer slower than the write timeout came as %q, %v", body, err)
	}
	// code-server's own word on its frame stays as it is.
	if got := response.Header.Values("X-Frame-Options"); !slices.Equal(got, []string{"DENY"}) {
		t.Errorf("X-Frame-Options is %q, want code-server's", got)
	}
}

func (f *fakeIDE) Repaint() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.repainted++
}

// The IDE of a course is that of its kit, the kit of the goal confirmed last (DECISIONS.md, entry
// 41): the state names the kit, whose image the lesson's page builds, and while the image is not
// built, the hosts its build reaches, in the language of the interface; a course of no kit is asked
// of no kit.
func TestTheIDEIsOfTheCoursesKit(t *testing.T) {
	for _, c := range []struct {
		set  *fakeSettings
		what string
	}{{testSettings(), "Go to build abacus"}, {inRussian(), "Go для сборки abacus"}} {
		ide := testIDE()
		tu := newTutor(t, context.Background(), &fake.Provider{})
		handler := signedIn(tu, testEnv(), ide, c.set)
		none, err := tu.Store().Create("None")
		if err != nil {
			t.Fatal(err)
		}
		created, err := tu.Store().Create("Beads")
		if err != nil {
			t.Fatal(err)
		}
		writeGoal(t, tu.Store(), created.ID, `{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"`+kittest.ID+`"}`)
		ide.set(created.ID, image.State{State: image.NotBuilt, Image: testImage}, 0)
		ide.onStart = image.State{State: image.NotBuilt, Image: testImage}

		var got ideState
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+created.ID+"/ide"), http.StatusOK, &got)
		if got.Kit != kittest.ID || len(got.Hosts) != 1 || got.Hosts[0].What != c.what || !slices.Equal(got.Hosts[0].Hosts, []string{"registry-1.docker.io", "auth.docker.io", "production.cloudfront.docker.com"}) {
			t.Errorf("in %s the state is %+v", c.set.Language(), got)
		}
		answer(t, postTo(t, handler, "/api/courses/"+created.ID+"/ide", `{}`, nil), http.StatusConflict, &got)
		if got.Kit != kittest.ID || len(got.Hosts) != 1 {
			t.Errorf("in %s the start is %+v", c.set.Language(), got)
		}
		var plain ideState
		answer(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", "/api/courses/"+none.ID+"/ide"), http.StatusOK, &plain)
		if plain.Kit != "" || plain.Hosts != nil {
			t.Errorf("the state of a course of no kit is %+v", plain)
		}
		ide.mu.Lock()
		asked := slices.Clone(ide.kits)
		ide.mu.Unlock()
		if !slices.Equal(asked, []string{kittest.ID, kittest.ID, ""}) {
			t.Errorf("the IDE was asked of the kits %q", asked)
		}
	}
	// Once the image is there, no host is listed: the card of the build is gone.
	if got := stateOfIDE(t.Context(), testEnv(), "http://x", image.State{State: image.Built}, withTheKitOfTheTests(t), "en"); got.Hosts != nil || got.Kit != kittest.ID {
		t.Errorf("the state built is %+v", got)
	}
}

// TestTheIDENamesItsInterfaceAndTheFactsOfItsBuild: the state of the IDE names the kind of the
// kit's web interface, whatever its state, and, while the image is not built, the kit's facts of its
// build in the language of the interface, those the kit gives alone.
func TestTheIDENamesItsInterfaceAndTheFactsOfItsBuild(t *testing.T) {
	kit := kits.Kit{
		ID: "slate",
		Build: kits.Build{
			Contents: language.Words{En: "A slate.", Ru: "Грифельная доска."},
			Disk:     language.Words{En: "1 GB", Ru: "1 ГБ"},
		},
		Container: kits.Container{Relay: []string{"relay"}, CodeServer: &kits.CodeServer{Settings: "/s.json"}},
	}
	notBuilt := image.State{State: image.NotBuilt}
	if got := stateOfIDE(t.Context(), testEnv(), "http://x", notBuilt, kit, language.Russian); got.Interface != "code-server" || got.Build == nil ||
		*got.Build != (buildView{Contents: "Грифельная доска.", Disk: "1 ГБ"}) {
		t.Errorf("in Russian the state is %+v, %+v", got, got.Build)
	}
	if got := stateOfIDE(t.Context(), testEnv(), "http://x", notBuilt, kit, language.English); got.Build == nil || got.Build.Contents != "A slate." || got.Build.Time != "" {
		t.Errorf("in English the facts are %+v", got.Build)
	}
	if got := stateOfIDE(t.Context(), testEnv(), "http://x", image.State{State: container.Running}, kit, language.English); got.Build != nil || got.Interface != "code-server" {
		t.Errorf("a container running is %+v", got)
	}
	web := kit
	web.Container.CodeServer = nil
	web.Build = kits.Build{}
	if got := stateOfIDE(t.Context(), testEnv(), "http://x", notBuilt, web, language.English); got.Interface != "web" || got.Build != nil {
		t.Errorf("a kit of another interface and no facts is %+v", got)
	}
	if got := stateOfIDE(t.Context(), testEnv(), "http://x", notBuilt, kits.Kit{ID: "bare"}, language.English); got.Interface != "" || got.Widen != nil {
		t.Errorf("a kit of no web interface is %+v", got)
	}
	// A kit that says its build downloads nothing is told from one that says nothing of it (entry 45).
	for _, c := range []struct {
		hosts []kits.Host
		want  bool
	}{{nil, false}, {[]kits.Host{}, true}} {
		body, err := json.Marshal(stateOfIDE(t.Context(), testEnv(), "http://x", notBuilt, kits.Kit{ID: "bare", Hosts: c.hosts}, language.English))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(body), `"hosts":[]`); got != c.want {
			t.Errorf("of the hosts %#v the page is told %s", c.hosts, body)
		}
	}
	// What widens the boundary (entry 44) is given beside the facts while the image is not built,
	// the card of the build saying it, and not once it is.
	wide := kit
	wide.Container.Widen = []kits.Widening{kits.TUN, kits.Namespaces}
	if got := stateOfIDE(t.Context(), testEnv(), "http://x", notBuilt, wide, language.English); !slices.Equal(got.Widen, []kits.Widening{kits.Namespaces, kits.TUN}) {
		t.Errorf("a kit that widens its boundary, not built, gives %q", got.Widen)
	}
	if got := stateOfIDE(t.Context(), testEnv(), "http://x", image.State{State: image.Built}, wide, language.English); got.Widen != nil {
		t.Errorf("a kit that widens its boundary, built, gives %q", got.Widen)
	}
}

// TestTheIDEOfACourseWatchesTheBuildOfItsKitAlone: the stream of a course's IDE watches the build of
// its kit's image, and, once a goal names another kit, that kit's; a course of no kit watches none.
func TestTheIDEOfACourseWatchesTheBuildOfItsKitAlone(t *testing.T) {
	saved := minInterval
	minInterval = time.Millisecond
	t.Cleanup(func() { minInterval = saved })
	ide, env := testIDE(), testEnv()
	var mu sync.Mutex
	kit := kits.Kit{ID: "abacus"}
	kitOf := func() kits.Named {
		mu.Lock()
		defer mu.Unlock()
		if kit.ID == "" {
			return kits.Named{}
		}
		return kits.Named{ID: kit.ID, Standing: kits.Ready, Kit: kit}
	}
	states, stop := watchIDE(context.Background(), "http://x", ide, env, "x", kitOf, func() string { return language.English })
	defer stop()
	if state := <-states; state.Kit != "abacus" {
		t.Fatalf("the first state is %+v", state)
	}
	// The state the IDE gives is the build's, and the build of the course's kit wakes the stream.
	ide.set("x", image.State{State: image.Building}, 0)
	env.set(image.State{State: image.Building})
	if state := <-states; state.State.State != image.Building {
		t.Errorf("a build of the course's kit gave %+v", state)
	}
	mu.Lock()
	kit = kits.Kit{ID: "slate"}
	mu.Unlock()
	ide.Rekit("x", "slate")
	if state := <-states; state.Kit != "slate" {
		t.Errorf("a goal of another kit gave %+v", state)
	}
	mu.Lock()
	kit = kits.Kit{}
	mu.Unlock()
	ide.Rekit("x", "")
	if state := <-states; state.Kit != "" {
		t.Errorf("a goal of no kit gave %+v", state)
	}
	env.mu.Lock()
	watched := slices.Clone(env.watched)
	open := len(env.watchers)
	env.mu.Unlock()
	if !slices.Equal(watched, []string{"abacus", "slate"}) || open != 0 {
		t.Errorf("the builds watched are %q, %d still open", watched, open)
	}
}
