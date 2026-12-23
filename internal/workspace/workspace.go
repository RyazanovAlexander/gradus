// Package workspace is the model's tools of execution on a course's workspace/ (DECISIONS.md,
// entries 14, 32 and 35): write_file, read_file and run, their paths counted from the workspace.
//
// write_file writes only inside the open lesson's folder, and with no lesson open it is refused;
// it writes no setting of the IDE, nothing under .vscode/ and no *.code-workspace, which code-server
// reads and may act on. It replaces a file that is there only while the file is as the tutor last saw
// it, Seen, so that the learner's edits since then stay (entry 38). read_file reads anywhere in the
// workspace, a long file in pages an engine gives whole; neither follows a link, and neither leaves
// the workspace. These two run in gradus itself, so their check of the path is the
// boundary. run runs a command of the list of the course's kit, its teacher.yaml, in a folder of
// the workspace, with a limit of time, in the course's container (package container), which is its boundary: the
// tools are given how to reach it, Exec. Its result carries an id, random, which a verdict names to
// rest on the run.
//
// A refusal is the tool's result, failed, with why; the model may call again. These are checks of
// safety, not rules of teaching.
package workspace

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The names of the tools.
const (
	WriteName = "write_file"
	ReadName  = "read_file"
	RunName   = "run"
)

// ReadLimit is the largest file read_file reads, and write_file writes.
const ReadLimit = 64 << 10

// The modes of what write_file makes: the learner opens them in the IDE.
const (
	dirMode  = 0o755
	fileMode = 0o644
)

// Exec runs a command of the model, its program first, in the folder dir of the course's
// workspace, relative to it with slashes, in the course's container, with the teacher's limit of
// time, and gives how it ended: in gradus itself, or, in gradus mcp, through gradus's own API.
type Exec func(ctx context.Context, dir string, argv []string) (container.Result, error)

// Env is where the tools of a call work.
type Env struct {
	// Workspace is the course's workspace/, absolute. It may not be there yet: no lesson has
	// written in it.
	Workspace string
	// Lesson says the open lesson's folder, relative to the workspace, when it is asked; empty, or a
	// nil Lesson, with no lesson open. It is asked at each write: a lesson the call opens is open
	// for the call's later writes (DECISIONS.md, entry 32).
	Lesson func() string
	// Exec runs run's commands in the course's container; nil, and run is refused.
	Exec Exec
	// Commands is what run may run: the list of the course's kit; empty, and there is no run.
	Commands kits.List
	// Seen is what the tutor saw of the files before the call, which the tools add to; nil, and it saw
	// none.
	Seen *Seen
}

// Run is a run of a command in the course's container: its id, the folder it ran in, relative to
// the workspace, how it ended, and whether its command only reads, as the list of the kit says, so that
// a verdict does not rest on it.
type Run struct {
	ID       string
	Dir      string
	Code     int
	TimedOut bool
	Reads    bool
}

// State is what the tools of one call share: where they work, what the tutor has seen of the files and
// the runs of the call. A run ends
// with the context its tool is run in, the call's, which bounds it as it bounds the call.
type State struct {
	env Env

	mu   sync.Mutex
	runs map[string]Run

	// files guards seen, and holds a write from its check to its end.
	files sync.Mutex
	seen  *Seen
}

// New is the state of the tools of a call, in env.
func New(env Env) *State {
	seen := env.Seen
	if seen == nil {
		seen = NewSeen()
	}
	return &State{env: env, runs: map[string]Run{}, seen: seen}
}

// Ran is the run of this call with the id, if there is one.
func (s *State) Ran(id string) (Run, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	run, ok := s.runs[id]
	return run, ok
}

// Tools are write_file, read_file and run on the state; with no command to run — a course whose
// kit has none, or that has no kit (DECISIONS.md, entry 41) — there is no run.
func (s *State) Tools() []provider.Tool {
	tools := []provider.Tool{
		tool(WriteName, writeDescription, writeSchema, "Nothing is written: ", s.write),
		tool(ReadName, readDescription, readSchema, "Nothing is read: ", s.read),
	}
	if len(s.env.Commands.Commands) == 0 {
		return tools
	}
	return append(tools, tool(RunName, runDescription(s.env.Commands), runSchema, "Nothing is run: ", s.run))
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

const writeDescription = "Write a file in the open lesson's folder: its path in the course's workspace, counted from " +
	"the workspace, inside the lesson's folder, and its whole content, which replaces what the file held: " +
	"64 KiB at most, as read_file reads. A file that is there already is replaced while it is as you last saw it, in " +
	"this call or an earlier one of the lesson: as you wrote it, read it to its end or were given it with the learner's " +
	"check. One changed since, by the learner or a run, stays as it is, and the result says so; read_file gives it as it " +
	"is now, or, of a file past 64 KiB or not text, nothing: that one stays until the learner removes it. Folders on the way are made. With no lesson open nothing is written; " +
	"nor is a setting of the learner's IDE, under .vscode/ or a .code-workspace."

const readDescription = "Read a text file of the course's workspace, 64 KiB at most: its path, counted from the workspace. " +
	"The first line of the result is gradus's: the size of the file, the hash of the whole of it, the page and how much of " +
	"the file is left; its text follows. A file longer than some 35 KB comes in pages, from 1, and page names the one to read."

// runDescription says what run takes: the commands of the list.
func runDescription(commands kits.List) string {
	return "Run a command in a folder of the course's workspace, in the course's container: no network, nothing written " +
		"outside the workspace, the toolchain's caches and the container's temporary folders. command is a list of arguments, " +
		"not a line of a shell, and only the teacher's commands run: " +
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
	// Page is a whole number, as the schema checks it, which JSON may write as 2.0 or 2e0; 0, the first.
	Page float64 `json:"page"`
}

// RunInput is the input of run, as the model gives it, and the body of gradus's own API that runs it
// for gradus mcp: the command, a list of arguments, and the folder it runs in, counted from the
// workspace.
type RunInput struct {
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
	if ideSetting(path) {
		return "", fmt.Errorf("%q is a setting of the learner's IDE, which reads it and may act on it: the model writes none", in.Path)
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
	s.files.Lock()
	defer s.files.Unlock()
	if err := s.replaceable(root, path, in); err != nil {
		return "", err
	}
	if err := root.WriteFile(path, []byte(in.Content), fileMode); err != nil {
		return "", err
	}
	s.seen.Given(path, in.Content)
	return fmt.Sprintf("%s is written: %d bytes.", filepath.ToSlash(path), len(in.Content)), nil
}

// replaceable says why the write may not replace what is at path, if it may not: no file, or a file
// whose text now the tutor has not seen, which would be lost (DECISIONS.md, entry 38). An empty file,
// or one that holds what is written, loses nothing.
func (s *State) replaceable(root *os.Root, path string, in writeInput) error {
	data, err := readFile(root, path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case errors.Is(err, errNotRegular):
		return fmt.Errorf("%q is not a file", in.Path)
	case errors.Is(err, errTooLarge):
		return fmt.Errorf("%q is there already, with more than the %d bytes read_file reads, and stays as it is until the learner removes it", in.Path, ReadLimit)
	case err != nil:
		return err
	case len(data) == 0 || string(data) == in.Content:
		return nil
	case !isText(data):
		return fmt.Errorf("%q is there already, is not text, which read_file reads, and stays as it is until the learner removes it", in.Path)
	}
	return s.seen.check(in.Path, data)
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
	pages := provider.Pages(string(data), pageRoom)
	if in.Page > float64(len(pages)) {
		return "", fmt.Errorf("%q has %d pages, and no page %.0f", in.Path, len(pages), in.Page)
	}
	page, sum := max(int(in.Page), 1), sumOf(data)
	s.files.Lock()
	defer s.files.Unlock()
	changed := page > 1 && s.seen.changed(path, sum)
	s.seen.page(path, sum, page, len(pages))
	return sayPage(path, len(data), sum, page, pages, changed), nil
}

func (s *State) run(ctx context.Context, in RunInput) (string, error) {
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
	if _, err := CheckRun(s.env.Workspace, s.env.Commands, in); err != nil {
		return "", err
	}
	if s.env.Exec == nil {
		return "", errors.New("gradus gave this call no container to run it in")
	}
	id, err := newID()
	if err != nil {
		return "", err
	}
	res, err := s.env.Exec(ctx, filepath.ToSlash(dir), in.Command)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.runs[id] = Run{ID: id, Dir: filepath.ToSlash(dir), Code: res.Code, TimedOut: res.TimedOut, Reads: s.env.Commands.Reads(in.Command)}
	s.mu.Unlock()
	return said(id, in.Command, s.env.Commands.Limit.String(), res), nil
}

// CheckRun checks a command of run against the list of commands and the course's workspace/,
// absolute: a command of the list, in a folder of the workspace, counted from it, through no link.
// It gives the folder cleaned, with slashes. gradus checks it where the command comes to it, so
// gradus's own API checks a command of gradus mcp again.
func CheckRun(workspace string, commands kits.List, in RunInput) (string, error) {
	if err := commands.Allow(in.Command); err != nil {
		return "", err
	}
	dir, err := local(in.Dir)
	if err != nil {
		return "", err
	}
	root, err := openRoot(workspace)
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
	return filepath.ToSlash(dir), nil
}

// said is the result of a run as the model is given it.
func said(id string, command []string, limit string, res container.Result) string {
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
		fmt.Fprintf(&b, ". The last %d bytes of its output:\n", container.OutputLimit)
	} else {
		b.WriteString(". Its output:\n")
	}
	b.WriteString(strings.ToValidUTF8(res.Output, "�"))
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
	return openRoot(s.env.Workspace)
}

// openRoot opens the workspace, absolute, so that nothing done through it leaves it.
func openRoot(workspace string) (*os.Root, error) {
	root, err := os.OpenRoot(workspace)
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

// ideSetting says whether path, relative to the workspace, is what code-server reads as a setting of
// the learner's IDE (DECISIONS.md, entry 35): a file under a folder .vscode, or a *.code-workspace.
// Their settings may start a program — a task, a terminal's shell —, so the model writes none. Both
// are compared in one case, as the learner's disk may not tell cases apart, as macOS's does not.
func ideSetting(path string) bool {
	parts := strings.Split(filepath.Clean(path), string(filepath.Separator))
	for _, part := range parts[:len(parts)-1] {
		if strings.EqualFold(part, ".vscode") {
			return true
		}
	}
	return strings.HasSuffix(strings.ToLower(parts[len(parts)-1]), ".code-workspace")
}
