// Package workspace is the model's tools of execution on a course's workspace/ (DECISIONS.md,
// entries 14, 31 and 32): write_file, read_file and run, their paths counted from the workspace.
//
// write_file writes only inside the open lesson's folder, and with no lesson open it is refused;
// read_file reads anywhere in the workspace; neither follows a link, and neither leaves the
// workspace. These two run in gradus itself, so their check of the path is the boundary. run runs
// a command of the teacher's list, teacher.yaml, in a folder of the workspace, with a limit of
// time, in the sandbox of the OS (package sandbox): its program is the toolchain's, its
// environment gradus's, and where there is no sandbox it is refused. Its result carries an id,
// random, which a verdict names to rest on the run.
//
// A refusal is the tool's result, failed, with why; the model may call again. These are checks of
// safety, not rules of teaching.
package workspace

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/sandbox"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// The names of the tools.
const (
	WriteName = "write_file"
	ReadName  = "read_file"
	RunName   = "run"
)

// available says whether the sandbox runs commands here.
var available = sandbox.Available

// ReadLimit is the largest file read_file reads, and write_file writes.
const ReadLimit = 64 << 10

// The modes of what write_file makes: the learner opens them in their editor.
const (
	dirMode  = 0o755
	fileMode = 0o644
)

// Env is where the tools of a call work.
type Env struct {
	// Workspace is the course's workspace/, absolute. It may not be there yet: no lesson has
	// written in it.
	Workspace string
	// Lesson says the open lesson's folder, relative to the workspace, when it is asked; empty, or a
	// nil Lesson, with no lesson open. It is asked at each write: a lesson the call opens is open
	// for the call's later writes (DECISIONS.md, entry 32).
	Lesson func() string
	// Cache is gradus's own cache, absolute, where the toolchain keeps its builds and temporary
	// files; empty, and run is refused.
	Cache string
	// Self is gradus's own program, which sets the sandbox on Linux.
	Self string
	// Commands is what run may run; the teacher's, teacher.Commands.
	Commands teacher.List
}

// Run is a run of a command in the sandbox: its id, the folder it ran in, relative to the
// workspace, and how it ended.
type Run struct {
	ID       string
	Dir      string
	Code     int
	TimedOut bool
}

// State is what the tools of one call share: where they work and the runs of the call. A run ends
// with the context its tool is run in, the call's, which bounds it as it bounds the call.
type State struct {
	env Env

	mu   sync.Mutex
	runs map[string]Run
}

// New is the state of the tools of a call, in env.
func New(env Env) *State {
	return &State{env: env, runs: map[string]Run{}}
}

// Ran is the run of this call with the id, if there is one.
func (s *State) Ran(id string) (Run, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	run, ok := s.runs[id]
	return run, ok
}

// Tools are write_file, read_file and run on the state.
func (s *State) Tools() []provider.Tool {
	return []provider.Tool{
		tool(WriteName, writeDescription, writeSchema, "Nothing is written: ", s.write),
		tool(ReadName, readDescription, readSchema, "Nothing is read: ", s.read),
		tool(RunName, runDescription(s.env.Commands), runSchema, "Nothing is run: ", s.run),
	}
}

// tool is a tool whose input is checked against its schema and then decoded into In.
func tool[In any](name, description string, s compiled, refused string, do func(context.Context, In) (string, error)) provider.Tool {
	return provider.Tool{
		Name:        name,
		Description: description,
		Schema:      s.compact,
		Run: func(ctx context.Context, input json.RawMessage) (string, bool) {
			var in In
			err := s.schema.Check(input)
			if err == nil {
				err = json.Unmarshal(input, &in)
			}
			var text string
			if err == nil {
				text, err = do(ctx, in)
			}
			if err != nil {
				return refused + err.Error() + ".", true
			}
			return text, false
		},
	}
}

const writeDescription = "Write a file of the open lesson's task: its path in the course's workspace, counted from " +
	"the workspace, inside the lesson's folder, and its whole content, which replaces what the file held: " +
	"64 KiB at most, as read_file reads. Folders on the way are made. With no lesson open nothing is written."

const readDescription = "Read a text file of the course's workspace: its path, counted from the workspace. " +
	"The result is its content."

// runDescription says what run takes: the commands of the list.
func runDescription(commands teacher.List) string {
	return "Run a command in a folder of the course's workspace, in a sandbox: no network, nothing written outside " +
		"the workspace and gradus's cache of the toolchain. command is a list of arguments, not a line of a shell, and only the teacher's commands run: " +
		commands.String() + ". dir is the folder it runs in, counted from the workspace. The command is killed after " +
		commands.Limit.String() + ". The result says the run's id, the code it exited with and the end of its output; " +
		"a verdict that rests on the run names its id."
}

type writeInput struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type readInput struct {
	Path string `json:"path"`
}

type runInput struct {
	Command []string `json:"command"`
	Dir     string   `json:"dir"`
}

// lesson is the open lesson's folder, relative to the workspace, or empty with no lesson open.
func (s *State) lesson() string {
	if s.env.Lesson == nil {
		return ""
	}
	return s.env.Lesson()
}

func (s *State) write(_ context.Context, in writeInput) (string, error) {
	lesson := s.lesson()
	if lesson == "" {
		return "", errors.New("no lesson is open, and files are written only in the open lesson's folder")
	}
	path, err := local(in.Path)
	if err != nil {
		return "", err
	}
	if !Within(lesson, path) {
		return "", fmt.Errorf("%q is outside the open lesson's folder, %q", in.Path, lesson)
	}
	// The schema bounds content in characters, read_file and the snapshot in bytes: a file written
	// is one they read.
	if len(in.Content) > ReadLimit {
		return "", fmt.Errorf("its content has %d bytes, more than the %d read_file reads", len(in.Content), ReadLimit)
	}
	root, err := s.root()
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	if err := unlinked(root, path); err != nil {
		return "", err
	}
	if err := root.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		return "", err
	}
	if err := unlinked(root, path); err != nil {
		return "", err
	}
	if info, err := root.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q is not a file", in.Path)
	}
	if err := root.WriteFile(path, []byte(in.Content), fileMode); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s is written: %d bytes.", filepath.ToSlash(path), len(in.Content)), nil
}

func (s *State) read(_ context.Context, in readInput) (string, error) {
	path, err := local(in.Path)
	if err != nil {
		return "", err
	}
	root, err := s.root()
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	if err := unlinked(root, path); err != nil {
		return "", err
	}
	info, err := root.Lstat(path)
	switch {
	case err != nil:
		return "", err
	case !info.Mode().IsRegular():
		return "", fmt.Errorf("%q is not a file", in.Path)
	case info.Size() > ReadLimit:
		return "", fmt.Errorf("%q has %d bytes, more than the %d read_file reads", in.Path, info.Size(), ReadLimit)
	}
	data, err := readFile(root, path)
	switch {
	case errors.Is(err, errNotRegular):
		return "", fmt.Errorf("%q is not a file", in.Path)
	case errors.Is(err, errTooLarge):
		return "", fmt.Errorf("%q has more than the %d bytes read_file reads", in.Path, ReadLimit)
	case err != nil:
		return "", err
	}
	if !isText(data) {
		return "", fmt.Errorf("%q is not text", in.Path)
	}
	return string(data), nil
}

func (s *State) run(ctx context.Context, in runInput) (string, error) {
	if err := s.env.Commands.Allow(in.Command); err != nil {
		return "", err
	}
	dir, err := local(in.Dir)
	if err != nil {
		return "", err
	}
	if lesson := s.lesson(); lesson != "" && inAnotherCase(lesson, dir) {
		return "", fmt.Errorf("%q is the open lesson's folder, %q, in another case: a verdict rests on a run in the folder as it is written", in.Dir, lesson)
	}
	root, err := s.root()
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	if err := unlinked(root, dir); err != nil {
		return "", err
	}
	if info, err := root.Lstat(dir); err != nil {
		return "", err
	} else if !info.IsDir() {
		return "", fmt.Errorf("%q is not a folder", in.Dir)
	}
	if err := available(); err != nil {
		return "", fmt.Errorf("%w; the solution is to be judged by reading it", err)
	}
	if s.env.Cache == "" {
		return "", errors.New("gradus has no cache for the toolchain")
	}
	if err := os.MkdirAll(s.env.Cache, 0o700); err != nil {
		return "", err
	}
	chain, err := toolchain(s.env.Workspace, s.env.Cache)
	if err != nil {
		return "", err
	}
	program := filepath.Join(chain, "bin", in.Command[0])
	if _, err := os.Stat(program); err != nil {
		return "", fmt.Errorf("the toolchain has no %s: %w", in.Command[0], err)
	}
	env, err := goEnv(chain, s.env.Cache)
	if err != nil {
		return "", err
	}
	id, err := newID()
	if err != nil {
		return "", err
	}
	res, err := sandbox.Run(ctx, sandbox.Spec{
		Self:  s.env.Self,
		Dir:   filepath.Join(s.env.Workspace, dir),
		Write: []string{s.env.Workspace, s.env.Cache},
		Read:  []string{chain},
		Env:   env,
		Argv:  append([]string{program}, in.Command[1:]...),
		Limit: s.env.Commands.Limit,
	})
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.runs[id] = Run{ID: id, Dir: filepath.ToSlash(dir), Code: res.Code, TimedOut: res.TimedOut}
	s.mu.Unlock()
	return said(id, in.Command, s.env.Commands.Limit.String(), res), nil
}

// said is the result of a run as the model is given it.
func said(id string, command []string, limit string, res sandbox.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Run %s: %s", id, strings.Join(command, " "))
	if res.TimedOut {
		fmt.Fprintf(&b, " was killed at its limit of %s", limit)
	} else {
		fmt.Fprintf(&b, " exited with code %d", res.Code)
	}
	if len(res.Output) == 0 {
		b.WriteString(", with no output.")
		return b.String()
	}
	if res.Truncated {
		fmt.Fprintf(&b, ". The last %d bytes of its output:\n", sandbox.OutputLimit)
	} else {
		b.WriteString(". Its output:\n")
	}
	b.Write(bytes.ToValidUTF8(res.Output, []byte("�")))
	return b.String()
}

// newID is a run's id: random, so that a verdict can name only a run whose result it was given.
func newID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "run-" + hex.EncodeToString(b[:]), nil
}

// root is the workspace, opened so that nothing done through it leaves it.
func (s *State) root() (*os.Root, error) {
	root, err := os.OpenRoot(s.env.Workspace)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("the workspace is empty: no lesson has written in it yet")
	}
	return root, err
}

// local is a path the model gave, cleaned, if it is inside the workspace: relative, and not
// climbing out of it.
func local(path string) (string, error) {
	if !filepath.IsLocal(path) {
		return "", fmt.Errorf("%q is no path inside the workspace, counted from it", path)
	}
	return filepath.Clean(path), nil
}

// Within says whether path lies inside the folder dir, below it, both relative to the workspace.
func Within(dir, path string) bool {
	rel, err := filepath.Rel(filepath.Clean(dir), filepath.Clean(path))
	return err == nil && rel != "." && filepath.IsLocal(rel)
}

// inAnotherCase says whether path is the folder dir, or lies below it, only when both are compared
// in one case, both relative to the workspace. A lesson's folder is compared in one case with an
// earlier one's, since the learner's disk may not tell cases apart, as macOS's does not; a run, with
// the verdict that rests on it, as written (DECISIONS.md, entry 32). So run refuses a folder of the
// lesson's in another case, which on such a disk is the lesson's own, rather than leave the verdict
// to refuse its run.
func inAnotherCase(dir, path string) bool {
	dir, path = filepath.Clean(filepath.FromSlash(dir)), filepath.Clean(path)
	if path == dir || Within(dir, path) {
		return false
	}
	dir, path = strings.ToLower(dir), strings.ToLower(path)
	return path == dir || Within(dir, path)
}

// MakeDir makes the folder of a new lesson in the workspace, absolute (DECISIONS.md, entry 32): dir
// is counted from the workspace and stays inside it, below it, follows no link, and is not there
// yet. The workspace and the folders on the way are made. It returns dir cleaned, with slashes.
func MakeDir(workspace, dir string) (string, error) {
	path, err := local(dir)
	if err != nil {
		return "", err
	}
	if path == "." {
		return "", errors.New("a lesson's folder lies inside the workspace, and is not the workspace itself")
	}
	if err := os.MkdirAll(workspace, dirMode); err != nil {
		return "", err
	}
	root, err := os.OpenRoot(workspace)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	if err := unlinked(root, path); err != nil {
		return "", err
	}
	if err := root.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		return "", err
	}
	// Mkdir, not MkdirAll: a folder that is there already, or made since the check, is refused.
	if err := root.Mkdir(path, dirMode); errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("%q is there already: a lesson writes a folder of its own", dir)
	} else if err != nil {
		return "", err
	}
	return filepath.ToSlash(path), nil
}

// unlinked fails when a part of path that is there is a link: the tools follow none.
func unlinked(root *os.Root, path string) error {
	if path == "." {
		return nil
	}
	parts := strings.Split(path, string(filepath.Separator))
	for i := range parts {
		prefix := filepath.Join(parts[:i+1]...)
		info, err := root.Lstat(prefix)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%q is a link, and the tools follow none", filepath.ToSlash(prefix))
		}
	}
	return nil
}

// toolchain is the root of the Go toolchain the learner installed, where gradus's own PATH finds
// go, its links followed. It lies outside the workspace and the cache: a program the model built
// is never taken for it.
func toolchain(workspace, cache string) (string, error) {
	goPath, err := exec.LookPath("go")
	if err != nil {
		return "", fmt.Errorf("go is not installed, or not on gradus's PATH: %w", err)
	}
	goPath, err = filepath.EvalSymlinks(goPath)
	if err != nil {
		return "", err
	}
	root := filepath.Dir(filepath.Dir(goPath))
	if !filepath.IsAbs(root) {
		if root, err = filepath.Abs(root); err != nil {
			return "", err
		}
	}
	for _, own := range []string{workspace, cache} {
		// Compared as the real folders: the toolchain's links are followed, so must theirs be.
		own, err := filepath.EvalSymlinks(own)
		if err != nil {
			return "", err
		}
		if rel, err := filepath.Rel(own, root); err == nil && filepath.IsLocal(rel) {
			return "", fmt.Errorf("the go on gradus's PATH, %s, lies in gradus's own %s", goPath, own)
		}
	}
	return root, nil
}

// goEnv is the environment of a command of Go: the toolchain's path and its settings pointing at
// gradus's cache, which holds its temporary files too, and nothing of the learner's — no key, no
// variable of an engine, no home; and no download of a module or of a toolchain. The folders of
// the cache are made. Go's telemetry is off: with no mode in its home, go takes "local", counts
// into the cache and starts a child of its own, which the sandbox forbids and whose failure goes
// into the output the model reads. go reads the mode from a file alone, not from the environment.
func goEnv(goroot, cache string) ([]string, error) {
	dirs := map[string]string{
		"GOCACHE":  filepath.Join(cache, "go-build"),
		"GOPATH":   filepath.Join(cache, "gopath"),
		"GOTMPDIR": filepath.Join(cache, "tmp"),
		"HOME":     filepath.Join(cache, "home"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	if err := telemetryOff(cache, filepath.Join(goConfigDir(runtime.GOOS, "home"), "go", "telemetry")); err != nil {
		return nil, fmt.Errorf("go's telemetry is not turned off in the cache: %w", err)
	}
	return []string{
		"PATH=" + filepath.Join(goroot, "bin") + string(os.PathListSeparator) + "/usr/bin" + string(os.PathListSeparator) + "/bin",
		"GOROOT=" + goroot,
		"GOCACHE=" + dirs["GOCACHE"],
		"GOPATH=" + dirs["GOPATH"],
		"GOTMPDIR=" + dirs["GOTMPDIR"],
		"TMPDIR=" + dirs["GOTMPDIR"],
		"HOME=" + dirs["HOME"],
		"XDG_CONFIG_HOME=" + goConfigDir("linux", dirs["HOME"]),
		"GOPROXY=off",
		"GOTOOLCHAIN=local",
		"GOENV=off",
		"GOWORK=off",
		"LANG=C.UTF-8",
	}, nil
}

// goConfigDir is where go, on the OS named goos, looks for its settings in the home given, as
// os.UserConfigDir finds it there: on macOS in the home's Library, elsewhere in the XDG_CONFIG_HOME
// goEnv sets, inside the home.
func goConfigDir(goos, home string) string {
	if goos == "darwin" {
		return filepath.Join(home, "Library", "Application Support")
	}
	return filepath.Join(home, ".config")
}

// telemetryMode is the mode of Go's telemetry the cache holds: off.
const telemetryMode = "off\n"

// telemetryOff makes the file of the mode of Go's telemetry in dir, counted from the cache, say
// off. The commands of the sandbox write in the cache, links among what they may make, and gradus
// writes here with the learner's rights, outside the sandbox: so it writes through the cache's own
// root, which follows no link out of it. The file is replaced, not written over, and only when it
// does not say off already: a go that reads it while another run turns it off reads it whole.
func telemetryOff(cache, dir string) error {
	root, err := os.OpenRoot(cache)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	mode := filepath.Join(dir, "mode")
	if info, err := root.Lstat(mode); err == nil && info.Mode().IsRegular() {
		if data, err := root.ReadFile(mode); err == nil && string(data) == telemetryMode {
			return nil
		}
	}
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return err
	}
	temporary := mode + "." + hex.EncodeToString(b[:])
	if err := root.WriteFile(temporary, []byte(telemetryMode), 0o600); err != nil {
		return err
	}
	if err := root.Rename(temporary, mode); err != nil {
		_ = root.Remove(temporary)
		return err
	}
	return nil
}
