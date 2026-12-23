//go:build unix

package container

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
)

// execScript is what the fake's `docker exec` of a command does: it writes its arguments down, says
// a line on each of its outputs, and exits with 3.
const execScript = `printf '%s\n' "$@" > "$dir/exec-args"
echo "out"; echo "err" >&2
exit 3
`

// TestACommandRunsInTheCoursesContainer: a command of the model with no container starts it, waits
// until it runs, and runs by docker exec as the decision says — the learner's uid, the folder in
// /workspace, the limit inside by timeout, umask 022 —, its output and its code given back; the
// container it started with no page open stops once its grace has passed after the command.
func TestACommandRunsInTheCoursesContainer(t *testing.T) {
	m := manager(t, 300*time.Millisecond)
	m.docker.write("exec.sh", execScript)
	folder := t.TempDir()

	res, err := m.Exec(context.Background(), testCourse, testKit, folder, "lessons/one", []string{"go", "test", "-race", "."}, 90*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if res != (Result{Code: 3, Output: "out\nerr\n"}) {
		t.Errorf("the result is %+v", res)
	}
	want := []string{
		"exec", "--user", "1000:1000", "--workdir", "/workspace/lessons/one", Name(1000, testCourse),
		"timeout", "-s", "KILL", "90s",
		"sh", "-c", `umask 022 && exec "$@"`, "sh",
		"go", "test", "-race", ".",
	}
	if got := m.docker.lines("exec-args"); !slices.Equal(got, want) {
		t.Errorf("docker exec\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !slices.ContainsFunc(m.docker.lines("run-args"), func(arg string) bool { return strings.Contains(arg, "source="+folder+",") }) {
		t.Errorf("the container was not started on the course's workspace: %q", m.docker.lines("run-args"))
	}
	if m.State(context.Background(), testCourse, testKit).State != Running {
		t.Error("the container does not run after the command")
	}
	// No page holds it: it stops after its grace.
	m.removed(t, 1)
}

// TestACommandHoldsTheContainer: while a command runs its container is not stopped, though no page
// of the course is open and the grace passes; it stops after the grace once the command has ended.
func TestACommandHoldsTheContainer(t *testing.T) {
	m := manager(t, 100*time.Millisecond)
	m.docker.write("exec.sh", "sleep 0.5\necho done\n")
	res, err := m.Exec(context.Background(), testCourse, testKit, t.TempDir(), ".", []string{"go", "vet", "."}, time.Minute)
	if err != nil || res.Output != "done\n" || res.Code != 0 {
		t.Fatalf("Exec = %+v, %v", res, err)
	}
	if removed := m.docker.lines("removed"); len(removed) != 0 {
		t.Errorf("the container was removed while its command ran: %q", removed)
	}
	m.removed(t, 1)
	if !slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "exec --user 1000:1000 --workdir /workspace ") }) {
		t.Errorf("the folder of the workspace itself: %q", m.docker.lines("calls"))
	}
}

// TestACommandPastItsLimit: a command killed by timeout at its limit, 137 once the limit has passed,
// has timed out; one that exits with 137 before it has not; and one whose docker exec does not end
// by the limit and a grace after it is interrupted by gradus, and has timed out too.
func TestACommandPastItsLimit(t *testing.T) {
	saved := execGrace
	execGrace = 200 * time.Millisecond
	t.Cleanup(func() { execGrace = saved })
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := t.TempDir()

	m.docker.write("exec.sh", "sleep 0.3\nexit 137\n")
	res, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "test", "."}, 200*time.Millisecond)
	if err != nil || !res.TimedOut || res.Code != 137 {
		t.Errorf("killed at its limit: %+v, %v", res, err)
	}
	if args := m.docker.lines("calls"); !slices.ContainsFunc(args, func(call string) bool { return strings.Contains(call, " timeout -s KILL 0.2s sh ") }) {
		t.Errorf("the limit is not timeout's: %q", args)
	}

	m.docker.write("exec.sh", "exit 137\n")
	if res, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "test", "."}, time.Minute); err != nil || res.TimedOut || res.Code != 137 {
		t.Errorf("killed before its limit: %+v, %v", res, err)
	}

	m.docker.write("exec.sh", "sleep 10\n")
	began := time.Now()
	res, err = m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "test", "."}, 100*time.Millisecond)
	if err != nil || !res.TimedOut {
		t.Errorf("a docker exec that did not end: %+v, %v", res, err)
	}
	if took := time.Since(began); took > 5*time.Second {
		t.Errorf("it was interrupted after %v", took)
	}
}

// TestACommandWithNoContainerToRunIn: with no image to start the container from, or one that
// crashed, the command is refused, saying why and that the solution is judged by reading it; nothing
// runs.
func TestACommandWithNoContainerToRunIn(t *testing.T) {
	m := manager(t, time.Minute)
	for _, state := range []string{image.NoDocker, image.NoAccess, image.Unsupported, image.NotBuilt, image.Building, image.Failed} {
		m.images.set(image.State{State: state, Image: testTag})
		_, err := m.Exec(context.Background(), testCourse, testKit, t.TempDir(), ".", []string{"go", "vet"}, time.Minute)
		var notReady *NotReadyError
		if !errors.As(err, &notReady) || notReady.State.State != state || !strings.Contains(err.Error(), "judged by reading it") {
			t.Errorf("with the image %s: %v", state, err)
		}
	}
	m.images.set(image.State{State: image.Built, Image: testTag})
	m.docker.write("run-fails", "docker: Error response from daemon: Conflict.")
	_, err := m.Exec(context.Background(), testCourse, testKit, t.TempDir(), ".", []string{"go", "vet"}, time.Minute)
	if notReady := new(NotReadyError); !errors.As(err, &notReady) || notReady.State.State != Crashed ||
		!strings.HasPrefix(err.Error(), "the course's container crashed (the container did not start: ") {
		t.Errorf("with a container that did not start: %v", err)
	}
	if slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "exec ") }) {
		t.Errorf("a command ran: %q", m.docker.lines("calls"))
	}
	for state, want := range map[string]string{"paused": "the course's container is paused", Crashed: "the course's container crashed, and the learner starts it again", image.Built: "the course's container stopped before the command ran"} {
		if got := (&NotReadyError{State: image.State{State: state}}).Error(); !strings.HasPrefix(got, want) {
			t.Errorf("%s: %q", state, got)
		}
	}
}

// TestACommandWhoseContainerStops: a container that ends while its command runs gives no result
// of the command, but says so; a command whose call ends while its container starts ends with it;
// once gradus stops, no command runs.
func TestACommandWhoseContainerStops(t *testing.T) {
	m := manager(t, time.Minute)
	// The command ends its container and runs on until the container is removed, which the manager
	// does once it has marked it ended.
	name := Name(1000, testCourse)
	m.docker.write("exec.sh", `echo 3 > "$dir/exit-`+name+`"`+"\n"+`while [ ! -f "$dir/gone-`+name+`" ]; do sleep 0.02; done`+"\n")
	if _, err := m.Exec(context.Background(), testCourse, testKit, t.TempDir(), ".", []string{"go", "vet"}, time.Minute); err == nil ||
		err.Error() != "the course's container stopped while the command ran" {
		t.Errorf("a container that ended: %v", err)
	}

	// Started again by the learner, it does not answer in time.
	m.code.down.Store(true)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, err := m.Exec(ctx, testCourse, testKit, t.TempDir(), ".", []string{"go", "vet"}, time.Minute); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a call that ended while the container starts: %v", err)
	}

	m.quit()
	if _, err := m.Exec(context.Background(), testCourse, testKit, t.TempDir(), ".", []string{"go", "vet"}, time.Minute); !errors.Is(err, ErrStopping) {
		t.Errorf("once gradus stops: %v", err)
	}
}

func TestACommandIsCheckedBeforeItRuns(t *testing.T) {
	m := manager(t, time.Minute)
	for _, c := range []struct {
		id, dir string
		argv    []string
		limit   time.Duration
	}{
		{"../x", ".", []string{"go"}, time.Minute},
		{testCourse, ".", nil, time.Minute},
		{testCourse, ".", []string{"go"}, 0},
		{testCourse, "../x", []string{"go"}, time.Minute},
		{testCourse, "/etc", []string{"go"}, time.Minute},
	} {
		if _, err := m.Exec(context.Background(), c.id, testKit, t.TempDir(), c.dir, c.argv, c.limit); err == nil {
			t.Errorf("Exec took %+v", c)
		}
	}
	if slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "run ") }) {
		t.Errorf("a container started: %q", m.docker.lines("calls"))
	}
}

func TestTheTailOfTheOutput(t *testing.T) {
	var out tail
	_, _ = out.Write([]byte("a"))
	_, _ = out.Write([]byte(strings.Repeat("b", OutputLimit-1)))
	if out.truncated || len(out.buf) != OutputLimit {
		t.Errorf("all of an output of the size: %d, %v", len(out.buf), out.truncated)
	}
	_, _ = out.Write([]byte("c"))
	if !out.truncated || len(out.buf) != OutputLimit || out.buf[0] != 'b' || out.buf[OutputLimit-1] != 'c' {
		t.Errorf("one byte past it: %d, %v", len(out.buf), out.truncated)
	}
	var large tail
	_, _ = large.Write([]byte("d" + strings.Repeat("e", OutputLimit)))
	if !large.truncated || len(large.buf) != OutputLimit || large.buf[0] != 'e' {
		t.Errorf("a write larger than the limit: %d, %v", len(large.buf), large.truncated)
	}
	var exact tail
	_, _ = exact.Write([]byte(strings.Repeat("f", OutputLimit)))
	if exact.truncated {
		t.Error("a write of the limit alone is truncated")
	}
	if seconds(1500*time.Millisecond) != "1.5s" || seconds(2*time.Minute) != "120s" {
		t.Errorf("seconds: %s, %s", seconds(1500*time.Millisecond), seconds(2*time.Minute))
	}
}

// TestACommandDoesNotStartACrashedContainerAgain: a container that crashed stays so for a command of
// the model, with its state and its log for the learner, who starts it again: the command is
// refused, saying so, and no container is started.
func TestACommandDoesNotStartACrashedContainerAgain(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := t.TempDir()
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.docker.write("exit-"+Name(1000, testCourse), "3\n")
	m.until(t, Crashed)

	_, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "vet"}, time.Minute)
	if notReady := new(NotReadyError); !errors.As(err, &notReady) || notReady.State.State != Crashed ||
		!strings.Contains(err.Error(), "the container's start ended with 3") || !strings.Contains(err.Error(), "the learner starts it again, not a command") {
		t.Errorf("a command on a container that crashed: %v", err)
	}
	runs := 0
	for _, call := range m.docker.lines("calls") {
		if strings.HasPrefix(call, "run ") {
			runs++
		}
		if strings.HasPrefix(call, "exec ") {
			t.Errorf("a command ran: %q", call)
		}
	}
	if runs != 1 {
		t.Errorf("docker run ran %d times, want once", runs)
	}
	if state := m.State(context.Background(), testCourse, testKit); state.State != Crashed || state.ExitCode == nil || *state.ExitCode != 3 {
		t.Errorf("the crash is not the learner's to see any more: %+v", state)
	}
}

// TestADockerExecThatDidNotRunTheCommand: a docker exec that never ran the command — the daemon
// refusing, the folder missing, the program missing, timeout or the shell unable to start it — is
// an error, not a run of the solution; a command that failed is a run.
func TestADockerExecThatDidNotRunTheCommand(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := t.TempDir()
	for _, script := range []string{
		"echo 'Error response from daemon: container 0123abcd is not running' >&2\nexit 1\n",
		"echo 'OCI runtime exec failed: exec failed: unable to start container process: chdir to cwd (\"/workspace/x\") set in config.json failed: no such file or directory: unknown'\nexit 126\n",
		"echo \"timeout: failed to run command 'go': No such file or directory\" >&2\nexit 127\n",
		"echo 'sh: 1: exec: go: Permission denied' >&2\nexit 126\n",
		"exit 125\n",
	} {
		m.docker.write("exec.sh", script)
		res, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "test", "."}, time.Minute)
		if err == nil || !strings.HasPrefix(err.Error(), "docker exec did not run the command, ") {
			t.Errorf("%q: %+v, %v", script, res, err)
		}
	}
	for _, code := range []int{1, 2} {
		m.docker.write("exec.sh", "echo 'FAIL\tlesson\t0.01s'\nexit "+strconv.Itoa(code)+"\n")
		if res, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "test", "."}, time.Minute); err != nil || res.Code != code {
			t.Errorf("go test that failed with %d: %+v, %v", code, res, err)
		}
	}
}

// TestACommandWaitingForItsContainerWhenGradusStops: a command that waits for the container it
// started, whose code-server does not answer yet, is ErrStopping once gradus stops that container,
// at once, not when its call ends: a container stopped on purpose keeps the state it had.
func TestACommandWaitingForItsContainerWhenGradusStops(t *testing.T) {
	m := manager(t, time.Minute)
	m.code.down.Store(true)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := m.Exec(ctx, testCourse, testKit, t.TempDir(), ".", []string{"go", "vet"}, time.Minute)
		done <- err
	}()
	// The command's start has made the container: the command waits for it to run.
	m.until(t, Starting)
	m.quit()
	if err := <-done; !errors.Is(err, ErrStopping) {
		t.Errorf("a command waiting for its container when gradus stops: %v", err)
	}
	// Its docker run, cancelled with gradus's context, is no crash.
	waiting, stopWaiting := context.WithTimeout(context.Background(), 10*time.Second)
	defer stopWaiting()
	if err := m.Wait(waiting); err != nil {
		t.Fatal(err)
	}
	if state := m.State(context.Background(), testCourse, testKit); state.State == Crashed {
		t.Errorf("the container gradus stopped crashed: %+v", state)
	}
}

// TestACommandWhileGradusStops: a command whose container gradus stops while it runs is
// ErrStopping, which gradus's API answers 503.
func TestACommandWhileGradusStops(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := t.TempDir()
	m.docker.write("exec.sh", "sleep 1\n")
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	time.AfterFunc(200*time.Millisecond, m.quit)
	if _, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"go", "vet"}, time.Minute); !errors.Is(err, ErrStopping) {
		t.Errorf("a command while gradus stops: %v", err)
	}
}
