// Package claudecode is the provider gradus reaches the model through by default: the learner's
// own Claude Code, which they installed and signed in to themself, under their own subscription
// (DECISIONS.md, entry 27). It is started one process per call, in print mode, in an empty folder
// of gradus's own, with an environment gradus chooses, and locked to gradus's tools, which it
// reaches through gradus's MCP server, a command it starts over stdio: its init event is checked
// before the model's answer is taken.
//
// gradus never handles the learner's credentials: it passes HOME and CLAUDE_CONFIG_DIR unchanged,
// so that Claude Code finds its own sign-in, and never reads what lies behind them.
package claudecode

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/engine"
)

// Name is the provider's name.
const Name = "claude-code"

// The limits of a call, bounding Claude Code's own loop (entry 27): its turns, and its time, after
// which the process and every process it started are killed.
const (
	DefaultMaxTurns = 8
	DefaultTimeout  = 5 * time.Minute
)

const (
	// maxLine is the longest line of the stream gradus reads: an event holds one message at most.
	maxLine = 16 << 20
	// stderrLimit is how much of the end of what Claude Code says on stderr a failure keeps.
	stderrLimit = 4 << 10
	// versionTimeout bounds `claude --version`, asked when a call fails before its init event.
	versionTimeout = 10 * time.Second
)

// waitDelay is how long the end of a call waits for stderr once the process has ended: a process
// that left the group may hold it open. A variable, so that a test need not wait as long.
var waitDelay = 5 * time.Second

// Config is how the engine is started; a zero field takes its default.
type Config struct {
	// Binary is Claude Code's program: by default "claude", looked up in the PATH.
	Binary string
	// Environ is the learner's environment, of which the engine is given only what engineEnv
	// passes: by default os.Environ.
	Environ func() []string
	// Timeout and MaxTurns are the limits of a call: by default DefaultTimeout and
	// DefaultMaxTurns.
	Timeout  time.Duration
	MaxTurns int
	// Server is the command of gradus's MCP server, its program and its arguments, which Claude
	// Code starts over stdio to reach gradus's tools: a call with tools needs it. The server serves
	// tools of its own, with their own Run; the check of init holds them to be exactly the
	// request's, by name, and stops a call whose server serves others.
	Server []string
}

// Engine is the learner's Claude Code as a provider.
type Engine struct {
	binary   string
	environ  func() []string
	timeout  time.Duration
	maxTurns int
	server   []string
}

var _ provider.Provider = (*Engine)(nil)

// New is the engine as config starts it.
func New(config Config) *Engine {
	e := &Engine{binary: config.Binary, environ: config.Environ, timeout: config.Timeout, maxTurns: config.MaxTurns, server: config.Server}
	if e.binary == "" {
		e.binary = "claude"
	}
	if e.environ == nil {
		e.environ = os.Environ
	}
	if e.timeout <= 0 {
		e.timeout = DefaultTimeout
	}
	if e.maxTurns <= 0 {
		e.maxTurns = DefaultMaxTurns
	}
	return e
}

// Name is "claude-code".
func (e *Engine) Name() string {
	return Name
}

// The files of a call's folder: the folder Claude Code runs in, empty, and beside it its system
// prompt, which is too long for an argument and would be seen by every process of the machine in
// one, and the configuration of gradus's MCP server, for a call with tools.
const (
	workDir    = "work"
	systemFile = "system-prompt.md"
	mcpFile    = "mcp.json"
)

// Call starts Claude Code on the request and gives what the model says as it says it. The
// process runs in an empty folder made for the call and removed after it, so that no settings,
// MCP servers or instructions of a project are found there.
func (e *Engine) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	if err := req.Check(); err != nil {
		return err
	}
	if len(req.Tools) > 0 && (len(e.server) == 0 || e.server[0] == "") {
		return &provider.FailedError{Detail: "the call has tools, and Claude Code is given no command of gradus's MCP server to reach them"}
	}
	path, err := exec.LookPath(e.binary)
	if err != nil {
		return fmt.Errorf("%w: %s is not found: %w", provider.ErrNotFound, e.binary, err)
	}
	root, err := os.MkdirTemp("", "gradus-engine-")
	if err != nil {
		return fmt.Errorf("make the folder of Claude Code's call: %w", err)
	}
	defer func() { _ = os.RemoveAll(root) }()
	work := filepath.Join(root, workDir)
	system := filepath.Join(root, systemFile)
	if err := os.Mkdir(work, 0o700); err != nil {
		return fmt.Errorf("make the folder of Claude Code's call: %w", err)
	}
	if err := os.WriteFile(system, []byte(req.System), 0o600); err != nil {
		return fmt.Errorf("write the system prompt of Claude Code's call: %w", err)
	}
	tools := names(req.Tools)
	config := ""
	if len(tools) > 0 {
		config = filepath.Join(root, mcpFile)
		if err := os.WriteFile(config, e.mcpConfig(), 0o600); err != nil {
			return fmt.Errorf("write the configuration of gradus's MCP server: %w", err)
		}
	}
	env := engineEnv(e.environ())

	limited, cancelTime := context.WithTimeoutCause(ctx, e.timeout, provider.ErrTimeout)
	defer cancelTime()
	running, stop := context.WithCancelCause(limited)
	defer stop(nil)

	cmd := exec.CommandContext(running, path, e.args(system, config, tools)...)
	cmd.Dir = work
	cmd.Env = env
	cmd.Stdin = strings.NewReader(prompt(req))
	stderr := &engine.Tail{Limit: stderrLimit}
	cmd.Stderr = stderr
	cmd.WaitDelay = waitDelay
	engine.OwnGroup(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("start Claude Code: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return &provider.FailedError{Detail: "start Claude Code: " + err.Error()}
	}
	// A process that left the group would keep the stream open past the call's end: once the call
	// is stopped, its end of the pipe is closed, and the reading ends with it.
	context.AfterFunc(running, func() { _ = stdout.Close() })

	s := &stream{emit: emit, tools: tools}
	stopped := s.read(stdout)
	switch {
	case stopped != nil:
		stop(stopped)
	case s.ended:
		// The result is the call's last word: whatever of the group still runs, or holds the
		// stream open, is not waited for.
		stop(errEnded)
	}
	waitErr := cmd.Wait()

	switch {
	case s.ended:
		return s.err
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(context.Cause(limited), provider.ErrTimeout):
		return provider.ErrTimeout
	case stopped != nil:
		return stopped
	case !s.checked:
		// Claude Code ended before it said what it holds: a release older than gradus's flags
		// fails on them, so its version says what to do.
		if err := e.checkInstalled(ctx, path, work, env); err != nil {
			return err
		}
	}
	return failed(waitErr, stderr)
}

// errEnded is the cause of a call's processes stopped once its result is taken.
var errEnded = errors.New("the call has its result")

// args are Claude Code's flags: print mode with a stream of events; no tool of its own; no MCP
// server but gradus's, from the configuration at config, with its tools allowed, and none at all
// for a call with no tools; no settings of the user or the project, no skills, gradus's system
// prompt from its file, no session kept, the limit of turns and no prompts for permission (entry
// 27).
func (e *Engine) args(system, config string, tools []string) []string {
	args := []string{
		"-p",
		"--output-format", "stream-json", "--verbose", "--include-partial-messages",
		"--tools", "",
		"--strict-mcp-config",
	}
	if len(tools) > 0 {
		allowed := make([]string, len(tools))
		for i, name := range tools {
			allowed[i] = toolPrefix + name
		}
		args = append(args, "--mcp-config", config, "--allowedTools", strings.Join(allowed, ","))
	}
	return append(args,
		"--setting-sources", "",
		"--disable-slash-commands",
		"--system-prompt-file", system,
		"--no-session-persistence",
		"--max-turns", strconv.Itoa(e.maxTurns),
		"--permission-prompts", "none",
	)
}

// mcpServer is gradus's MCP server as Claude Code's configuration gives it: a command it starts
// and speaks to over stdio, given no environment of its own.
type mcpServer struct {
	Type    string   `json:"type"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// mcpConfig is the configuration of gradus's MCP server, the one Claude Code is given, under the
// name its tools are called by.
func (e *Engine) mcpConfig() []byte {
	config := map[string]map[string]mcpServer{
		"mcpServers": {serverName: {Type: "stdio", Command: e.server[0], Args: append([]string{}, e.server[1:]...)}},
	}
	out, _ := json.Marshal(config)
	return out
}

// names are the names of the tools, in order.
func names(tools []provider.Tool) []string {
	out := make([]string, len(tools))
	for i, tool := range tools {
		out[i] = tool.Name
	}
	return out
}

// prompt is the conversation as Claude Code takes it on its stdin, each tool by the name the model
// knows it by, mcp__gradus__<tool>.
func prompt(req provider.Request) string {
	return engine.Prompt(req, func(name string) string { return toolPrefix + name })
}

// read takes the stream line by line until its result, until it ends without one, or until a
// line stops the call.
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
		return &provider.FailedError{Detail: "read Claude Code's stream: " + err.Error()}
	}
	return nil
}

// checkInstalled asks Claude Code its version, and refuses one older than gradus accepts. A
// version it cannot learn is no reason of its own: the call's failure is.
func (e *Engine) checkInstalled(ctx context.Context, path, dir string, env []string) error {
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.Dir = dir
	cmd.Env = env
	cmd.WaitDelay = waitDelay
	engine.OwnGroup(cmd)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var old *provider.TooOldError
	if err := checkVersion(string(out)); errors.As(err, &old) {
		return err
	}
	return nil
}

// failed is a call that ended without a result: what Claude Code said on stderr, or how its
// process ended.
func failed(waitErr error, stderr *engine.Tail) error {
	detail := stderr.String()
	if detail == "" {
		detail = "Claude Code ended without an answer"
		if waitErr != nil {
			detail += ": " + waitErr.Error()
		}
	}
	return &provider.FailedError{Detail: detail}
}
