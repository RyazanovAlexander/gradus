// Package docker is gradus's thin wrapper of the learner's own `docker` program (DECISIONS.md,
// entry 35): it finds the program, asks whether its daemon answers and whether the learner may
// reach it, and runs its commands. It speaks to Docker through the CLI alone, as the learner does,
// so that gradus takes no client of Docker's API as a dependency. The CLI runs in the learner's
// environment as it is — DOCKER_HOST, the configuration under ~/.docker —, which Docker reads
// itself and gradus never does.
package docker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Status is what a probe of Docker found.
type Status string

const (
	// NoDocker is a machine with no docker program, or one whose daemon does not answer.
	NoDocker Status = "no-docker"
	// NoAccess is a daemon the learner may not reach: their user is not in Docker's group.
	NoAccess Status = "no-access"
	// OK is a daemon that answered.
	OK Status = "ok"
)

// Timeout is how long a question to the daemon waits — a probe, or a look for an image —: one that
// has not answered by then does not answer. A variable, so that a test need not wait as long.
var Timeout = 10 * time.Second

// StopDelay is how long a command that was cancelled has to end, once it was interrupted, before
// its whole group is killed: `docker build` cancels its build on the daemon when it is interrupted.
// It is shorter than the five seconds gradus waits for its work when it stops — the server's stop,
// and the wait of a gradus whose server failed —, so that a build is killed before gradus exits,
// not left running after it; their tests hold that.
const StopDelay = 3 * time.Second

// stopDelay is StopDelay, a variable so that a test need not wait as long.
var stopDelay = StopDelay

// waitDelay is how long exec waits, after the cancel, for the command and its output, before it
// kills docker itself and closes its pipes: past stopDelay, by which the group is killed.
const waitDelay = StopDelay + time.Second

// ErrNotFound is a machine with no docker program in PATH.
var ErrNotFound = errors.New("there is no docker program in PATH")

// CLI is the learner's docker program.
type CLI struct {
	// Binary is the program; empty, it is looked for as docker in PATH at each use, so that a docker
	// installed while gradus runs is found.
	Binary string
	// Environ gives the environment the program runs in; nil is gradus's own, as it is.
	Environ func() []string
}

// Error is a command of docker that failed: its arguments, its exit code and the end of what it
// said on stderr.
type Error struct {
	Args     []string
	ExitCode int
	Stderr   string
}

func (e *Error) Error() string {
	text := fmt.Sprintf("docker %s exited with %d", strings.Join(e.Args, " "), e.ExitCode)
	if e.Stderr != "" {
		text += ": " + e.Stderr
	}
	return text
}

// path is the program to run.
func (c CLI) path() (string, error) {
	if c.Binary != "" {
		return c.Binary, nil
	}
	path, err := exec.LookPath("docker")
	if err != nil {
		return "", ErrNotFound
	}
	return path, nil
}

// Command is the command `docker args…` in the environment of the CLI. Once ctx ends it is
// interrupted, as Ctrl+C would — docker in a group of processes of its own, so that the plugin it
// runs a build with is interrupted too —, and killed if it has not ended in a few seconds. env is
// added to the environment.
func (c CLI) Command(ctx context.Context, env []string, args ...string) (*exec.Cmd, error) {
	path, err := c.path()
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, path, args...)
	environ := os.Environ
	if c.Environ != nil {
		environ = c.Environ
	}
	cmd.Env = append(environ(), env...)
	cmd.WaitDelay = waitDelay
	interruptGroup(cmd)
	return cmd, nil
}

// Run runs `docker args…` and gives what it wrote on stdout; a command that failed is an *Error.
func (c CLI) Run(ctx context.Context, args ...string) ([]byte, error) {
	cmd, err := c.Command(ctx, nil, args...)
	if err != nil {
		return nil, err
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if exit := new(exec.ExitError); errors.As(err, &exit) {
			return nil, &Error{Args: args, ExitCode: exit.ExitCode(), Stderr: strings.TrimSpace(stderr.String())}
		}
		return nil, fmt.Errorf("docker %s: %w", strings.Join(args, " "), err)
	}
	return stdout.Bytes(), nil
}

// Probe is what a probe of Docker found, and, if it is not OK, what docker said.
type Probe struct {
	Status Status
	Detail string
}

// Probe asks the daemon its version. No docker program, a daemon that does not answer in Timeout,
// or one that answers with an error — what docker said is the detail — is NoDocker; one that
// refuses the learner's user, whose socket says "permission denied", NoAccess. A probe whose ctx
// ends first says so, not that the daemon did not answer.
func (c CLI) Probe(ctx context.Context) Probe {
	asked, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	_, err := c.Run(asked, "version", "--format", "{{.Server.Version}}")
	switch failed := new(Error); {
	case err == nil:
		return Probe{Status: OK}
	case ctx.Err() != nil:
		return Probe{Status: NoDocker, Detail: "the probe of Docker was stopped: " + ctx.Err().Error()}
	case errors.Is(asked.Err(), context.DeadlineExceeded):
		return Probe{Status: NoDocker, Detail: fmt.Sprintf("the daemon did not answer in %v", Timeout)}
	case errors.As(err, &failed) && strings.Contains(strings.ToLower(failed.Stderr), "permission denied"):
		return Probe{Status: NoAccess, Detail: failed.Stderr}
	case errors.As(err, &failed) && failed.Stderr != "":
		return Probe{Status: NoDocker, Detail: failed.Stderr}
	default:
		return Probe{Status: NoDocker, Detail: err.Error()}
	}
}

// ImageExists says whether the daemon holds the image ref; a daemon that has not answered in
// Timeout is an error.
func (c CLI) ImageExists(ctx context.Context, ref string) (bool, error) {
	asked, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	_, err := c.Run(asked, "image", "inspect", "--format", "{{.Id}}", ref)
	switch failed := new(Error); {
	case err == nil:
		return true, nil
	case ctx.Err() == nil && errors.Is(asked.Err(), context.DeadlineExceeded):
		return false, fmt.Errorf("the daemon did not answer in %v whether it holds %s", Timeout, ref)
	case errors.As(err, &failed) && strings.Contains(strings.ToLower(failed.Stderr), "no such image"):
		return false, nil
	default:
		return false, err
	}
}
