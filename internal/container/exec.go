package container

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The model's commands (entry 35): `run` runs in the course's container, by `docker exec`, which is
// their boundary — no network, no capability, no new privileges, a read-only root, only workspace/,
// the cache and its own temporary folders writable, nothing of the learner's home or environment.
// A command runs as the learner's uid, with umask 022 — docker exec starts it with 0000, and the
// files it writes in workspace/ are the learner's to open —, in the container's own environment,
// the image's, which points Go's caches at the volume and downloads nothing; gradus adds nothing to
// it. Its limit of time is enforced inside, by `timeout -s KILL`: a docker exec ended on the
// machine leaves its command running in the container. timeout kills its group, the command and
// what it started; Docker's init reaps what is left of it. A process that leaves the group outlives
// the limit, inside the container, until the container stops.

// OutputLimit is how much of the end of a command's output a Result keeps.
const OutputLimit = 16 << 10

// killed is the code of a command killed by SIGKILL, as a shell gives it: timeout, at the limit,
// kills its own group, itself with the command.
const killed = 128 + 9

// execGrace is how long a docker exec is given past the command's limit, which timeout enforces
// inside the container, before gradus interrupts it: a daemon that has not answered by then does
// not answer. A variable, so that a test need not wait as long.
var execGrace = 10 * time.Second

// umask is the shell that starts the command with umask 022, its arguments after its own name.
const umask = `umask 022 && exec "$@"`

// Result is how a command of the model ended in the course's container: the code it exited with,
// the end of what it wrote to its output and its errors, together, whether that end is all of it,
// and whether it was killed at its limit. In JSON it is what gradus's own API gives gradus mcp.
type Result struct {
	Code      int    `json:"code"`
	Output    string `json:"output"`
	Truncated bool   `json:"truncated"`
	TimedOut  bool   `json:"timedOut"`
}

// NotReadyError is a command refused because the course's container does not run and cannot be
// started now: Docker missing or refusing, the image not built, building or failed, or the
// container crashed. State is the course's state.
type NotReadyError struct {
	State image.State
}

func (e *NotReadyError) Error() string {
	var why string
	switch e.State.State {
	case image.NoDocker:
		why = "Docker is not installed here, or its daemon does not answer"
	case image.NoAccess:
		why = "the learner's user may not reach Docker's daemon"
	case image.NotBuilt:
		why = "the course's environment is not built yet"
	case image.Building:
		why = "the course's environment is being built"
	case image.Failed:
		why = "the build of the course's environment failed"
	case Crashed:
		why = "the course's container crashed"
		if e.State.Error != "" {
			why += " (" + e.State.Error + ")"
		}
		why += ", and the learner starts it again, not a command"
	case image.Built:
		why = "the course's container stopped before the command ran"
	case NoKit:
		why = "the course's goal names no kit this gradus has, and so it has no container"
	default:
		why = "the course's container is " + e.State.State
	}
	return why + ", so no command runs: the lesson's page shows the learner what to do, and until then a solution is judged by reading it"
}

// Exec runs a command of the model, its program first, in the folder dir of the course's
// workspace — relative to it, with slashes —, in the course's container, for at most limit, and
// gives how it ended. A container that is not there is started from the image of kit, the course's,
// on folder, the course's workspace/, as a page starts it, and waited for until it runs; with no image to start it from, or one that
// crashed — which a command does not start again: the learner does —, the command is refused with
// a *NotReadyError. A docker exec that never ran the command is an error, not a Result (notRun).
// The command holds the container as an open page does: it is not stopped while the command runs,
// and once nothing holds it, it stops after its grace, as a container whose last page went. Once
// gradus stops, Exec is ErrStopping.
func (m *Manager) Exec(ctx context.Context, id string, kit kits.Kit, folder, dir string, argv []string, limit time.Duration) (Result, error) {
	switch {
	case !courseID.MatchString(id):
		return Result{}, fmt.Errorf("%q is not the id of a course", id)
	case len(argv) == 0:
		return Result{}, errors.New("there is no command")
	case limit <= 0:
		return Result{}, errors.New("the command has no limit of time")
	case !filepath.IsLocal(filepath.FromSlash(dir)):
		return Result{}, fmt.Errorf("%q is no folder inside the workspace, counted from it", dir)
	}
	release := m.Hold(id)
	defer release()
	// One that crashed stays so: its state and the tail of its log are the learner's to read, and
	// the learner starts it again from the lesson's page.
	if state, crashed := m.crashed(id); crashed {
		return Result{}, &NotReadyError{State: state}
	}
	name, err := m.started(ctx, id, kit, folder)
	if err != nil {
		return Result{}, err
	}
	return m.exec(ctx, id, name, dir, argv, limit)
}

// started starts the course's container unless it starts or runs, waits until it runs, and gives
// its name; a container that cannot run is a *NotReadyError.
func (m *Manager) started(ctx context.Context, id string, kit kits.Kit, folder string) (string, error) {
	// Watched before the start, so that no change after it is missed.
	changed, unwatch := m.Watch(id)
	defer unwatch()
	state, err := m.Start(ctx, id, kit, folder)
	for {
		if err != nil {
			return "", err
		}
		// A container gradus stops keeps the state it had, starting too: no later change would tell
		// the command that it will never run.
		if m.stopping() {
			return "", ErrStopping
		}
		switch state.State {
		case Running:
			return Name(m.uid, id), nil
		case Starting:
		default:
			return "", &NotReadyError{State: state}
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		state = m.State(ctx, id, kit)
	}
}

// exec runs the command in the running container of the name by docker exec, as the learner's uid,
// in the folder dir of /workspace, with umask 022 and its limit enforced inside by timeout.
func (m *Manager) exec(ctx context.Context, id, name, dir string, argv []string, limit time.Duration) (Result, error) {
	args := append([]string{
		"exec",
		"--user", strconv.Itoa(m.uid) + ":" + strconv.Itoa(m.gid),
		"--workdir", path.Join(workspace, dir),
		name,
		"timeout", "-s", "KILL", seconds(limit),
		"sh", "-c", umask, "sh",
	}, argv...)
	running, cancel := context.WithTimeout(ctx, limit+execGrace)
	defer cancel()
	cmd, err := m.cli.Command(running, nil, args...)
	if err != nil {
		return Result{}, err
	}
	out := &tail{}
	cmd.Stdout, cmd.Stderr = out, out
	began := time.Now()
	err = cmd.Run()
	took := time.Since(began)
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	if !m.stillRuns(id, name) {
		if m.stopping() {
			return Result{}, ErrStopping
		}
		return Result{}, errors.New("the course's container stopped while the command ran")
	}
	res := Result{Output: string(bytes.ToValidUTF8(out.buf, []byte("�"))), Truncated: out.truncated}
	var exit *exec.ExitError
	switch {
	case errors.Is(running.Err(), context.DeadlineExceeded):
		res.Code, res.TimedOut = killed, true
	case errors.As(err, &exit):
		res.Code = exit.ExitCode()
		res.TimedOut = res.Code == killed && took >= limit
		if notRun(res.Code, res.Output) {
			return Result{}, fmt.Errorf("docker exec did not run the command, %d: %s", res.Code, strings.TrimSpace(res.Output))
		}
	case err != nil:
		return Result{}, err
	}
	return res, nil
}

// notRun says whether a docker exec that exited with code, having said output, never ran the
// command: Docker's own codes — 125, the daemon refused, 126, it could not be invoked, 127, it was
// not found —, which timeout and the shell give as well when they cannot start it, and what the
// daemon and the runtime say when they refuse — a container that is not running, a folder that is
// not there. go test, failed, exits with 1 or 2, and go run with 1.
func notRun(code int, output string) bool {
	return code == 125 || code == 126 || code == 127 ||
		strings.HasPrefix(output, "Error response from daemon") || strings.Contains(output, "OCI runtime exec failed")
}

// crashed is the state of the course's container if it crashed, and true.
func (m *Manager) crashed(id string) (image.State, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.courses[id]; ok && c.box != nil && c.box.state.State == Crashed {
		return c.box.state, true
	}
	return image.State{}, false
}

// stopping says whether gradus stops, as ending does.
func (m *Manager) stopping() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ending()
}

// stillRuns says whether the course's container of the name still starts or runs: neither stopped nor
// ended.
func (m *Manager) stillRuns(id, name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.courses[id]
	return ok && c.box != nil && c.box.name == name && !c.box.ended && !c.box.stopping
}

// seconds is a limit as timeout takes it, in seconds, a fraction among them.
func seconds(limit time.Duration) string {
	return strconv.FormatFloat(limit.Seconds(), 'f', -1, 64) + "s"
}

// tail keeps the last OutputLimit bytes written to it. It is written by one goroutine at a time:
// os/exec gives the output and the errors one pipe when both are the same writer.
type tail struct {
	buf       []byte
	truncated bool
}

func (t *tail) Write(p []byte) (int, error) {
	n := len(p)
	if len(p) >= OutputLimit {
		t.truncated = t.truncated || len(t.buf) > 0 || len(p) > OutputLimit
		t.buf = append(t.buf[:0], p[len(p)-OutputLimit:]...)
		return n, nil
	}
	if over := len(t.buf) + len(p) - OutputLimit; over > 0 {
		t.truncated = true
		t.buf = append(t.buf[:0], t.buf[over:]...)
	}
	t.buf = append(t.buf, p...)
	return n, nil
}
