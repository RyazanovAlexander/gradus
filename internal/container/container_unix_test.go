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
	"github.com/RyazanovAlexander/gradus/internal/theme"
	"github.com/RyazanovAlexander/gradus/kits"
)

// What follows runs a fake docker: a shell script with no daemon, which writes each of its calls
// down. Its `docker ps` lists what the file ps holds, or, with none, what `run` made, though it failed later, and nothing removed, its name for its id; `stop` ends the container's program; `run` writes its arguments down, copies the
// profile of seccomp it is given into the file seccomp, or fails with what the file run-fails
// holds; `wait` waits until the container is removed, 137, or until the test writes its exit code
// into exit-<name>; `logs` gives the file logs; `info` gives the file info, a Docker of
// 8 GiB that holds every limit with none, or fails with what info-fails holds; `exec` runs exec.sh of the folder, which the test
// writes.

const fakeScript = `#!/bin/sh
dir='%s'
echo "$*" >> "$dir/calls"
if [ "$1" = run ]; then
    prev=; for a in "$@"; do
        [ "$prev" = --name ] && name="$a"; prev="$a"
        case "$a" in io.gradus.pid=*) pid="${a#io.gradus.pid=}" ;; esac
    done
    rm -f "$dir/gone-$name" "$dir/exit-$name"
    grep -qs 'already in use' "$dir/run-fails" || echo "$pid" > "$dir/made-$name"
fi
case "$1" in
ps) cat "$dir/ps" 2>/dev/null || for made in "$dir"/made-*; do
        if [ -f "$made" ]; then echo "${made##*/made-} running $(cat "$made")"; fi
    done ;;
rm) shift; shift; shift; for n in "$@"; do echo "$n" >> "$dir/removed"; rm -f "$dir/made-$n"; touch "$dir/gone-$n"; done ;;
info)
    if [ -f "$dir/info-fails" ]; then cat "$dir/info-fails" >&2; exit 1; fi
    cat "$dir/info" 2>/dev/null || echo '{"MemTotal":8589934592,"MemoryLimit":true,"SwapLimit":true,"PidsLimit":true}' ;;
volume) echo "$3" ;;
stop) echo "$4" >> "$dir/stopped"; touch "$dir/gone-$4" ;;
run)
    printf '%%s\n' "$@" > "$dir/run-args"
    for a in "$@"; do case "$a" in seccomp=*) cp "${a#seccomp=}" "$dir/seccomp" ;; esac; done
    if [ -f "$dir/run-fails" ]; then cat "$dir/run-fails" >&2; exit 125; fi
    echo 0123abcd ;;
wait)
    while [ ! -f "$dir/gone-$2" ] && [ ! -f "$dir/exit-$2" ]; do sleep 0.02; done
    if [ -f "$dir/exit-$2" ]; then cat "$dir/exit-$2"; else echo 137; fi ;;
logs) cat "$dir/logs" 2>/dev/null ;;
exec)
    case "$*" in *"command -v timeout"*)
        if [ -f "$dir/tools-fails" ]; then rm -f "$dir/tools-fails"; echo 'Cannot connect to the Docker daemon' >&2; exit 1; fi
        if [ -f "$dir/no-tools" ]; then echo 'OCI runtime exec failed: exec failed: unable to start container process: exec: "sh": executable file not found in $PATH: unknown' >&2; exit 127; fi
        exit 0 ;;
    esac
    . "$dir/exec.sh" ;;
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
	// Put in its place whole: a call of the fake that runs meanwhile would take a file cut short for an
	// empty one, and a script of nothing succeeds.
	path := filepath.Join(f.dir, name)
	if err := os.WriteFile(path+".next", []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Rename(path+".next", path); err != nil {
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
	mu    sync.Mutex
	state image.State
	// asked is called each time the state is asked, as Docker is.
	asked    func()
	watchers map[chan struct{}]struct{}
}

const testTag = "gradus-course:1000-1000-beads-0123456789ab"

// testRelay is the relay of the kit of these tests.
var testRelay = []string{"/usr/bin/relay", "--to", "/run/ide/ide.sock"}

// testKit is the kit of the courses of these tests: code-server, as the image of a kit of this
// repository may be, its image holding the settings whose theme gradus turns; its home and the
// folder of its socket on a tmpfs, and its cache a volume.
var testKit = kits.Kit{
	ID: "beads",
	Image: kits.Image{Files: []kits.File{
		{Path: "Dockerfile", Content: []byte("FROM x\n")},
		{Path: image.SettingsFile, Content: []byte(`{"workbench.colorTheme": "` + image.DarkIDE + `", "telemetry.telemetryLevel": "off"}`)},
	}},
	Container: kits.Container{
		Relay:      testRelay,
		CodeServer: &kits.CodeServer{Settings: "/home/coder/data/User/settings.json"},
		Tmpfs:      []string{"/home/coder", "/run/ide"},
		Cache:      "/cache",
	},
}

// ownKit is the kit of these tests as one of the learner's own, confirmed as the version whose files have
// the hash; "" for one not confirmed.
func ownKit(hash string) kits.Kit {
	kit := testKit
	kit.ID, kit.Home, kit.Confirmed = "own-beads", "0123abcd", hash
	return kit
}

// State is the state of the image of the kit of these tests, the learner's own among them; any other
// kit's is not there.
func (f *fakeImages) State(_ context.Context, kit kits.Kit) image.State {
	if strings.TrimPrefix(kit.ID, "own-") != testKit.ID {
		return image.State{State: image.Failed, Error: "gradus has no kit " + kit.ID}
	}
	f.mu.Lock()
	asked, state := f.asked, f.state
	f.mu.Unlock()
	if asked != nil {
		asked()
	}
	return state
}

func (f *fakeImages) Image(kit kits.Kit) string {
	if strings.TrimPrefix(kit.ID, "own-") != testKit.ID {
		return ""
	}
	return testTag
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
// test says so; and its root, as another web interface, with 503, or once the test says so with a
// redirect, as code-server sends its root to the folder it opens.
type fakeCodeServer struct {
	srv      *httptest.Server
	down     atomic.Bool
	root     atomic.Bool
	requests atomic.Int64
}

func newFakeCodeServer(t *testing.T) *fakeCodeServer {
	t.Helper()
	f := &fakeCodeServer{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.requests.Add(1)
		if r.URL.Path == "/" && f.root.Load() {
			http.Redirect(w, r, "/?folder=/workspace", http.StatusFound)
			return
		}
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
	// confirmed is the hash of the version of a kit of the learner's own confirmed now.
	confirmed atomic.Value
}

// deleted is what confirmed holds once the kit is deleted.
const deleted = "deleted"

func manager(t *testing.T, grace time.Duration) *managed {
	t.Helper()
	f := newFakeDocker(t)
	images := &fakeImages{state: image.State{State: image.Built, Image: testTag}, watchers: map[chan struct{}]struct{}{}}
	code := newFakeCodeServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	made := &managed{docker: f, images: images, code: code, quit: cancel}
	m := NewManager(ctx, Config{Docker: f.cli, UID: 1000, GID: 1000, Images: images, Grace: grace, Named: func(id string) kits.Named {
		hash, _ := made.confirmed.Load().(string)
		switch hash {
		case "":
			return kits.Named{ID: id, Standing: kits.Unconfirmed}
		case deleted:
			return kits.Named{ID: id, Standing: kits.Gone}
		}
		return kits.Named{ID: id, Standing: kits.Ready, Kit: ownKit(hash)}
	}})
	made.Manager = m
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
	return made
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
		"run", "--detach", "--interactive", "--pull", "never", "--name", "gradus-course-1000-" + testCourse,
		"--label", "io.gradus.container=course", "--label", "io.gradus.uid=1000", "--label", "io.gradus.pid=" + strconv.Itoa(os.Getpid()),
		"--label", "io.gradus.course=" + testCourse,
		"--init",
		"--network", "none",
		"--user", "1000:1000",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--read-only",
		// Entry 44: 4,096 processes, and three quarters of the 8 GiB Docker has, with no swap.
		"--pids-limit", "4096",
		"--memory", "6442450944",
		"--memory-swap", "6442450944",
		"--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=1g,mode=1777",
		"--tmpfs", "/home/coder:rw,nosuid,nodev,size=256m,uid=1000,gid=1000,mode=0700",
		"--tmpfs", "/run/ide:rw,nosuid,nodev,size=256m,uid=1000,gid=1000,mode=0700",
		"--mount", `type=bind,"source=` + strings.ReplaceAll(folder, `"`, `""`) + `",target=/workspace`,
		"--tmpfs", "/workspace/.vscode:ro,noexec,nosuid,nodev,size=4k,mode=0555",
		// The key of the course's IDE stays out of its terminal.
		"--env", "VSCODE_PROXY_URI=/proxy/{{port}}/",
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

// TestAContainerWidensWhatItsKitNames: a kit that widens its boundary (entry 44) adds to docker run
// gradus's profile of seccomp for namespaces, aslr and perf, with the rules of the names it has,
// from a file of its own that docker reads while it runs and that is gone once it has returned,
// and /dev/net/tun for tun; each name its flag alone, and every other flag as for a kit that
// widens nothing, which TestAContainerIsStartedAsTheDecisionSays holds to the flags of before.
func TestAContainerWidensWhatItsKitNames(t *testing.T) {
	for name, test := range map[string]struct {
		widen        []kits.Widening
		seccomp, tun bool
	}{
		"namespaces":          {[]kits.Widening{kits.Namespaces}, true, false},
		"namespaces and tun":  {[]kits.Widening{kits.Namespaces, kits.TUN}, true, true},
		"aslr":                {[]kits.Widening{kits.ASLR}, true, false},
		"perf":                {[]kits.Widening{kits.Perf}, true, false},
		"all four":            {[]kits.Widening{kits.Perf, kits.ASLR, kits.TUN, kits.Namespaces}, true, true},
		"an empty list of it": {[]kits.Widening{}, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			profile, err := seccompProfile(kits.Container{Widen: test.widen})
			if err != nil {
				t.Fatal(err)
			}
			m := manager(t, time.Minute)
			defer m.Hold(testCourse)()
			kit := testKit
			kit.Container.Widen = test.widen
			folder := t.TempDir()
			if _, err := m.Start(context.Background(), testCourse, kit, folder); err != nil {
				t.Fatal(err)
			}
			m.until(t, Running)

			got := m.docker.lines("run-args")
			at := slices.Index(got, "/tmp:rw,exec,nosuid,nodev,size=1g,mode=1777") + 1
			var widened []string
			if test.seccomp {
				if at+1 >= len(got) || got[at] != "--security-opt" || !strings.HasPrefix(got[at+1], "seccomp=") {
					t.Fatalf("docker run has no profile of seccomp after /tmp:\n%s", strings.Join(got, "\n"))
				}
				file := strings.TrimPrefix(got[at+1], "seccomp=")
				if !filepath.IsAbs(file) {
					t.Errorf("the profile's file is %q, not absolute", file)
				}
				if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("the profile's file is left once docker run returned: %v", err)
				}
				if copied, err := os.ReadFile(filepath.Join(m.docker.dir, "seccomp")); err != nil || string(copied) != string(profile) {
					t.Errorf("docker read a profile of %d bytes, %v; want gradus's, %d bytes", len(copied), err, len(profile))
				}
				widened = append(widened, got[at:at+2]...)
			}
			if test.tun {
				widened = append(widened, "--device", "/dev/net/tun")
			}
			if len(got) < at+len(widened) || !slices.Equal(got[at:at+len(widened)], widened) {
				t.Errorf("docker run\n%s\nwant after /tmp %q", strings.Join(got, "\n"), widened)
			}
			// What follows the widening is what follows /tmp for a kit that widens nothing.
			rest := got[at+len(widened):]
			if len(rest) == 0 || rest[0] != "--tmpfs" || rest[len(rest)-1] != testTag || slices.Contains(rest, "--device") || slices.Contains(rest, "--security-opt") {
				t.Errorf("docker run after the widening is %q", rest)
			}
			if !test.seccomp && slices.ContainsFunc(got, func(arg string) bool { return strings.HasPrefix(arg, "seccomp=") }) {
				t.Errorf("a kit of none of namespaces, aslr and perf has a profile of seccomp: %q", got)
			}
		})
	}
}

// A docker that cannot read the profile, or a machine of Docker with no /dev/net/tun, fails docker
// run: the crash says which, and what to do, beside Docker's own words; and of the profile it has the
// cause, by which the screen says it, as a daemon that refuses the profile it was sent has not.
func TestAWideningDockerRefusesIsSaid(t *testing.T) {
	for _, test := range []struct{ stderr, want, cause string }{
		{"docker: opening seccomp profile (/tmp/gradus-seccomp-1.json) failed: open /tmp/gradus-seccomp-1.json: no such file or directory\n\nRun 'docker run --help' for more information", "start it with TMPDIR", CauseProfile},
		{"docker: opening seccomp profile (/home/learner/.tmp/gradus-seccomp-1.json) failed: open /home/learner/.tmp/gradus-seccomp-1.json: permission denied", "Docker's snap on Ubuntu", CauseProfile},
		{"docker: Error response from daemon: Decoding seccomp profile failed: invalid character", "the container did not start", ""},
		{`docker: Error response from daemon: error gathering device information while adding custom device "/dev/net/tun": no such file or directory`, "modprobe tun", ""},
	} {
		m := manager(t, time.Minute)
		release := m.Hold(testCourse)
		m.docker.write("run-fails", test.stderr)
		kit := testKit
		kit.Container.Widen = []kits.Widening{kits.Namespaces, kits.TUN}
		if _, err := m.Start(context.Background(), testCourse, kit, t.TempDir()); err != nil {
			t.Fatal(err)
		}
		state := m.until(t, Crashed)
		if !strings.Contains(state.Error, test.want) || !strings.Contains(state.Error, test.stderr) {
			t.Errorf("the crash says %q, want %q and Docker's words", state.Error, test.want)
		}
		if state.Cause != test.cause || strings.Contains(state.Error, "snap") != (test.cause == CauseProfile) {
			t.Errorf("the crash of %q has the cause %q and says %q, want the cause %q", test.stderr, state.Cause, state.Error, test.cause)
		}
		if said := strings.Join(state.Output, "\n"); test.cause != "" && said != strings.ReplaceAll(test.stderr, "\n\n", "\n") {
			t.Errorf("Docker's words are kept as %q, want those of %q", said, test.stderr)
		}
		release()
	}
}

// A profile of seccomp that cannot be written is a crash of the container's start, as any fault
// before docker run, and docker run is not run without it.
func TestAProfileNotWrittenIsACrash(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	kit := testKit
	kit.Container.Widen = []kits.Widening{kits.ASLR}
	if _, err := m.Start(context.Background(), testCourse, kit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	state := m.until(t, Crashed)
	if !strings.Contains(state.Error, "the profile of seccomp could not be written") {
		t.Errorf("the crash says %q", state.Error)
	}
	if slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "run ") }) {
		t.Error("docker run ran with no profile")
	}
}

func TestNoContainerStartsWithoutTheImage(t *testing.T) {
	m := manager(t, time.Minute)
	for _, state := range []string{image.NoDocker, image.NoAccess, image.Unsupported, image.NotBuilt, image.Building, image.Failed} {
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

// TestAnotherKitStopsTheContainer: a goal confirmed with another kit stops the course's container at
// once and tells its page, whose state is then the new kit's; the same kit stops nothing, and a
// start or a command of another kit stops the one of the old kit before it starts its own.
func TestAnotherKitStopsTheContainer(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := t.TempDir()
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	changed, stop := m.Watch(testCourse)
	defer stop()
	drain(changed)

	m.Rekit(testCourse, testKit.ID)
	told(t, changed)
	if m.State(context.Background(), testCourse, testKit).State != Running || len(m.docker.lines("removed")) != 0 {
		t.Fatal("the same kit stopped the container")
	}

	other := kits.Kit{ID: "abacus"}
	m.Rekit(testCourse, other.ID)
	told(t, changed)
	m.removed(t, 1)
	if got := m.State(context.Background(), testCourse, other); got.State != image.Failed || !strings.Contains(got.Error, "no kit abacus") {
		t.Errorf("the state of the course of another kit is %+v, want its image's", got)
	}
	if got := m.State(context.Background(), testCourse, testKit); got.State != image.Built {
		t.Errorf("the old kit's state is %+v, want its image's, built", got)
	}
	if m.Transport(testCourse) != nil {
		t.Error("the bridge leads to the container of the old kit")
	}

	// A start of another kit, a goal confirmed meanwhile, stops the old kit's container first.
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	if state, err := m.Start(context.Background(), testCourse, other, folder); err != nil || state.State != image.Failed {
		t.Errorf("a start of another kit gave %+v, %v, want its image's state", state, err)
	}
	m.removed(t, 2)

	// A goal of no kit stops it too, and its course has no container.
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.Rekit(testCourse, "")
	m.removed(t, 3)
	if got := m.State(context.Background(), testCourse, kits.Kit{}); got.State != NoKit {
		t.Errorf("a course of no kit is %+v", got)
	}

	// A course nothing is kept of is told nothing, and nothing is made of it.
	m.Rekit("2026-12-10-120000-none", other.ID)
	m.mu.Lock()
	_, kept := m.courses["2026-12-10-120000-none"]
	m.mu.Unlock()
	if kept {
		t.Error("a course nothing was kept of is kept")
	}
}

// drain takes what the channel holds.
func drain(changed <-chan struct{}) {
	select {
	case <-changed:
	default:
	}
}

// told waits for the channel to say a change.
func told(t *testing.T, changed <-chan struct{}) {
	t.Helper()
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Fatal("the change was not told")
	}
}

// bareKit is a kit of the tests whose image holds no web interface, no shell and no timeout, as
// the kit of internal/kittest: it names no path to write, no cache and no relay.
var bareKit = kits.Kit{ID: "beads"}

// TestAKitWithNoWebInterfaceAndNoShell: its container starts with the boundary and nothing of the
// kit's, and runs once it is started, with no bridge; a command runs as it is, with neither timeout
// nor sh; and one past its limit stops the container, the command with it, the next command
// starting it anew.
func TestAKitWithNoWebInterfaceAndNoShell(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("no-tools", "")
	folder := t.TempDir()
	if _, err := m.Start(context.Background(), testCourse, bareKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	if m.code.requests.Load() != 0 {
		t.Error("a kit with no web interface was asked whether it answers")
	}
	if m.Transport(testCourse) != nil {
		t.Error("a kit with no web interface has a bridge")
	}
	args := m.docker.lines("run-args")
	if !slices.Contains(args, "--interactive") || slices.ContainsFunc(args, func(arg string) bool {
		return strings.Contains(arg, "/home/coder") || strings.Contains(arg, "type=volume")
	}) || slices.Contains(m.docker.lines("calls"), "volume create gradus-cache-1000-beads") {
		t.Errorf("docker run of a kit that names nothing: %q", args)
	}

	m.docker.write("exec.sh", `printf '%s\n' "$@" > "$dir/exec-args"; echo sum`)
	res, err := m.Exec(context.Background(), testCourse, bareKit, folder, ".", []string{"count", "beads"}, time.Minute)
	if err != nil || res != (Result{Output: "sum\n"}) {
		t.Fatalf("a command with no shell: %+v, %v", res, err)
	}
	want := []string{"exec", "--user", "1000:1000", "--workdir", "/workspace", Name(1000, testCourse), "count", "beads"}
	if got := m.docker.lines("exec-args"); !slices.Equal(got, want) {
		t.Errorf("docker exec\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if _, err := m.Exec(context.Background(), testCourse, bareKit, folder, ".", []string{"count"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if probes := m.probes(); probes != 1 {
		t.Errorf("the container was asked for its tools %d times, want once", probes)
	}

	m.docker.write("exec.sh", "sleep 10\n")
	began := time.Now()
	res, err = m.Exec(context.Background(), testCourse, bareKit, folder, ".", []string{"count"}, 200*time.Millisecond)
	if err != nil || !res.TimedOut || res.Code != killed {
		t.Errorf("a command past its limit: %+v, %v", res, err)
	}
	if took := time.Since(began); took > 5*time.Second {
		t.Errorf("it ended after %v", took)
	}
	m.removed(t, 1)
	if got := m.State(context.Background(), testCourse, bareKit); got.State != image.Built {
		t.Errorf("after the limit the course is %+v, want no container, its image built", got)
	}
	m.docker.write("exec.sh", "echo again")
	if res, err := m.Exec(context.Background(), testCourse, bareKit, folder, ".", []string{"count"}, time.Minute); err != nil || res.Output != "again\n" {
		t.Errorf("the next command: %+v, %v", res, err)
	}
}

// TestAKitOfAnotherWebInterface: its container runs once its root answers through the bridge, with
// any answer but a fault of the server; the theme is not written into it.
func TestAKitOfAnotherWebInterface(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.theme = func() string { return theme.Light }
	web := testKit
	web.Container.CodeServer = nil
	if _, err := m.Start(context.Background(), testCourse, web, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	// The fake answers its root with 503, a fault, and the container waits.
	time.Sleep(3 * readyPoll)
	if got := m.State(context.Background(), testCourse, web); got.State != Starting || m.code.requests.Load() == 0 {
		t.Fatalf("a web interface that faults: %+v", got)
	}
	m.code.root.Store(true)
	m.until(t, Running)
	if slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "exec ") }) {
		t.Errorf("the theme was written into an interface not code-server: %q", m.docker.lines("calls"))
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
	if crashed.ExitCode == nil || *crashed.ExitCode != 3 || crashed.Error != "the container's start ended with 3" ||
		!slices.Equal(crashed.Output, []string{"[info] code-server started", "Error: out of memory"}) || crashed.Image != testTag || !crashed.Ran {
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

// A container that ends before its web interface answers never ran, and the crash does not say it did.
func TestAContainerThatEndsBeforeItAnswersNeverRan(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.code.down.Store(true)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	// Its web interface is asked only once the container is started.
	for deadline := time.Now().Add(5 * time.Second); m.code.requests.Load() == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the web interface was not asked")
		}
	}
	m.docker.write("exit-"+Name(1000, testCourse), "127\n")
	if crashed := m.until(t, Crashed); crashed.ExitCode == nil || *crashed.ExitCode != 127 || crashed.Ran {
		t.Errorf("the crash is %+v", crashed)
	}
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

// A container is not started with no limit of memory: a daemon that does not say how much it has, or
// says what gradus cannot read, is a crash, and no `docker run` runs; a start once it answers
// starts the container.
func TestAContainerWhoseMemoryDockerDoesNotSayHasCrashed(t *testing.T) {
	for _, tc := range []struct {
		name, file, content, want string
	}{
		{"fails", "info-fails", "Cannot connect to the Docker daemon", "Cannot connect to the Docker daemon"},
		{"no JSON", "info", "<no value>", "what `docker info` could not be read from"},
		{"nothing said", "info", `{"host":{"memTotal":8589934592}}`, "did not say, in `docker info`, how much memory"},
		{"no word of a limit", "info", `{"MemTotal":8589934592,"MemoryLimit":true,"SwapLimit":true}`, "did not say, in `docker info`"},
		{"nothing", "info", `{"MemTotal":0,"MemoryLimit":true,"SwapLimit":true,"PidsLimit":true}`, "0 bytes of memory, too little"},
		{"less than a mebibyte", "info", `{"MemTotal":1048575,"MemoryLimit":true,"SwapLimit":true,"PidsLimit":true}`, "1048575 bytes of memory, too little"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := manager(t, time.Minute)
			defer m.Hold(testCourse)()
			m.docker.write(tc.file, tc.content)
			folder := t.TempDir()
			if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
				t.Fatal(err)
			}
			crashed := m.until(t, Crashed)
			if crashed.ExitCode != nil || !strings.Contains(crashed.Error, "the container did not start: the daemon") ||
				!strings.Contains(crashed.Error, tc.want) {
				t.Errorf("the crash is %+v", crashed)
			}
			if slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "run ") }) {
				t.Error("docker run ran with no limit of memory")
			}

			if err := os.Remove(filepath.Join(m.docker.dir, tc.file)); err != nil {
				t.Fatal(err)
			}
			if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
				t.Fatal(err)
			}
			m.until(t, Running)
		})
	}
}

func TestTheLimitOfMemoryIsThreeQuartersOfDockersInMebibytes(t *testing.T) {
	for total, want := range map[int64]int64{
		8 << 30:              6 << 30,
		99991707648:          74993106944, // the dev container's Docker, 95 GB
		4<<30 + 4096:         3 << 30,
		1 << 20:              0,
		0:                    0,
		1<<20 + 1<<20/3 + 17: 1 << 20,
	} {
		if got := memoryLimit(total); got != want || got%(1<<20) != 0 {
			t.Errorf("the limit of %d is %d, want %d", total, got, want)
		}
	}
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
	if crashed.Error != "the kit's web interface did not answer in 300ms" || crashed.Ran {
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
	// The fake has noted the container and sleeps: a stop before it would have nothing to remove.
	made := filepath.Join(m.docker.dir, "made-"+Name(1000, testCourse))
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if _, err := os.Stat(made); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("docker run has not begun in 5 s")
		}
	}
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
	f.write("ps", fmt.Sprintf("aaa running %d\nbbb running %d\nccc exited \nddd running %d\n", ended.Process.Pid, running.Process.Pid, os.Getpid()))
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
		`ps --all --filter label=io.gradus.container=course --filter label=io.gradus.uid=1000 --format {{.ID}} {{.State}} {{.Label "io.gradus.pid"}}`,
		"rm --force --volumes aaa ccc ddd",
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

// A container of the course's name gradus knows nothing of is left alone: one with none of its labels, or
// one Docker does not say whose it is.
func TestAContainerOfTheCoursesNameNobodyKnowsIsLeftAlone(t *testing.T) {
	for _, tc := range []struct{ ps, said string }{
		{"ps) cat", "a container gradus did not start has the name of this course's"},
		{"ps) echo 'Cannot connect to the Docker daemon' >&2; exit 1; cat", "a container has the name of this course's already, and Docker did not say whose it is"},
	} {
		m := manager(t, time.Minute)
		release := m.Hold(testCourse)
		m.docker.script(strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "ps) cat", tc.ps, 1))
		m.docker.write("run-fails", `docker: Error response from daemon: Conflict. The container name "/gradus-course-1000-`+testCourse+`" is already in use by container "0123".`)
		if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
			t.Fatal(err)
		}
		if crashed := m.until(t, Crashed); !strings.HasPrefix(crashed.Error, tc.said) {
			t.Errorf("the crash is %+v, want %q", crashed, tc.said)
		}
		release()
		m.quit()
		if err := m.Wait(context.Background()); err != nil {
			t.Fatal(err)
		}
		if removed := m.docker.lines("removed"); removed != nil {
			t.Errorf("the containers removed are %q, want none", removed)
		}
	}
}

// Another gradus of the same folder of courses was killed while this one runs: its container has the name,
// which the clean of this one's start could not find.
func TestTheContainerOfAGradusKilledMeanwhileGivesItsName(t *testing.T) {
	running := exec.Command("sleep", "30")
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = running.Process.Kill()
		_ = running.Wait()
	})
	killed := exec.Command("true")
	if err := killed.Run(); err != nil {
		t.Fatal(err)
	}
	conflict := "docker: Error response from daemon: Conflict. The container name \"/" + Name(1000, testCourse) + "\" is already in use by container \"0123\"."
	for _, tc := range []struct {
		name  string
		state string
		pid   int
		// freed says whether the removal of the container leaves its name.
		freed bool
		want  string
		runs  int
		said  string
	}{
		{"killed", "running", killed.Process.Pid, true, Running, 2, ""},
		// The machine was started again, and another process has the pid of the gradus that is no more.
		{"gone with the machine", "exited", running.Process.Pid, true, Running, 2, ""},
		{"killed, its container staying", "running", killed.Process.Pid, false, Crashed, 2, "the container a gradus before left"},
		{"alive", "running", running.Process.Pid, true, Crashed, 1, "the container of this course runs already, started by another gradus"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := manager(t, time.Minute)
			defer m.Hold(testCourse)()
			<-m.cleaned
			if tc.freed {
				m.docker.script(strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "rm) ", "rm) case \"$*\" in *0123) rm -f \"$dir/run-fails\" ;; esac; ", 1))
			}
			m.docker.write("ps", fmt.Sprintf("0123 %s %d\n", tc.state, tc.pid))
			m.docker.write("run-fails", conflict)
			m.docker.write("logs", "a line of the other's\n")
			if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
				t.Fatal(err)
			}
			state := m.until(t, tc.want)
			if tc.want == Crashed && !strings.HasPrefix(state.Error, tc.said) {
				t.Errorf("the crash is %+v", state)
			}
			runs := 0
			for _, call := range m.docker.lines("calls") {
				if strings.HasPrefix(call, "run ") {
					runs++
				}
			}
			if runs != tc.runs {
				t.Errorf("docker run ran %d times, want %d", runs, tc.runs)
			}
			if removed := slices.Contains(m.docker.lines("removed"), "0123"); removed != (tc.name != "alive") {
				t.Errorf("the container of the other gradus was removed: %t", removed)
			}
			if tc.name == "alive" {
				// It is another's until that gradus stops: neither read, nor removed by its name, at the crash or
				// at the end of this one.
				if state.Output != nil {
					t.Errorf("the crash gives the log of another gradus's container: %q", state.Output)
				}
				m.quit()
				if err := m.Wait(context.Background()); err != nil {
					t.Fatal(err)
				}
				if removed := m.docker.lines("removed"); removed != nil {
					t.Errorf("the containers removed are %q, want none", removed)
				}
			}
			asked := "ps --all --filter label=io.gradus.container=course --filter label=io.gradus.uid=1000 --filter label=io.gradus.course=" + testCourse + " "
			if !slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, asked) }) {
				t.Errorf("the calls are %q", m.docker.lines("calls"))
			}
		})
	}
}

func TestAStopDuringARunThatIgnoresItsInterruptEndsInTime(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	// docker run that ignores Ctrl+C, and is killed only at docker.StopDelay; Docker lists a container of this
	// gradus's each time it is asked.
	m.docker.write("ps", fmt.Sprintf("%s created %d\n", Name(1000, testCourse), os.Getpid()))
	stubborn := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "run)\n", "run)\n    trap '' INT; sleep 30\n", 1)
	m.docker.script(stubborn)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	began := time.Now()
	m.quit()
	// Removed at once, while docker run is interrupted.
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

// A stop while `docker run` runs, before it is known whose container has the name, removes this gradus's
// alone: not another gradus's, nor one gradus did not start, which docker ps does not list.
func TestAStopDuringTheRunLeavesTheContainerOfAnother(t *testing.T) {
	for name, listed := range map[string]string{
		"of another gradus":    fmt.Sprintf("0123 running %d\n", os.Getppid()),
		"gradus did not start": "\n",
	} {
		t.Run(name, func(t *testing.T) {
			m := manager(t, time.Minute)
			defer m.Hold(testCourse)()
			m.docker.write("ps", listed)
			m.docker.script(strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "run)\n", "run)\n    touch \"$dir/runs\"; sleep 30\n", 1))
			if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
				t.Fatal(err)
			}
			for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
				if _, err := os.Stat(filepath.Join(m.docker.dir, "runs")); err == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("docker run does not run")
				}
			}
			m.quit()
			waiting, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := m.Wait(waiting); err != nil {
				t.Fatal(err)
			}
			if removed := m.docker.lines("removed"); removed != nil {
				t.Errorf("the containers removed are %q, want none", removed)
			}
		})
	}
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

// probes counts the times the fake was asked for the tools of a container.
func (m *managed) probes() int {
	n := 0
	for _, call := range m.docker.lines("calls") {
		if strings.Contains(call, "command -v timeout") {
			n++
		}
	}
	return n
}

// TestAProbeThatFailsIsNotKept: a failure of the question for the tools that is not their answer —
// the daemon out of reach — fails the command, and the next command asks again, and finds them.
func TestAProbeThatFailsIsNotKept(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("exec.sh", `printf '%s\n' "$@" > "$dir/exec-args"`)
	m.docker.write("tools-fails", "")
	folder := t.TempDir()
	if _, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "vet"}, time.Minute); err == nil ||
		!strings.Contains(err.Error(), "Cannot connect to the Docker daemon") {
		t.Fatalf("a command whose probe failed: %v", err)
	}
	if _, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "vet"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if got := m.docker.lines("exec-args"); !slices.Contains(got, "timeout") || m.probes() != 2 {
		t.Errorf("after a probe that failed the command ran %q, asked %d times", got, m.probes())
	}
	if !slices.Contains(m.docker.lines("calls"), "exec --user 1000:1000 --workdir /workspace "+Name(1000, testCourse)+" sh -c command -v timeout >/dev/null 2>&1") {
		t.Errorf("the probe was not run in the workspace: %q", m.docker.lines("calls"))
	}
}

// TestACommandGivenUpWithNoTimeoutStopsTheContainer: in a container with no timeout, a command
// given up before its end — the call that ran it gone — stops the container, since nothing inside
// ends it.
func TestACommandGivenUpWithNoTimeoutStopsTheContainer(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("no-tools", "")
	m.docker.write("exec.sh", "sleep 10\n")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, err := m.Exec(ctx, testCourse, bareKit, t.TempDir(), ".", []string{"count"}, time.Minute); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a command given up: %v", err)
	}
	m.removed(t, 1)
}

// TestAHaltOfAContainerReplacedStopsNothing: the end of a command of a container stopped and
// replaced since — of the same name — does not stop the one that replaced it.
func TestAHaltOfAContainerReplacedStopsNothing(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := t.TempDir()
	if _, err := m.Start(context.Background(), testCourse, bareKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	old := m.runningBox(testCourse, bareKit)
	m.Rekit(testCourse, "")
	m.removed(t, 1)
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.halt(testCourse, old)
	if m.State(context.Background(), testCourse, testKit).State != Running || m.stillRuns(testCourse, old) {
		t.Error("the halt of the old container stopped the new one, or the old one still runs")
	}
}
