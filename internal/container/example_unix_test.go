//go:build unix

package container

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// exampleManager is a manager whose learner has confirmed the first version of the kit.
func exampleManager(t *testing.T) *managed {
	t.Helper()
	was, before := lasts, fellWait
	lasts, fellWait = 300*time.Millisecond, 300*time.Millisecond
	t.Cleanup(func() { lasts, fellWait = was, before })
	m := manager(t, time.Minute)
	m.confirmed.Store("1")
	return m
}

func (m *managed) example(ctx context.Context, kit kits.Kit, folder string, argv ...string) (Result, error) {
	return m.Example(ctx, kit, folder, "example", argv, time.Minute)
}

// left checks that nothing is left of the examples, n of them: each container removed with its
// volumes, and nothing of it kept.
func (m *managed) left(t *testing.T, n int) {
	t.Helper()
	made := map[string]bool{}
	for _, name := range m.docker.lines("removed") {
		if strings.HasPrefix(name, Name(1000, examplePrefix)) {
			made[name] = true
		}
	}
	if len(made) != n {
		t.Errorf("the containers removed are %q, want %d", m.docker.lines("removed"), n)
	}
	for _, call := range m.docker.lines("calls") {
		if strings.HasPrefix(call, "rm ") && !strings.HasPrefix(call, "rm --force --volumes ") {
			t.Errorf("a container is removed without its volumes: %s", call)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.courses {
		if isExample(id) {
			t.Errorf("of the example %s is kept", id)
		}
	}
	if len(m.deleted) != 0 {
		t.Errorf("of the examples %v are kept", m.deleted)
	}
}

// The container of an example is a course's, but for its id, its folder and the volume of its cache,
// which has no name and none made: so it goes with the container.
func TestTheContainerOfAnExampleIsACourses(t *testing.T) {
	m := exampleManager(t)
	m.docker.write("exec.sh", "echo \"$*\" >> \"$dir/ran\"\necho done\n")
	folder := t.TempDir()
	if _, err := m.Exec(context.Background(), testCourse, ownKit("1"), folder, "example", []string{"go", "vet"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	course := m.docker.lines("run-args")
	volumes := func() (made int) {
		for _, call := range m.docker.lines("calls") {
			if strings.HasPrefix(call, "volume create ") {
				made++
			}
		}
		return made
	}
	before := volumes()
	res, err := m.example(context.Background(), ownKit("1"), folder, "go", "vet")
	if err != nil || res.Code != 0 || res.Output != "done\n" {
		t.Fatalf("the example ended %+v, %v", res, err)
	}
	example := m.docker.lines("run-args")
	at := slices.Index(example, "--name") + 1
	id := strings.TrimPrefix(example[at], Name(1000, ""))
	if !strings.HasPrefix(id, "kit-example-own-beads-") {
		t.Errorf("the container is %s", example[at])
	}
	for i, arg := range example {
		arg = strings.ReplaceAll(arg, id, testCourse)
		if arg == "type=volume,target=/cache" {
			arg = "type=volume,source=gradus-cache-1000-own-beads-0123abcd,target=/cache"
		}
		example[i] = arg
	}
	if !slices.Equal(example, course) {
		t.Errorf("the container of an example starts with\n%q, a course's with\n%q", example, course)
	}
	if volumes() != before {
		t.Error("a volume with a name is made for an example")
	}
	if ran := m.docker.lines("ran"); len(ran) != 2 || strings.ReplaceAll(ran[1], id, testCourse) != ran[0] {
		t.Errorf("the commands are %q", ran)
	}
	m.left(t, 1)
}

// How a command ended is a result, with the code of a program that could not be run too; a container
// that did not start, or ended under the command, is a crash of it; and what Docker refused, an error.
func TestHowAnExampleEnds(t *testing.T) {
	const crashes = `n=$(docker_name() { for a in "$@"; do case "$a" in gradus-*) echo "$a" ;; esac; done; }; docker_name "$@")` + "\n" +
		`echo 7 > "$dir/exit-$n"; while [ ! -f "$dir/gone-$n" ]; do sleep 0.02; done; exit 1` + "\n"
	// The command is killed with its container, whose end Docker tells after that of the command.
	const late = `for a in "$@"; do case "$a" in gradus-*) n="$a" ;; esac; done` + "\n" +
		`(sleep 0.1; echo 7 > "$dir/exit-$n") > /dev/null 2>&1 &` + "\nexit 137\n"
	for name, c := range map[string]struct {
		exec, runFails, noTools string
		code                    int
		crashed                 bool
		err                     string
	}{
		"another code":       {exec: "echo wrong\nexit 3\n", code: 3},
		"no program":         {exec: "echo 'OCI runtime exec failed: exec: \"go\": executable file not found in $PATH: unknown' >&2\nexit 127\n", code: 127, noTools: "1"},
		"not a program":      {exec: "echo 'permission denied' >&2\nexit 126\n", code: 126},
		"a code of Docker's": {exec: "echo wrong\nexit 125\n", code: 125},
		"the daemon refuses": {exec: "echo 'Error response from daemon: no' >&2\nexit 1\n", err: "docker exec did not run the command"},
		"refuses by a code":  {exec: "echo 'Error response from daemon: no' >&2\nexit 125\n", err: "docker exec did not run the command"},
		"no container":       {runFails: "docker: Error response from daemon: OCI runtime create failed: exec: \"nope\": executable file not found in $PATH", crashed: true},
		"no room":            {runFails: "docker: Error response from daemon: OCI runtime create failed: no space left on device", err: "the container did not start: "},
		"no daemon":          {runFails: "docker: Cannot connect to the Docker daemon", err: "the container did not start: "},
		"no TUN":             {runFails: "docker: Error response from daemon: error gathering device information: /dev/net/tun", err: "makes TUN devices"},
		"killed":             {exec: "echo x\nexit 137\n", code: 137},
		"an end told late":   {exec: late, crashed: true},
		"ended by the kit":   {exec: crashes, crashed: true},
	} {
		t.Run(name, func(t *testing.T) {
			m := exampleManager(t)
			m.docker.write("exec.sh", c.exec)
			if c.runFails != "" {
				m.docker.write("run-fails", c.runFails)
			}
			if c.noTools != "" {
				m.docker.write("no-tools", c.noTools)
			}
			res, err := m.example(context.Background(), ownKit("1"), t.TempDir(), "go", "vet")
			fallen := new(NotReadyError)
			switch {
			case c.crashed:
				if !errors.As(err, &fallen) || fallen.State.State != Crashed {
					t.Errorf("it ended %+v, %v; want a crash", res, err)
				}
			case c.err != "":
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Errorf("it ended %+v, %v; want %s", res, err, c.err)
				}
			case err != nil || res.Code != c.code || res.Output == "":
				t.Errorf("it ended %+v, %v; want %d", res, err, c.code)
			}
			m.left(t, 1)
		})
	}
}

// The container of a kit of no command is started, and must last.
func TestTheExampleOfAKitOfNoCommand(t *testing.T) {
	m := exampleManager(t)
	if res, err := m.example(context.Background(), ownKit("1"), t.TempDir()); err != nil || res.Code != 0 {
		t.Errorf("a container that lasts: %+v, %v", res, err)
	}
	m.left(t, 1)

	lasts = 5 * time.Second
	done := make(chan error, 1)
	go func() {
		_, err := m.example(context.Background(), ownKit("1"), t.TempDir())
		done <- err
	}()
	name := ""
	for deadline := time.Now().Add(5 * time.Second); name == "" && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		for _, call := range m.docker.lines("calls") {
			if waited, is := strings.CutPrefix(call, "wait "+Name(1000, examplePrefix)); is {
				if at := Name(1000, examplePrefix) + waited; !slices.Contains(m.docker.lines("removed"), at) {
					name = at
				}
			}
		}
	}
	m.docker.write("logs", "nope: no such command\n")
	m.docker.write("exit-"+name, "2\n")
	fallen := new(NotReadyError)
	if err := <-done; !errors.As(err, &fallen) || fallen.State.State != Crashed || fallen.State.ExitCode == nil || *fallen.State.ExitCode != 2 ||
		!slices.Contains(fallen.State.Output, "nope: no such command") {
		t.Errorf("a container that ended: %v", err)
	}
	m.left(t, 2)
}

// An example given up, one of a version no more confirmed and one when gradus stops run no further, and
// leave nothing.
func TestAnExampleGivenUp(t *testing.T) {
	m := exampleManager(t)
	if _, err := m.example(context.Background(), ownKit("2"), t.TempDir(), "go"); !errors.Is(err, ErrAnotherVersion) {
		t.Errorf("of a version not confirmed: %v", err)
	}
	m.images.set(image.State{State: image.NotBuilt, Image: testTag})
	refused := new(NotReadyError)
	if _, err := m.example(context.Background(), ownKit("1"), t.TempDir(), "go"); !errors.As(err, &refused) || refused.State.State != image.NotBuilt {
		t.Errorf("with no image: %v", err)
	}
	m.images.set(image.State{State: image.Built, Image: testTag})

	m.docker.write("exec.sh", `touch "$dir/began"`+"\nsleep 5\n")
	began := func() {
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if err := os.Remove(filepath.Join(m.docker.dir, "began")); err == nil {
				return
			}
		}
		t.Error("the command did not begin")
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { began(); cancel() }()
	if _, err := m.example(ctx, ownKit("1"), t.TempDir(), "go"); !errors.Is(err, context.Canceled) {
		t.Errorf("given up: %v", err)
	}
	go func() { began(); m.quit() }()
	if _, err := m.example(context.Background(), ownKit("1"), t.TempDir(), "go"); !errors.Is(err, ErrStopping) {
		t.Errorf("when gradus stops: %v", err)
	}
	if _, err := m.example(context.Background(), ownKit("1"), t.TempDir(), "go"); !errors.Is(err, ErrStopping) {
		t.Errorf("once gradus has stopped: %v", err)
	}
	for _, call := range m.docker.lines("calls") {
		if name, is := strings.CutPrefix(call, "wait "); is && !slices.Contains(m.docker.lines("removed"), name) {
			t.Errorf("%s is left", name)
		}
	}
}
