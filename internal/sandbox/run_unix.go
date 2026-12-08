//go:build linux || darwin

package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// waitDelay is how long Wait waits for the output after the command is killed or has ended: a
// process it left behind may hold the pipe.
const waitDelay = time.Second

// The helper's arguments: a folder it writes in, a folder it reads, and where the command begins.
const (
	writeArg = "-write"
	readArg  = "-read"
	argvArg  = "--"
)

// reportFD is the helper's descriptor that says why the command did not start: a pipe, which the
// helper closes unwritten once the command has started.
const reportFD = 3

// What the helper reports: that the sandbox could not be set, or that the command did not start.
const (
	reportNone  = "none"
	reportStart = "start"
)

// helperFailed is the helper's code when it reports.
const helperFailed = 127

// parentPoll is how often the helper looks whether gradus is still there.
const parentPoll = 200 * time.Millisecond

// run starts the helper, `gradus sandbox`, in a group of processes of its own, and waits for the
// command it starts in the sandbox. At the command's limit, or once ctx ends, the whole group is
// killed; so is what the command left in it when it ends. Were gradus itself to end first, the
// helper kills the group (Main).
func run(ctx context.Context, spec Spec) (Result, error) {
	if spec.Self == "" {
		return Result{}, errors.New("gradus's own program, which sets the sandbox, is not known")
	}
	ctx, cancel := context.WithTimeout(ctx, spec.Limit)
	defer cancel()
	args := []string{Command}
	for _, path := range spec.Write {
		args = append(args, writeArg, path)
	}
	for _, path := range spec.Read {
		args = append(args, readArg, path)
	}
	args = append(append(args, argvArg), spec.Argv...)
	report, writer, err := os.Pipe()
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = report.Close() }()
	out := &tail{}
	cmd := exec.CommandContext(ctx, spec.Self, args...)
	cmd.Dir = spec.Dir
	// Nothing of gradus's environment, even with none given: os/exec would pass it all for nil.
	cmd.Env = append([]string{}, spec.Env...)
	cmd.Stdout, cmd.Stderr = out, out
	cmd.ExtraFiles = []*os.File{writer}
	cmd.WaitDelay = waitDelay
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	err = cmd.Start()
	_ = writer.Close()
	if err != nil {
		return Result{}, err
	}
	said, _ := io.ReadAll(io.LimitReader(report, 4096))
	waited := cmd.Wait()
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if err := reported(string(said)); err != nil {
		return Result{}, err
	}
	res := Result{Output: out.buf, Truncated: out.truncated, Code: cmd.ProcessState.ExitCode()}
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		res.TimedOut = true
	case ctx.Err() != nil:
		return res, ctx.Err()
	}
	var exit *exec.ExitError
	if waited != nil && !errors.As(waited, &exit) && !errors.Is(waited, exec.ErrWaitDelay) && !res.TimedOut {
		return res, waited
	}
	return res, nil
}

// reported is the error the helper reported, or nil when it reported nothing: the command started.
func reported(said string) error {
	if said == "" {
		return nil
	}
	kind, why, _ := strings.Cut(said, ": ")
	if kind == reportNone {
		return fmt.Errorf("%w: %s", ErrNone, why)
	}
	return fmt.Errorf("the command did not start: %s", why)
}

// Main is the helper, `gradus sandbox -write DIR… -read DIR… -- PROGRAM ARGS…`, which gradus starts
// as the leader of a group of processes of its own. It starts the command in the sandbox, in its
// own environment and folder — on Linux from a thread that restricts itself first, which the command
// inherits; on macOS by sandbox-exec —, and stays to watch: once the command ends it exits with its
// code, and if gradus ends first, or the helper is told to stop, it kills the group, the command
// and all it started. What keeps the command from starting is written to its descriptor 3, and its
// code is then 127. It is run by gradus alone.
func Main(args []string) int {
	// The command must not inherit the report: it would hold the pipe open.
	syscall.CloseOnExec(reportFD)
	report := os.NewFile(reportFD, "report")
	fail := func(kind string, err error) int {
		_, _ = fmt.Fprintf(report, "%s: %v", kind, err)
		_, _ = fmt.Fprintf(os.Stderr, "gradus %s: %v\n", Command, err)
		return helperFailed
	}
	write, read, argv, err := parseArgs(args)
	if err != nil {
		return fail(reportStart, err)
	}
	cmd, err := startIn(write, read, argv)
	if err != nil {
		kind := reportStart
		if errors.Is(err, ErrNone) {
			kind = reportNone
		}
		return fail(kind, err)
	}
	_ = report.Close()
	return supervise(cmd, os.Getppid())
}

// startIn starts the command in the sandbox. On Linux the sandbox binds the thread that sets it and
// what is forked from it, so it is set and the command started by a goroutine of its own, locked to
// its thread and never unlocked: the thread ends with it, and the helper goes on unbound.
func startIn(write, read, argv []string) (*exec.Cmd, error) {
	type started struct {
		cmd *exec.Cmd
		err error
	}
	done := make(chan started, 1)
	go func() {
		runtime.LockOSThread()
		cmd, err := child(write, read, argv)
		if err == nil {
			cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
			cmd.Env = os.Environ()
			err = cmd.Start()
		}
		done <- started{cmd, err}
	}()
	s := <-done
	return s.cmd, s.err
}

// supervise waits for the command and gives its code. While it runs it watches gradus, parent: if
// gradus is gone, or the helper is told to stop, the whole group is killed, the helper with it.
func supervise(cmd *exec.Cmd, parent int) int {
	ended := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(ended)
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	tick := time.NewTicker(parentPoll)
	defer tick.Stop()
	for {
		select {
		case <-ended:
			return exitCode(cmd.ProcessState)
		case <-stop:
			_ = syscall.Kill(0, syscall.SIGKILL)
		case <-tick.C:
			if os.Getppid() != parent {
				_ = syscall.Kill(0, syscall.SIGKILL)
			}
		}
	}
}

// exitCode is the code a process ended with, as a shell gives it: 128 and the signal's number for
// one killed by a signal.
func exitCode(state *os.ProcessState) int {
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return state.ExitCode()
}

// parseArgs reads the helper's arguments.
func parseArgs(args []string) (write, read, argv []string, err error) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case writeArg, readArg:
			if i+1 == len(args) {
				return nil, nil, nil, fmt.Errorf("%s names no folder", args[i])
			}
			if args[i] == writeArg {
				write = append(write, args[i+1])
			} else {
				read = append(read, args[i+1])
			}
			i++
		case argvArg:
			argv = args[i+1:]
			if len(argv) == 0 {
				return nil, nil, nil, errors.New("there is no command")
			}
			return write, read, argv, nil
		default:
			return nil, nil, nil, fmt.Errorf("it does not take %q", args[i])
		}
	}
	return nil, nil, nil, errors.New("there is no command after " + argvArg)
}
