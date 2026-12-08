// Package codex is the learner's Codex as a provider: OpenAI's agent CLI, which the learner
// installed and signed in to themself, under their own ChatGPT plan (DECISIONS.md, entry 27). It
// is started one process per call, `codex exec`, in an empty folder of gradus's own, with an
// environment gradus chooses, and locked to gradus's tools, which it reaches through gradus's MCP
// server: its own tools are switched off by its configuration, given on the command line, and
// the model is described to it by a catalog gradus writes, which gives the model no shell and no
// editing of files.
//
// Codex says nothing of what the model holds before it answers, as Claude Code's init does: its
// version is asked before each call, and its stream is watched — anything the model does but write
// and call gradus's tools stops the call.
//
// gradus never handles the learner's credentials: it passes HOME and CODEX_HOME unchanged, so that
// Codex finds its own sign-in, and never reads what lies behind them.
package codex

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/engine"
)

// Name is the provider's name.
const Name = "codex"

// The limits of a call, bounding Codex's own loop (entry 27): the calls of gradus's tools, since
// Codex has no limit of turns of its own, and the time, after which the process and every process
// it started are killed.
const (
	DefaultMaxCalls = 8
	DefaultTimeout  = 5 * time.Minute
)

const (
	// maxLine is the longest line of the stream gradus reads: an event holds one item at most.
	maxLine = 16 << 20
	// stderrLimit is how much of the end of what Codex says on stderr a failure keeps.
	stderrLimit = 4 << 10
	// askTimeout bounds `codex --version` and `codex login status`.
	askTimeout = 10 * time.Second
)

// waitDelay is how long the end of a call waits for stderr once the process has ended: a process
// that left the group may hold it open. A variable, so that a test need not wait as long.
var waitDelay = 5 * time.Second

// Config is how the engine is started; a zero field takes its default.
type Config struct {
	// Binary is Codex's program: by default "codex", looked up in the PATH.
	Binary string
	// Environ is the learner's environment, of which the engine is given only what engineEnv
	// passes: by default os.Environ.
	Environ func() []string
	// Timeout and MaxCalls are the limits of a call: by default DefaultTimeout and
	// DefaultMaxCalls.
	Timeout  time.Duration
	MaxCalls int
	// Server is the command of gradus's MCP server, its program and its arguments, which Codex
	// starts over stdio to reach gradus's tools: a call with tools needs it.
	Server []string
	// Model is the model asked of Codex, by OpenAI's name of it: the catalog gradus writes describes
	// it alone. A call needs it.
	Model string
}

// Engine is the learner's Codex as a provider.
type Engine struct {
	binary   string
	environ  func() []string
	timeout  time.Duration
	maxCalls int
	server   []string
	model    string
}

var _ provider.Provider = (*Engine)(nil)

// New is the engine as config starts it.
func New(config Config) *Engine {
	e := &Engine{binary: config.Binary, environ: config.Environ, timeout: config.Timeout, maxCalls: config.MaxCalls, server: config.Server, model: config.Model}
	if e.binary == "" {
		e.binary = "codex"
	}
	if e.environ == nil {
		e.environ = os.Environ
	}
	if e.timeout <= 0 {
		e.timeout = DefaultTimeout
	}
	if e.maxCalls <= 0 {
		e.maxCalls = DefaultMaxCalls
	}
	return e
}

// Name is "codex".
func (e *Engine) Name() string {
	return Name
}

// The files of a call's folder: the folder Codex runs in, empty; beside it the system prompt, the
// catalog of the model and the folder of Codex's own state — its databases and logs, which would
// otherwise go to the learner's CODEX_HOME.
const (
	workDir     = "work"
	stateDir    = "state"
	systemFile  = "system-prompt.md"
	catalogFile = "catalog.json"
)

// Call starts Codex on the request and gives what the model says as it says it. The process runs
// in an empty folder made for the call and removed after it, so that no instructions or
// configuration of a project are found there.
func (e *Engine) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	if err := req.Check(); err != nil {
		return err
	}
	if e.model == "" {
		return &provider.FailedError{Detail: "Codex is given no model to ask"}
	}
	if len(req.Tools) > 0 && (len(e.server) == 0 || e.server[0] == "") {
		return &provider.FailedError{Detail: "the call has tools, and Codex is given no command of gradus's MCP server to reach them"}
	}
	if err := textual(e.server); err != nil {
		return err
	}
	path, err := exec.LookPath(e.binary)
	if err != nil {
		return fmt.Errorf("%w: %s is not found: %w", provider.ErrNotFound, e.binary, err)
	}
	root, err := os.MkdirTemp("", "gradus-engine-")
	if err != nil {
		return fmt.Errorf("make the folder of Codex's call: %w", err)
	}
	defer func() { _ = os.RemoveAll(root) }()
	if err := textual([]string{root}); err != nil {
		return err
	}
	f := files{
		work:    filepath.Join(root, workDir),
		state:   filepath.Join(root, stateDir),
		system:  filepath.Join(root, systemFile),
		catalog: filepath.Join(root, catalogFile),
	}
	if err := f.write(req.System, e.model); err != nil {
		return err
	}
	env := engineEnv(e.environ())
	version, err := e.version(ctx, path, f.work, env)
	if err != nil {
		return err
	}

	limited, cancelTime := context.WithTimeoutCause(ctx, e.timeout, provider.ErrTimeout)
	defer cancelTime()
	running, stop := context.WithCancelCause(limited)
	defer stop(nil)

	tools := names(req.Tools)
	cmd := exec.CommandContext(running, path, e.args(f, tools)...)
	cmd.Dir = f.work
	cmd.Env = env
	cmd.Stdin = strings.NewReader(prompt(req))
	stderr := &engine.Tail{Limit: stderrLimit}
	cmd.Stderr = stderr
	cmd.WaitDelay = waitDelay
	engine.OwnGroup(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("start Codex: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return &provider.FailedError{Detail: "start Codex: " + err.Error()}
	}
	// A process that left the group would keep the stream open past the call's end: once the call
	// is stopped, its end of the pipe is closed, and the reading ends with it.
	context.AfterFunc(running, func() { _ = stdout.Close() })

	s := &stream{emit: emit, tools: tools, maxCalls: e.maxCalls, started: provider.Started{Model: e.model, Version: version}}
	stopped := s.read(stdout)
	switch {
	case stopped != nil:
		stop(stopped)
	case s.ended:
		// The end of the turn is the call's last word: whatever of the group still runs, or holds
		// the stream open, is not waited for.
		stop(errEnded)
	}
	waitErr := cmd.Wait()

	switch {
	case s.ended && !s.turnFailed:
		return s.err
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(context.Cause(limited), provider.ErrTimeout):
		return provider.ErrTimeout
	case stopped != nil:
		return stopped
	}
	// A turn the provider refused for its sign-in is a learner not signed in, if Codex, by its own
	// check of its sign-in, says so.
	if strings.Contains(s.lastError, unauthorized) && e.signedOut(ctx, path, f, env) {
		return provider.ErrNotSignedIn
	}
	if s.turnFailed {
		return s.err
	}
	return failed(waitErr, stderr, s.lastError)
}

// unauthorized is how Codex tells a request the provider refused for its sign-in, as it retries it
// and as its turn fails: none was sent, or the one sent was not taken.
const unauthorized = "401 Unauthorized"

// textual refuses a path that is not a text of UTF-8: Codex's configuration, which names the
// call's files and gradus's own program, is TOML, which holds no other.
func textual(paths []string) error {
	for _, p := range paths {
		if !utf8.ValidString(p) {
			return &provider.FailedError{Detail: fmt.Sprintf("the path %q is not UTF-8, and Codex's configuration cannot name it", p)}
		}
	}
	return nil
}

// errEnded is the cause of a call's processes stopped once its turn has ended.
var errEnded = errors.New("the call has its result")

// files are the paths of a call's folder.
type files struct {
	work, state, system, catalog string
}

// write makes the folders of the call and writes its files: the system prompt and the catalog of
// the model.
func (f files) write(system, model string) error {
	for _, dir := range []string{f.work, f.state} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			return fmt.Errorf("make the folder of Codex's call: %w", err)
		}
	}
	if err := os.WriteFile(f.system, []byte(system), 0o600); err != nil {
		return fmt.Errorf("write the system prompt of Codex's call: %w", err)
	}
	if err := os.WriteFile(f.catalog, catalog(model), 0o600); err != nil {
		return fmt.Errorf("write the catalog of Codex's call: %w", err)
	}
	return nil
}

// prompt is the conversation as Codex takes it on its stdin, each tool by its own name: the name of
// the function the model calls in the namespace of gradus's server, mcp__gradus, as Codex itself
// gives a call back to the model — its name beside its namespace.
func prompt(req provider.Request) string {
	return engine.Prompt(req, func(name string) string { return name })
}

// names are the names of the tools, in order.
func names(tools []provider.Tool) []string {
	out := make([]string, len(tools))
	for i, tool := range tools {
		out[i] = tool.Name
	}
	return out
}

// version asks Codex its version, and refuses one older than gradus accepts or one it cannot read:
// the switches of the lock are a release's, and an older one may not have them.
func (e *Engine) version(ctx context.Context, path, dir string, env []string) (string, error) {
	asking, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	cmd := exec.CommandContext(asking, path, "--version")
	cmd.Dir = dir
	cmd.Env = env
	cmd.WaitDelay = waitDelay
	engine.OwnGroup(cmd)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", &provider.FailedError{Detail: "ask Codex its version: " + err.Error()}
	}
	version := strings.TrimPrefix(strings.TrimSpace(string(out)), "codex-cli ")
	if err := checkVersion(version); err != nil {
		return "", err
	}
	return version, nil
}

// signedOut asks Codex whether the learner is signed in to it, with the switches of its traffic and
// its logs as a call has them. Codex checks its own sign-in: gradus takes only how the command
// ended, and not what it printed, which may name the account. An answer it cannot get is no
// answer: the call's failure is.
func (e *Engine) signedOut(ctx context.Context, path string, f files, env []string) bool {
	if ctx.Err() != nil {
		return false
	}
	asking, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	cmd := exec.CommandContext(asking, path, "login", "status",
		"-c", "check_for_update_on_startup=false", "-c", "analytics.enabled=false", "-c", "feedback.enabled=false",
		"-c", "sqlite_home="+quote(f.state), "-c", "log_dir="+quote(f.state))
	cmd.Dir = f.work
	cmd.Env = env
	cmd.WaitDelay = waitDelay
	engine.OwnGroup(cmd)
	var exit *exec.ExitError
	return errors.As(cmd.Run(), &exit) && asking.Err() == nil && exit.ExitCode() == 1
}

// read takes the stream line by line until the end of the turn, until it ends without one, or
// until a line stops the call.
func (s *stream) read(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64<<10), maxLine)
	for !s.ended && scanner.Scan() {
		if len(bytes.TrimSpace(scanner.Bytes())) == 0 {
			continue
		}
		if err := s.take(scanner.Bytes()); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return &provider.FailedError{Detail: "read Codex's stream: " + err.Error()}
	}
	return nil
}

// failed is a call that ended without the end of its turn: the last error Codex gave in its stream,
// what it said on stderr, or how its process ended.
func failed(waitErr error, stderr *engine.Tail, lastError string) error {
	detail := lastError
	if detail == "" {
		detail = stderr.String()
	}
	if detail == "" {
		detail = "Codex ended without an answer"
		if waitErr != nil {
			detail += ": " + waitErr.Error()
		}
	}
	return &provider.FailedError{Detail: detail}
}
