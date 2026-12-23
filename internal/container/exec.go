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

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The model's commands (entries 35 and 41): `run` runs in the course's container, by `docker exec`,
// which is their boundary — no network, no capability, no new privileges, a read-only root, only
// workspace/, /tmp and the paths the kit names writable, nothing of the learner's home or
// environment. A command runs as the learner's uid, in the container's own environment, the
// image's; gradus adds nothing to it. Its limit of time and the mode of its files are held as the
// image allows (entry 41, "The limit of time and the mode of files are held as the image allows"):
// gradus asks the container, at its first command, for `timeout` and `sh`. With both, the limit is
// enforced inside, by `timeout -s KILL`, since a docker exec ended on the machine leaves its
// command running in the container: timeout kills its group, the command and what it started, and
// Docker's init reaps what is left of it — a process that leaves the group outlives the limit,
// inside the container, until the container stops —; and the command runs with umask 022, since
// docker exec starts it with 0000, and the files it writes in workspace/ are the learner's to open.
// Without them, the command runs as it is, with Docker's umask, in a course's folder no other user
// reaches, and gradus holds its limit from outside: once it has passed, the course's container is
// stopped, the command with it, and the next start starts it anew.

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
// started now: Docker missing or refusing, or one gradus runs no container on, the image not built, building
// or failed, or the container crashed, or not started with no limits. State is the course's state.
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
	case image.Unsupported:
		why = e.State.Error
	case NoLimits:
		why = e.State.Error + "; the learner has Docker asked again, not a command"
	case image.Built:
		why = "the course's container stopped before the command ran"
	case NoKit:
		why = "the course has no kit gradus may run, and so it has no container"
	default:
		why = "the course's container is " + e.State.State
	}
	return why + ", so no command runs: the lesson's page shows the learner what to do, and until then a solution is judged by reading it"
}

// Exec runs a command of the model, its program first, in the folder dir of the course's
// workspace — relative to it, with slashes —, in the course's container, for at most limit, and
// gives how it ended. A container that is not there is started from the image of kit, the course's,
// on folder, the course's workspace/, as a page starts it, and waited for until it runs; with no
// image to start it from, or one that crashed — which a command does not start again: the learner does, but
// for one refused while another gradus had the course (Config.Take) —, the command is refused with
// a *NotReadyError; and with ErrAnotherVersion where the kit is no longer the one the learner confirmed. A docker exec that never ran the command is an error, not a Result (notRun).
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
	if state, crashed := m.crashed(id, kit); crashed {
		return Result{}, &NotReadyError{State: state}
	}
	b, err := m.started(ctx, id, kit, folder)
	if err != nil {
		return Result{}, err
	}
	res, err := m.exec(ctx, id, b, dir, argv, limit)
	if ctx.Err() == nil && !m.stopping() && !m.stillRuns(id, b) && m.deletedKit(kit) {
		// The container was taken from the command with its kit (RemoveKit): how docker says so is no news.
		return Result{}, ErrAnotherVersion
	}
	return res, err
}

// started starts the course's container unless it starts or runs, waits until it runs, and gives
// it; a container that cannot run is a *NotReadyError.
func (m *Manager) started(ctx context.Context, id string, kit kits.Kit, folder string) (*box, error) {
	// Watched before the start, so that no change after it is missed.
	changed, unwatch := m.Watch(id)
	defer unwatch()
	state, err := m.Start(ctx, id, kit, folder)
	for {
		if err != nil {
			return nil, err
		}
		// A container gradus stops keeps the state it had, starting too: no later change would tell
		// the command that it will never run.
		if m.stopping() {
			return nil, ErrStopping
		}
		switch state.State {
		case Running:
			// The one that runs now, of the kit: one stopped since is waited for as a change.
			if b := m.runningBox(id, kit); b != nil {
				return b, nil
			}
		case Starting:
		default:
			// The container started for the command may have been stopped for one of a version confirmed
			// meanwhile.
			if m.replaced(kit) {
				return nil, ErrAnotherVersion
			}
			return nil, &NotReadyError{State: state}
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		state = m.State(ctx, id, kit)
	}
}

// runningBox is the course's container of that very version of the kit if it runs, and is neither
// stopped nor ended; nil otherwise.
func (m *Manager) runningBox(id string, kit kits.Kit) *box {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.courses[id]
	if !ok || c.box == nil || !c.box.kit.Is(kit) || c.box.state.State != Running || c.box.ended || c.box.stopping {
		return nil
	}
	return c.box
}

// exec runs the command in the running container b by docker exec, as the learner's uid, in the
// folder dir of /workspace: where the container has timeout and sh, with umask 022 and its limit
// enforced inside by timeout; where it has not, as it is, and once its limit has passed — or the
// command is given up before it ends by itself — the course's container is stopped, the command
// with it, since nothing inside would end it.
func (m *Manager) exec(ctx context.Context, id string, b *box, dir string, argv []string, limit time.Duration) (Result, error) {
	inside, err := m.toolsOf(ctx, b)
	if err != nil {
		return Result{}, err
	}
	args := []string{
		"exec",
		"--user", strconv.Itoa(m.uid) + ":" + strconv.Itoa(m.gid),
		"--workdir", path.Join(workspace, dir),
		b.name,
	}
	bound := limit
	if inside {
		args = append(args, "timeout", "-s", "KILL", seconds(limit), "sh", "-c", umask, "sh")
		bound += execGrace
	}
	running, cancel := context.WithTimeout(ctx, bound)
	defer cancel()
	cmd, err := m.cli.Command(running, nil, append(args, argv...)...)
	if err != nil {
		return Result{}, err
	}
	out := &tail{}
	cmd.Stdout, cmd.Stderr = out, out
	began := time.Now()
	err = cmd.Run()
	took := time.Since(began)
	// Interrupted, not ended by itself: its context ended while it ran, and docker was stopped.
	interrupted := err != nil && running.Err() != nil
	if !inside && interrupted {
		// Nothing inside the container ends the command: the container goes, the command with it.
		m.halt(id, b)
	}
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	res := Result{Output: string(bytes.ToValidUTF8(out.buf, []byte("�"))), Truncated: out.truncated}
	if !inside && interrupted {
		res.Code, res.TimedOut = killed, true
		return res, nil
	}
	if !m.stillRuns(id, b) {
		if m.stopping() {
			return Result{}, ErrStopping
		}
		return Result{}, errors.New("the course's container stopped while the command ran")
	}
	var exit *exec.ExitError
	switch {
	case interrupted:
		res.Code, res.TimedOut = killed, true
	case errors.As(err, &exit):
		res.Code = exit.ExitCode()
		res.TimedOut = inside && res.Code == killed && took >= limit
		if notRun(res.Code, res.Output) {
			return Result{}, &notRunError{Result: res}
		}
	case err != nil:
		return Result{}, err
	}
	return res, nil
}

// tools is what a container has for a command's limit and mode: not asked yet, timeout and sh both,
// or not both.
type tools int

const (
	toolsUnknown tools = iota
	toolsInside
	toolsNone
)

// toolsScript finds timeout, run by sh: it exits 0 where the container has both, and 1 or 127, as
// shells say a command is not found, saying nothing, where it has sh alone.
const toolsScript = `command -v timeout >/dev/null 2>&1`

// toolsOf says whether the container b has timeout and sh, asking it at its first command, in
// /workspace, which the learner's uid enters, and keeping the answer for the container's life. It has
// not both where sh is not found — the runtime says the executable is not found — or where sh says,
// silent, that timeout is not; any other failure — the daemon not answering or refusing, docker
// interrupted — is an error, and the container is asked again by the next command.
func (m *Manager) toolsOf(ctx context.Context, b *box) (bool, error) {
	m.mu.Lock()
	known := b.tools
	m.mu.Unlock()
	if known != toolsUnknown {
		return known == toolsInside, nil
	}
	asked, cancel := context.WithTimeout(ctx, docker.Timeout)
	defer cancel()
	cmd, err := m.cli.Command(asked, nil,
		"exec", "--user", strconv.Itoa(m.uid)+":"+strconv.Itoa(m.gid), "--workdir", workspace, b.name,
		"sh", "-c", toolsScript)
	if err != nil {
		return false, err
	}
	out, err := cmd.CombinedOutput()
	said := strings.TrimSpace(string(out))
	var exit *exec.ExitError
	found := toolsInside
	switch {
	case ctx.Err() != nil:
		return false, ctx.Err()
	case asked.Err() != nil:
		return false, fmt.Errorf("the daemon did not answer docker exec in %v", docker.Timeout)
	case err == nil:
	case errors.As(err, &exit) && strings.Contains(said, "executable file not found"):
		found = toolsNone
	case errors.As(err, &exit) && said == "" && (exit.ExitCode() == 1 || exit.ExitCode() == 127):
		found = toolsNone
	case errors.As(err, &exit):
		return false, fmt.Errorf("docker exec did not ask the container for its tools, %d: %s", exit.ExitCode(), said)
	default:
		return false, err
	}
	m.mu.Lock()
	b.tools = found
	m.mu.Unlock()
	return found == toolsInside, nil
}

// halt stops the container b, whose command has passed its limit, or was given up, with nothing
// inside it to end the command: the next start, by the lesson's page or a command, starts it anew.
// One that is no longer the course's, stopped or replaced meanwhile, is left as it is.
func (m *Manager) halt(id string, b *box) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.courses[id]
	if m.ending() || !ok || c.box != b || b.ended || b.stopping {
		return
	}
	m.retire(c)
}

// notRunError is a docker exec that never ran the command, with its code and what it said.
type notRunError struct {
	Result
}

func (e *notRunError) Error() string {
	return fmt.Sprintf("docker exec did not run the command, %d: %s", e.Code, strings.TrimSpace(e.Output))
}

// byDaemon says whether Docker's daemon refused, or docker did not reach it: nothing of the command, or
// of the image, was tried. A command may exit with 125 itself, as timeout does; Docker's own 125 comes
// with Docker's words.
func (e *notRunError) byDaemon() bool {
	if e.Code == 125 {
		return strings.HasPrefix(e.Output, "Error response from daemon") || strings.HasPrefix(e.Output, "docker: ")
	}
	return e.Code != 126 && e.Code != 127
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

// crashed is the state of the course's container of the kit if it crashed, or was not started for what
// Docker here is, and true: one of another kit, or of another version of it, is no more the course's.
func (m *Manager) crashed(id string, kit kits.Kit) (image.State, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.courses[id]; ok && c.box != nil && c.box.kit.Is(kit) && over(c.box.state.State) && !c.box.refused {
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

// stillRuns says whether the container b is still the course's, and neither stopped nor ended.
func (m *Manager) stillRuns(id string, b *box) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.courses[id]
	return ok && c.box == b && !b.ended && !b.stopping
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
