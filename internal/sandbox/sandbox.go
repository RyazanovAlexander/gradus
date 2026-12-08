// Package sandbox runs a command of the model in a sandbox of the OS (DECISIONS.md, entry 31): in a
// process of its own that is restricted before the command starts, for the command and whatever it
// starts — the code the model and the learner wrote, which `go test` compiles and runs.
//
// What the command may reach is the Spec's: it writes only in the folders of Write and in
// /dev/null; it reads only those, the folders of Read and what a program needs to start — the
// system's libraries and /etc —, not the learner's home and not /proc; it creates no socket of any
// family, so it reaches no network and no socket file; it signals no process outside the sandbox;
// its environment is the Spec's alone.
//
// On Linux it is Landlock, at ABI 6 at least, with a seccomp filter; on macOS, sandbox-exec with a
// profile of the same shape. Either way the command is started by gradus's own program as a helper,
// `gradus sandbox` (Main), which leads a group of processes of its own: it sets the sandbox, starts
// the command in it and watches, so that the command and all it started are killed at its limit,
// when the call ends, and when gradus itself is gone. On Linux the command cannot leave the group.
// Where there is no such sandbox — another OS, an older kernel, a container that refuses Landlock
// or seccomp — Run refuses with ErrNone, and the command never runs.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"time"
)

// Command is the subcommand of gradus that is the helper on Linux: `gradus sandbox`, which restricts
// itself and becomes the command. gradus alone runs it.
const Command = "sandbox"

// ErrNone is a sandbox there is not here: the command is not run.
var ErrNone = errors.New("there is no sandbox of the OS here, so no command runs")

// Spec is a command to run and what it may reach. Every path is absolute.
type Spec struct {
	// Self is gradus's own program, which holds the helper on Linux.
	Self string
	// Dir is the folder the command runs in, inside one of Write.
	Dir string
	// Write are the folders the command writes and reads in, with what they hold.
	Write []string
	// Read are the folders it reads and runs programs from besides the system's: the toolchain.
	Read []string
	// Env is the command's whole environment.
	Env []string
	// Argv is the command, its program by an absolute path.
	Argv []string
	// Limit is how long it runs at most; then it is killed, with all it started.
	Limit time.Duration
}

// Result is how a command ended: the code it exited with — 128 and the signal's number, for one
// killed by a signal —, the end of what it wrote to its output and its errors, together, whether
// that end is all of it, and whether it was killed at its limit.
type Result struct {
	Code      int
	Output    []byte
	Truncated bool
	TimedOut  bool
}

// OutputLimit is how much of the end of a command's output Result keeps.
const OutputLimit = 16 << 10

// Run runs the command in the sandbox and waits for it, until its limit or the end of ctx. It
// fails with ErrNone, without starting anything, where there is no sandbox.
func Run(ctx context.Context, spec Spec) (Result, error) {
	if err := Available(); err != nil {
		return Result{}, err
	}
	spec, err := resolve(spec)
	if err != nil {
		return Result{}, err
	}
	return run(ctx, spec)
}

// resolve checks a spec and gives its paths with their links followed: the sandbox names real
// folders, and a folder named through a link would be another one.
func resolve(spec Spec) (Spec, error) {
	switch {
	case len(spec.Argv) == 0:
		return Spec{}, errors.New("there is no command")
	case !filepath.IsAbs(spec.Argv[0]):
		return Spec{}, fmt.Errorf("the program %q is not named by an absolute path", spec.Argv[0])
	case spec.Limit <= 0:
		return Spec{}, errors.New("the command has no limit of time")
	case len(spec.Write) == 0:
		return Spec{}, errors.New("the command has no folder to work in")
	}
	real := func(path string) (string, error) {
		if !filepath.IsAbs(path) {
			return "", fmt.Errorf("the folder %q is not absolute", path)
		}
		return filepath.EvalSymlinks(path)
	}
	var err error
	out := spec
	out.Write, out.Read = make([]string, len(spec.Write)), make([]string, len(spec.Read))
	for i, path := range spec.Write {
		if out.Write[i], err = real(path); err != nil {
			return Spec{}, err
		}
	}
	for i, path := range spec.Read {
		if out.Read[i], err = real(path); err != nil {
			return Spec{}, err
		}
	}
	if out.Dir, err = real(spec.Dir); err != nil {
		return Spec{}, err
	}
	if !slices.ContainsFunc(out.Write, func(root string) bool { return within(root, out.Dir) }) {
		return Spec{}, fmt.Errorf("the folder %q is in none the command writes in", spec.Dir)
	}
	return out, nil
}

// within says whether path is root or lies inside it.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(rel)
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
