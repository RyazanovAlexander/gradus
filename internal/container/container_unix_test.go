//go:build unix

package container

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// What follows runs a fake docker: a shell script with no daemon, which writes each of its calls
// down. Its `docker ps` lists what the file ps holds; `run` writes its arguments down, or fails
// with what the file run-fails holds; `wait` waits until the container is removed, 137, or until the
// test writes its exit code into exit-<name>; `logs` gives the file logs; `exec` runs exec.sh of
// the folder, which the test writes.

const fakeScript = `#!/bin/sh
dir='%s'
echo "$*" >> "$dir/calls"
case "$1" in
ps) cat "$dir/ps" 2>/dev/null ;;
rm) shift; shift; for n in "$@"; do echo "$n" >> "$dir/removed"; touch "$dir/gone-$n"; done ;;
volume) echo "$3" ;;
run)
    prev=; for a in "$@"; do [ "$prev" = --name ] && name="$a"; prev="$a"; done
    rm -f "$dir/gone-$name" "$dir/exit-$name"
    printf '%%s\n' "$@" > "$dir/run-args"
    if [ -f "$dir/run-fails" ]; then cat "$dir/run-fails" >&2; exit 125; fi
    echo 0123abcd ;;
wait)
    while [ ! -f "$dir/gone-$2" ] && [ ! -f "$dir/exit-$2" ]; do sleep 0.02; done
    if [ -f "$dir/exit-$2" ]; then cat "$dir/exit-$2"; else echo 137; fi ;;
logs) cat "$dir/logs" 2>/dev/null ;;
exec) . "$dir/exec.sh" ;;
esac
`

type fakeDocker struct {
	t   *testing.T
	dir string
	cli docker.CLI
}

func newFakeDocker(t *testing.T) *fakeDocker {
	t.Helper()
	dir := t.TempDir()
	binary := filepath.Join(dir, "docker")
	// The program is written once, before anything runs it, and hands over to the script, which sh
	// reads rather than the kernel executes: a test that changed the program while the manager runs
	// docker would meet ETXTBSY, a fork of another goroutine holding the file open for writing as it
	// is executed.
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nexec sh '"+dir+"/docker.sh' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	f := &fakeDocker{t: t, dir: dir, cli: docker.CLI{Binary: binary, Environ: func() []string { return []string{"PATH=" + os.Getenv("PATH")} }}}
	f.script(fmt.Sprintf(fakeScript, dir))
	return f
}

// script replaces the fake's script by a rename, so that a docker that runs it already reads the
// script it began with to its end.
func (f *fakeDocker) script(content string) {
	f.t.Helper()
	next := filepath.Join(f.dir, "docker.sh.next")
	if err := os.WriteFile(next, []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Rename(next, filepath.Join(f.dir, "docker.sh")); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakeDocker) write(name, content string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.dir, name), []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// lines are the lines of a file of the fake's folder, none if it is not there.
func (f *fakeDocker) lines(name string) []string {
	f.t.Helper()
	content, err := os.ReadFile(filepath.Join(f.dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
}

// fakeImages is an image whose state the test sets.
type fakeImages struct {
	mu       sync.Mutex
	state    image.State
	watchers map[chan struct{}]struct{}
}

const testTag = "gradus-course:1000-1000-beads-0123456789ab"

// testKit is the kit of the courses of these tests: its image holds the settings of code-server,
// whose theme gradus turns.
var testKit = kits.Kit{ID: "beads", Image: kits.Image{Files: []kits.File{
	{Path: "Dockerfile", Content: []byte("FROM x\n")},
	{Path: image.SettingsFile, Content: []byte(`{"workbench.colorTheme": "` + image.DarkIDE + `", "telemetry.telemetryLevel": "off"}`)},
}}}

// State is the state of the image of the kit of these tests; any other kit's is not there.
func (f *fakeImages) State(_ context.Context, kit string) image.State {
	if kit != testKit.ID {
		return image.State{State: image.Failed, Error: "gradus has no kit " + kit}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state
}

func (f *fakeImages) Image(kit string) string {
	if kit != testKit.ID {
		return ""
	}
	return testTag
}

func (f *fakeImages) Watch() (<-chan struct{}, func()) {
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

func (f *fakeImages) set(state image.State) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = state
	for changed := range f.watchers {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
}

// fakeCodeServer answers /healthz as code-server does once it has started, 200, or 503 while the
// test says so.
type fakeCodeServer struct {
	srv      *httptest.Server
	down     atomic.Bool
	requests atomic.Int64
}

func newFakeCodeServer(t *testing.T) *fakeCodeServer {
	t.Helper()
	f := &fakeCodeServer{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.requests.Add(1)
		if f.down.Load() || r.URL.Path != "/healthz" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, `{"status":"alive"}`)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

const testCourse = "2026-12-10-120000-abcd"

// manager is a manager of the test's own over the fake docker, the image and code-server; gradus
// stops, and the manager is waited for, once the test is over.
type managed struct {
	*Manager
	docker *fakeDocker
	images *fakeImages
	code   *fakeCodeServer
	quit   context.CancelFunc
}

func manager(t *testing.T, grace time.Duration) *managed {
	t.Helper()
	f := newFakeDocker(t)
	images := &fakeImages{state: image.State{State: image.Built, Image: testTag}, watchers: map[chan struct{}]struct{}{}}
	code := newFakeCodeServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	m := NewManager(ctx, Config{Docker: f.cli, UID: 1000, GID: 1000, Images: images, Grace: grace})
	m.dial = func(ctx context.Context, _ *box) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", code.srv.Listener.Addr().String())
	}
	t.Cleanup(func() {
		cancel()
		waiting, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		if err := m.Wait(waiting); err != nil {
			t.Error(err)
		}
	})
	return &managed{Manager: m, docker: f, images: images, code: code, quit: cancel}
}

// until waits for the state of the course to be want, and gives it.
func (m *managed) until(t *testing.T, want string) image.State {
	t.Helper()
	changed, stop := m.Watch(testCourse)
	defer stop()
	deadline := time.After(5 * time.Second)
	for {
		state := m.State(context.Background(), testCourse, testKit)
		if state.State == want {
			return state
		}
		select {
		case <-changed:
		case <-time.After(50 * time.Millisecond):
		case <-deadline:
			t.Fatalf("the course's container is %+v, want %s", state, want)
		}
	}
}

// removed waits for the fake to have removed the container of the course n times.
func (m *managed) removed(t *testing.T, n int) {
	t.Helper()
	name := Name(1000, testCourse)
	deadline := time.Now().Add(5 * time.Second)
	for {
		count := 0
		for _, line := range m.docker.lines("removed") {
			if line == name {
				count++
			}
		}
		if count >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the container was removed %d times, want %d", count, n)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAContainerIsStartedAsTheDecisionSays(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := filepath.Join(t.TempDir(), "course, \"one\"", "workspace")

	state, err := m.Start(context.Background(), testCourse, testKit, folder)
	if err != nil || state.State != Starting || state.Image != testTag || state.StartedAt.IsZero() {
		t.Fatalf("the start gave %+v, %v, want starting", state, err)
	}
	m.until(t, Running)

	want := []string{
		"run", "--detach", "--pull", "never", "--name", "gradus-course-1000-" + testCourse,
		"--label", "io.gradus.container=course", "--label", "io.gradus.uid=1000", "--label", "io.gradus.pid=" + strconv.Itoa(os.Getpid()),
		"--label", "io.gradus.course=" + testCourse,
		"--init",
		"--network", "none",
		"--user", "1000:1000",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--read-only",
		"--tmpfs", "/home/coder:rw,nosuid,nodev,size=256m,uid=1000,gid=1000,mode=0700",
		"--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=1g,mode=1777",
		"--tmpfs", "/run/ide:rw,nosuid,nodev,size=1m,uid=1000,gid=1000,mode=0700",
		"--mount", `type=bind,"source=` + strings.ReplaceAll(folder, `"`, `""`) + `",target=/workspace`,
		"--mount", "type=volume,source=gradus-cache-1000-beads,target=/cache",
		testTag,
	}
	if got := m.docker.lines("run-args"); !slices.Equal(got, want) {
		t.Errorf("docker run\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if info, err := os.Stat(folder); err != nil || !info.IsDir() || info.Mode().Perm() != 0o755 {
		t.Errorf("the workspace is %v, %v, want a folder of 0755 made before the run", info, err)
	}
	calls := m.docker.lines("calls")
	if !slices.Contains(calls, "volume create gradus-cache-1000-beads") {
		t.Errorf("the volume of the cache was not created: %q", calls)
	}
	if m.Transport(testCourse) == nil {
		t.Error("a running container has no bridge")
	}

	// A second start starts nothing: the container runs.
	if state, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil || state.State != Running {
		t.Errorf("a start of one running gave %+v, %v", state, err)
	}
	runs := 0
	for _, call := range m.docker.lines("calls") {
		if strings.HasPrefix(call, "run ") {
			runs++
		}
	}
	if runs != 1 {
		t.Errorf("docker run ran %d times, want once", runs)
	}
}

func TestNoContainerStartsWithoutTheImage(t *testing.T) {
	m := manager(t, time.Minute)
	for _, state := range []string{image.NoDocker, image.NoAccess, image.NotBuilt, image.Building, image.Failed} {
		m.images.set(image.State{State: state, Image: testTag})
		got, err := m.Start(context.Background(), testCourse, testKit, t.TempDir())
		if err != nil || got.State != state {
			t.Errorf("a start with the image %s gave %+v, %v, want that state", state, got, err)
		}
		if got := m.State(context.Background(), testCourse, testKit); got.State != state {
			t.Errorf("the course's state with the image %s is %+v", state, got)
		}
	}
	if slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "run ") }) {
		t.Error("a container ran with no image")
	}
	if _, err := m.Start(context.Background(), "../x", testKit, t.TempDir()); err == nil {
		t.Error("a course's id of another shape was taken")
	}
}

// A course whose goal names no kit has no container, and its state says so; a course of a kit whose
// image this gradus does not have starts none either, with the state of that image.
func TestACourseOfNoKitHasNoContainer(t *testing.T) {
	m := manager(t, time.Minute)
	got, err := m.Start(context.Background(), testCourse, kits.Kit{}, t.TempDir())
	if err != nil || got.State != NoKit {
		t.Errorf("a start of no kit gave %+v, %v", got, err)
	}
	if got := m.State(context.Background(), testCourse, kits.Kit{}); got.State != NoKit {
		t.Errorf("the state of a course of no kit is %+v", got)
	}
	if _, err := m.Exec(context.Background(), testCourse, kits.Kit{}, t.TempDir(), ".", []string{"go", "vet"}, time.Minute); err == nil {
		t.Error("a command of a course of no kit ran")
	}
	other := testKit
	other.ID = "counters"
	if got, err := m.Start(context.Background(), testCourse, other, t.TempDir()); err != nil || got.State != image.Failed {
		t.Errorf("a start of a kit with no image gave %+v, %v", got, err)
	}
	if slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "run ") }) {
		t.Error("a container ran with no kit")
	}
}

func TestTheStateOfTheImageIsToldToACourseWithNoContainer(t *testing.T) {
	m := manager(t, time.Minute)
	changed, stop := m.Watch(testCourse)
	defer stop()
	m.images.set(image.State{State: image.Building, Image: testTag})
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Fatal("a change of the image was not told")
	}
	if got := m.State(context.Background(), testCourse, testKit); got.State != image.Building {
		t.Errorf("the course's state is %+v, want the image's", got)
	}
}

func TestAContainerThatEndsByItselfHasCrashed(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := t.TempDir()
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)

	m.docker.write("logs", "[info] code-server started\nError: out of memory\n")
	m.docker.write("exit-"+Name(1000, testCourse), "3\n")
	crashed := m.until(t, Crashed)
	if crashed.ExitCode == nil || *crashed.ExitCode != 3 || crashed.Error != "code-server ended with 3" ||
		!slices.Equal(crashed.Output, []string{"[info] code-server started", "Error: out of memory"}) || crashed.Image != testTag {
		t.Errorf("the crash is %+v", crashed)
	}
	m.removed(t, 1)
	if !slices.Contains(m.docker.lines("calls"), "logs --tail 100 "+Name(1000, testCourse)) {
		t.Errorf("the log was not read: %q", m.docker.lines("calls"))
	}
	if m.Transport(testCourse) != nil {
		t.Error("a container that crashed has a bridge")
	}

	// The button that restarts the IDE starts it again.
	if state, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil || state.State != Starting {
		t.Fatalf("a start after the crash gave %+v, %v", state, err)
	}
	m.until(t, Running)
}

func TestAContainerThatDoesNotStartHasCrashed(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("run-fails", "docker: Error response from daemon: Conflict.")
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	crashed := m.until(t, Crashed)
	if crashed.ExitCode != nil || !strings.Contains(crashed.Error, "the container did not start") || !strings.Contains(crashed.Error, "Conflict.") {
		t.Errorf("the crash is %+v", crashed)
	}
	m.removed(t, 1)
}

func TestACodeServerThatDoesNotAnswerHasCrashed(t *testing.T) {
	saved := readyTimeout
	readyTimeout = 300 * time.Millisecond
	t.Cleanup(func() { readyTimeout = saved })

	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.code.down.Store(true)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	crashed := m.until(t, Crashed)
	if crashed.Error != "code-server did not answer in 300ms" {
		t.Errorf("the crash is %+v", crashed)
	}
	if m.code.requests.Load() < 2 {
		t.Errorf("code-server was asked %d times, want again and again", m.code.requests.Load())
	}
	m.removed(t, 1)
}

func TestAContainerStopsOnceNoPageOfItsCourseIsOpen(t *testing.T) {
	m := manager(t, 300*time.Millisecond)
	release := m.Hold(testCourse)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)

	// A page loaded again comes back within the grace: the container stays.
	release()
	release() // a second call says nothing more
	time.Sleep(100 * time.Millisecond)
	release = m.Hold(testCourse)
	time.Sleep(400 * time.Millisecond)
	if got := m.State(context.Background(), testCourse, testKit); got.State != Running {
		t.Fatalf("with a page back the container is %+v, want running", got)
	}
	if removed := m.docker.lines("removed"); removed != nil {
		t.Fatalf("the container was removed with a page open: %q", removed)
	}

	// Its last page gone, it stops once the grace has passed, and the course has the image's state.
	release()
	m.removed(t, 1)
	if got := m.until(t, image.Built); got.Image != testTag {
		t.Errorf("after the stop the course is %+v, want the image built", got)
	}
	if m.Transport(testCourse) != nil {
		t.Error("a container stopped has a bridge")
	}

	// A start after it waits for its removal, and starts it anew.
	if state, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil || state.State != Starting {
		t.Fatalf("a start after the stop gave %+v, %v", state, err)
	}
	// With no page open it stops after the grace too.
	m.until(t, Running)
	m.removed(t, 2)
}

func TestTheContainersStopWithGradus(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.quit()
	waiting, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.Wait(waiting); err != nil {
		t.Fatal(err)
	}
	m.removed(t, 1)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); !errors.Is(err, ErrStopping) {
		t.Errorf("a start after gradus stopped gave %v, want ErrStopping", err)
	}
}

// TestNothingStartsOnceGradusStops: a start right after gradus's context has ended, before the stop
// of its containers has run, is ErrStopping: no container is made.
func TestNothingStartsOnceGradusStops(t *testing.T) {
	m := manager(t, time.Minute)
	m.quit()
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); !errors.Is(err, ErrStopping) {
		t.Errorf("a start once gradus stops gave %v, want ErrStopping", err)
	}
}

func TestAStopDuringTheRunRemovesTheContainer(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	// docker run that takes its time: gradus stops while it runs.
	slow := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "run)\n", "run)\n    sleep 0.3\n", 1)
	m.docker.script(slow)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	m.quit()
	waiting, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.Wait(waiting); err != nil {
		t.Fatal(err)
	}
	m.removed(t, 1)
}

func TestAWaitThatEndsFirstSaysSo(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	// A removal that hangs: gradus stops, and the wait ends with its context.
	hang := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "rm) ", "rm) sleep 30; ", 1)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.docker.script(hang)
	m.quit()
	waiting, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := m.Wait(waiting); err == nil || !strings.Contains(err.Error(), "did not stop") {
		t.Errorf("a wait that ended first gave %v", err)
	}
}

func TestTheContainersAGradusBeforeLeftAreRemoved(t *testing.T) {
	// A gradus that runs, a process of the test's own, and one that has ended.
	running := exec.Command("sleep", "30")
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = running.Process.Kill()
		_ = running.Wait()
	})
	ended := exec.Command("true")
	if err := ended.Run(); err != nil {
		t.Fatal(err)
	}
	f := newFakeDocker(t)
	f.write("ps", fmt.Sprintf("aaa %d\nbbb %d\nccc \nddd %d\n", ended.Process.Pid, running.Process.Pid, os.Getpid()))
	images := &fakeImages{state: image.State{State: image.Built, Image: testTag}, watchers: map[chan struct{}]struct{}{}}
	ctx, cancel := context.WithCancel(context.Background())
	m := NewManager(ctx, Config{Docker: f.cli, UID: 1000, GID: 1000, Images: images})
	<-m.cleaned
	cancel()
	if err := m.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Those of a gradus that ended, of none, and of this pid, which a gradus before had, go; that of
	// a gradus that runs stays.
	want := []string{
		`ps --all --filter label=io.gradus.container=course --filter label=io.gradus.uid=1000 --format {{.ID}} {{.Label "io.gradus.pid"}}`,
		"rm --force aaa ccc ddd",
	}
	if got := f.lines("calls"); !slices.Equal(got, want) {
		t.Errorf("the calls are\n%q\nwant\n%q", got, want)
	}

	// With no container left there is nothing to remove; with no uid, nothing is asked.
	for _, uid := range []int{1000, -1} {
		f := newFakeDocker(t)
		ctx, cancel := context.WithCancel(context.Background())
		m := NewManager(ctx, Config{Docker: f.cli, UID: uid, GID: uid, Images: images})
		<-m.cleaned
		cancel()
		if err := m.Wait(context.Background()); err != nil {
			t.Fatal(err)
		}
		if got := f.lines("calls"); len(got) > 1 {
			t.Errorf("uid %d: the calls are %q, want no removal", uid, got)
		}
	}
}

func TestADaemonThatDoesNotAnswerIsNotWaitedForever(t *testing.T) {
	savedTimeout, savedRun := docker.Timeout, runTimeout
	docker.Timeout, runTimeout = 200*time.Millisecond, 300*time.Millisecond
	t.Cleanup(func() { docker.Timeout, runTimeout = savedTimeout, savedRun })

	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	// Every docker but rm hangs: the look for what a gradus before left, and the run.
	hang := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "case \"$1\" in\n", "case \"$1\" in\nps|run) exec sleep 30 ;;\n", 1)
	m.docker.script(hang)
	ctx2, cancel2 := context.WithCancel(context.Background())
	m2 := NewManager(ctx2, Config{Docker: m.docker.cli, UID: 1000, GID: 1000, Images: m.images})
	t.Cleanup(func() {
		cancel2()
		_ = m2.Wait(context.Background())
	})
	select {
	case <-m2.cleaned:
	case <-time.After(5 * time.Second):
		t.Fatal("the look for what a gradus before left waited for a daemon that does not answer")
	}
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	crashed := m.until(t, Crashed)
	if crashed.Error != "the container did not start: the daemon did not answer docker run --detach in 300ms" {
		t.Errorf("the crash is %+v", crashed)
	}
	// The button that restarts the IDE starts it again.
	if state, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil || state.State != Starting {
		t.Errorf("a start after the crash gave %+v, %v", state, err)
	}
	m.until(t, Crashed)
}

func TestAContainerOfTheCourseFromAnotherGradusIsSaid(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("run-fails", `docker: Error response from daemon: Conflict. The container name "/gradus-course-1000-`+testCourse+`" is already in use by container "0123".`)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if crashed := m.until(t, Crashed); !strings.HasPrefix(crashed.Error, "the container of this course runs already, started by another gradus of this user") {
		t.Errorf("the crash is %+v", crashed)
	}
}

func TestAStopDuringARunThatIgnoresItsInterruptEndsInTime(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	// docker run that ignores Ctrl+C, and is killed only at docker.StopDelay.
	stubborn := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "run)\n", "run)\n    trap '' INT; sleep 30\n", 1)
	m.docker.script(stubborn)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	began := time.Now()
	m.quit()
	// Removed by its name at once, while docker run is interrupted.
	m.removed(t, 1)
	if elapsed := time.Since(began); elapsed > time.Second {
		t.Errorf("the first removal came %v after the stop", elapsed)
	}
	waiting, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := m.Wait(waiting); err != nil {
		t.Fatalf("the stop did not end in gradus's five seconds: %v", err)
	}
	// And again once docker run has ended, for one the daemon made meanwhile.
	m.removed(t, 2)
}

func TestACourseLeftIsForgotten(t *testing.T) {
	m := manager(t, 100*time.Millisecond)
	release := m.Hold(testCourse)
	_, unwatch := m.Watch(testCourse)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	release()
	unwatch()
	m.removed(t, 1)
	deadline := time.Now().Add(5 * time.Second)
	for {
		m.mu.Lock()
		kept := len(m.courses)
		m.mu.Unlock()
		if kept == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d courses are kept with nothing of them open", kept)
		}
		time.Sleep(20 * time.Millisecond)
	}
	// One only watched, or held, with no container, is forgotten once it is let go.
	_, unwatch = m.Watch(testCourse)
	m.Hold(testCourse)()
	unwatch()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.courses) != 0 {
		t.Errorf("%d courses are kept", len(m.courses))
	}
}

func TestAMountQuotesItsPath(t *testing.T) {
	cases := map[string]string{
		"/home/learner/gradus/courses/x/workspace": "type=bind,source=/home/learner/gradus/courses/x/workspace,target=/workspace",
		`/a,b"c`: `type=bind,"source=/a,b""c",target=/workspace`,
	}
	for path, want := range cases {
		if got := mount("bind", path, "/workspace"); got != want {
			t.Errorf("mount of %q is %q, want %q", path, got, want)
		}
	}
}

func TestADefaultGraceIsAMinute(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	m := NewManager(ctx, Config{Docker: newFakeDocker(t).cli, UID: -1, GID: -1, Images: &fakeImages{watchers: map[chan struct{}]struct{}{}}})
	cancel()
	if err := m.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m.grace != DefaultGrace || DefaultGrace != time.Minute {
		t.Errorf("the grace is %v", m.grace)
	}
}

func TestAnEndDockerDoesNotSayIsACrashToo(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.docker.write("exit-"+Name(1000, testCourse), "not a number\n")
	crashed := m.until(t, Crashed)
	if crashed.ExitCode != nil || crashed.Error != `Docker said the container ended with "not a number"` {
		t.Errorf("the crash is %+v", crashed)
	}
	m.removed(t, 1)
}

func TestTwoCrashesAtOnceEndTheContainerOnce(t *testing.T) {
	saved := readyTimeout
	readyTimeout = time.Millisecond
	t.Cleanup(func() { readyTimeout = saved })

	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.code.down.Store(true)
	// The container ends by itself as code-server is given up: wait and ready crash it both.
	m.docker.write("exit-"+Name(1000, testCourse), "1\n")
	slowRun := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "    echo 0123abcd ;;", "    echo 1 > \"$dir/exit-$name\"; echo 0123abcd ;;", 1)
	m.docker.script(slowRun)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	crashed := m.until(t, Crashed)
	if crashed.Image != testTag || crashed.StartedAt.IsZero() {
		t.Errorf("the crash is %+v", crashed)
	}
	m.removed(t, 1)
}
