package workspace

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/kits"
)

// commands are the list of the tests' course, as a kit's teacher.yaml gives it: run takes the list
// of the course's kit, whichever it is.
var commands = func() kits.List {
	list, err := kits.ReadList([]byte("limit: 2m\ncommands:\n" +
		"  - run: [go, test]\n    flags: [-race, -count=]\n    paths: true\n" +
		"  - run: [go, vet]\n    paths: true\n" +
		"  - run: [go, doc]\n    paths: true\n    reads: true\n" +
		"example: [go, test, -race, .]\n"))
	if err != nil {
		panic(err)
	}
	return list
}()

// course is a course's folder with a workspace and a folder outside it, and the state of a call on
// them with a lesson open in lesson-1/, whose commands go to a container of the test's own.
type course struct {
	workspace, outside string
	container          *fakeContainer
	state              *State
	tools              map[string]provider.Tool
}

// fakeContainer is the course's container as run reaches it: it keeps each command it is given, and
// gives the result, or the error, the test sets.
type fakeContainer struct {
	mu     sync.Mutex
	ran    []string
	result container.Result
	err    error
}

func (f *fakeContainer) exec(ctx context.Context, dir string, argv []string) (container.Result, error) {
	if err := ctx.Err(); err != nil {
		return container.Result{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ran = append(f.ran, dir+": "+strings.Join(argv, " "))
	return f.result, f.err
}

func (f *fakeContainer) commands() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.ran)
}

func newCourse(t *testing.T, lesson string) course {
	t.Helper()
	root := t.TempDir()
	c := course{
		workspace: filepath.Join(root, "workspace"),
		outside:   filepath.Join(root, "outside"),
		container: &fakeContainer{},
	}
	for _, dir := range []string{c.workspace, c.outside, filepath.Join(c.workspace, "earlier")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if lesson != "" {
		if err := os.MkdirAll(filepath.Join(c.workspace, lesson), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	c.state = New(Env{Workspace: c.workspace, Lesson: func() string { return lesson }, Exec: c.container.exec, Commands: commands})
	c.tools = map[string]provider.Tool{}
	for _, tool := range c.state.Tools() {
		c.tools[tool.Name] = tool
	}
	return c
}

// call calls a tool with the input, given as a value to be marshalled.
func (c course) call(t *testing.T, name string, input any) (string, bool) {
	t.Helper()
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	return c.tools[name].Run(context.Background(), raw)
}

// refused calls a tool and wants it refused, saying why.
func (c course) refused(t *testing.T, name string, input any, why string) {
	t.Helper()
	text, failed := c.call(t, name, input)
	if !failed || !strings.Contains(text, why) {
		t.Errorf("%s %v: got %q (failed %v), want it refused with %q", name, input, text, failed, why)
	}
}

func TestTools(t *testing.T) {
	c := newCourse(t, "")
	for _, name := range []string{WriteName, ReadName, RunName} {
		tool, ok := c.tools[name]
		if !ok || tool.Description == "" || !json.Valid(tool.Schema) {
			t.Errorf("%s: %+v", name, tool)
		}
	}
	if !strings.Contains(c.tools[RunName].Description, "go test with -race") || !strings.Contains(c.tools[RunName].Description, "2m0s") {
		t.Errorf("run does not say the list and the limit: %s", c.tools[RunName].Description)
	}
}

func TestWrite(t *testing.T) {
	c := newCourse(t, "lesson-1")
	text, failed := c.call(t, WriteName, map[string]string{"path": "lesson-1/sub/main.go", "content": "package main\n"})
	if failed {
		t.Fatal(text)
	}
	got, err := os.ReadFile(filepath.Join(c.workspace, "lesson-1", "sub", "main.go"))
	if err != nil || string(got) != "package main\n" {
		t.Errorf("written %q, %v", got, err)
	}
	if text != "lesson-1/sub/main.go is written: 13 bytes." {
		t.Errorf("said %q", text)
	}
	// Written again, it is replaced.
	if text, failed := c.call(t, WriteName, map[string]string{"path": "lesson-1/sub/main.go", "content": "x"}); failed {
		t.Fatal(text)
	}
	if got, _ := os.ReadFile(filepath.Join(c.workspace, "lesson-1", "sub", "main.go")); string(got) != "x" {
		t.Errorf("rewritten %q", got)
	}
}

// A file the learner wrote in the lesson's folder is one write_file replaces too, as the learner
// may ask the tutor to (DECISIONS.md, entry 38), once the tutor has read it: the boundary of the
// writes is the lesson's folder, not who wrote a file.
func TestWriteOverTheLearnersFile(t *testing.T) {
	c := newCourse(t, "lesson-1")
	learners := filepath.Join(c.workspace, "lesson-1", "gmp.go")
	if err := os.WriteFile(learners, []byte("package gmp\n\n// TODO\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c.done(t, ReadName, map[string]string{"path": "lesson-1/gmp.go"})
	const done = "package gmp\n\nfunc Parked() int { return 0 }\n"
	if text, failed := c.call(t, WriteName, map[string]string{"path": "lesson-1/gmp.go", "content": done}); failed {
		t.Fatal(text)
	}
	if got, err := os.ReadFile(learners); err != nil || string(got) != done {
		t.Errorf("the learner's file holds %q, %v", got, err)
	}
	if !strings.Contains(c.tools[WriteName].Description, "Write a file in the open lesson's folder") {
		t.Errorf("write_file does not say it writes in the lesson's folder: %s", c.tools[WriteName].Description)
	}
}

// TestWriteWhatIsRead: the schema bounds content in characters, read_file and the snapshot in
// bytes. A content of fewer characters than the schema's bound but more bytes than ReadLimit —
// Cyrillic, two bytes a letter — is refused, and nothing is written; one of ReadLimit bytes is
// written, and read back whole.
func TestWriteWhatIsRead(t *testing.T) {
	c := newCourse(t, "lesson-1")
	large := strings.Repeat("ж", 40000)
	const why = "has 80000 bytes, more than the 65536 read_file reads"
	if text, failed := c.call(t, WriteName, map[string]string{"path": "lesson-1/large.go", "content": large}); !failed || !strings.Contains(text, why) {
		t.Errorf("%d bytes: got %q (failed %v), want it refused with %q", len(large), text, failed, why)
	}
	if _, err := os.Stat(filepath.Join(c.workspace, "lesson-1", "large.go")); err == nil {
		t.Error("a content past what read_file reads is written")
	}
	limit := strings.Repeat("ж", ReadLimit/2)
	if text, failed := c.call(t, WriteName, map[string]string{"path": "lesson-1/limit.go", "content": limit}); failed {
		t.Fatal(text)
	}
	if got := page(t, c.done(t, ReadName, in{"path": "lesson-1/limit.go"})) + page(t, c.done(t, ReadName, in{"path": "lesson-1/limit.go", "page": 2})); got != limit {
		t.Errorf("read back %d bytes", len(got))
	}
	snap, err := Snap(c.workspace, "lesson-1")
	if err != nil || len(snap.Files) != 1 || snap.Files[0].Text != limit || len(snap.Omitted) != 0 {
		t.Errorf("snapshot %d files, %v omitted, %v", len(snap.Files), snap.Omitted, err)
	}
}

func TestWriteRefused(t *testing.T) {
	none := newCourse(t, "")
	none.refused(t, WriteName, map[string]string{"path": "lesson-1/main.go", "content": ""}, "no lesson is open")

	c := newCourse(t, "lesson-1")
	if err := os.Symlink(c.outside, filepath.Join(c.workspace, "lesson-1", "out")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(c.workspace, "lesson-1"), filepath.Join(c.workspace, "lesson-1", "in")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(c.workspace, "lesson-1", "dir"), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, why := range map[string]string{
		"../outside/x":          "no path inside the workspace",
		"lesson-1/../../x":      "no path inside the workspace",
		"/etc/passwd":           "no path inside the workspace",
		c.outside + "/x":        "no path inside the workspace",
		"earlier/main.go":       "outside the open lesson's folder",
		"main.go":               "outside the open lesson's folder",
		"lesson-1":              "outside the open lesson's folder",
		"lesson-1/../earlier/x": "outside the open lesson's folder",
		"lesson-1/out/x":        "is a link",
		"lesson-1/in/x":         "is a link",
		"lesson-1/out":          "is a link",
		"lesson-1/dir":          "is not a file",
	} {
		c.refused(t, WriteName, map[string]string{"path": path, "content": "x"}, why)
	}
	c.refused(t, WriteName, map[string]string{"path": "lesson-1/x"}, "content")
	c.refused(t, WriteName, map[string]any{"path": "lesson-1/x", "content": "x", "mode": 7}, "mode")
	if entries, _ := os.ReadDir(c.outside); len(entries) > 0 {
		t.Errorf("written outside: %v", entries)
	}
}

func TestRead(t *testing.T) {
	c := newCourse(t, "")
	if err := os.WriteFile(filepath.Join(c.workspace, "earlier", "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if text, failed := c.call(t, ReadName, map[string]string{"path": "earlier/main.go"}); failed || text != "\"earlier/main.go\", 13 bytes, sha256 df1d036cbbf3, page 1 of 1:\npackage main\n" {
		t.Errorf("read %q, failed %v", text, failed)
	}
	if err := os.WriteFile(filepath.Join(c.workspace, "empty"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if text := c.done(t, ReadName, in{"path": "empty"}); text != "\"empty\", 0 bytes, sha256 e3b0c44298fc, page 1 of 1:\n" {
		t.Errorf("an empty file is read as %q", text)
	}
	if err := os.WriteFile(filepath.Join(c.outside, "secret"), []byte("key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(c.outside, "secret"), filepath.Join(c.workspace, "secret")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(c.workspace, "earlier"), filepath.Join(c.workspace, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.workspace, "binary"), []byte{0x7f, 'E', 'L', 'F', 0}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.workspace, "large"), make([]byte, ReadLimit+1), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, why := range map[string]string{
		"../outside/secret": "no path inside the workspace",
		"/etc/passwd":       "no path inside the workspace",
		"secret":            "is a link",
		"alias/main.go":     "is a link",
		"earlier":           "is not a file",
		"binary":            "is not text",
		"large":             "more than the",
		"none":              "no such file",
	} {
		c.refused(t, ReadName, map[string]string{"path": path}, why)
	}
	// With no workspace yet, nothing is read.
	if err := os.RemoveAll(c.workspace); err != nil {
		t.Fatal(err)
	}
	c.refused(t, ReadName, map[string]string{"path": "main.go"}, "the workspace is empty")
}

func TestRunRefused(t *testing.T) {
	c := newCourse(t, "lesson-1")
	if err := os.Symlink(c.outside, filepath.Join(c.workspace, "out")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.workspace, "lesson-1", "main.go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, in := range []struct {
		command []string
		dir     string
		why     string
	}{
		{[]string{"rm", "-rf", "."}, "lesson-1", "not on the teacher's list"},
		{[]string{"sh", "-c", "go test"}, "lesson-1", "not on the teacher's list"},
		{[]string{"go", "test", "-exec=/bin/sh", "."}, "lesson-1", "takes no flag"},
		{[]string{"go", "test", "../earlier"}, "lesson-1", "inside the folder it runs in"},
		{[]string{"go", "test", "."}, "../outside", "no path inside the workspace"},
		{[]string{"go", "test", "."}, c.outside, "no path inside the workspace"},
		{[]string{"go", "test", "."}, "out", "is a link"},
		{[]string{"go", "test", "."}, "lesson-1/main.go", "is not a folder"},
		{[]string{"go", "test", "."}, "none", "no such file"},
		// The lesson's folder in another case: on a disk that does not tell cases apart, as macOS's
		// does not, the lesson's folder itself, whose run a verdict, comparing as written, would not
		// take.
		{[]string{"go", "test", "."}, "Lesson-1", "the open lesson's folder, \"lesson-1\", in another case"},
		{[]string{"go", "test", "."}, "LESSON-1/sub", "the open lesson's folder, \"lesson-1\", in another case"},
	} {
		c.refused(t, RunName, map[string]any{"command": in.command, "dir": in.dir}, in.why)
	}
	c.refused(t, RunName, map[string]any{"command": "go test .", "dir": "lesson-1"}, "command")
	c.refused(t, RunName, map[string]any{"command": []string{}, "dir": "lesson-1"}, "command")
}

// TestWriteRefusesTheSettingsOfTheIDE: write_file writes nothing code-server reads as a setting of
// the learner's IDE — a file under .vscode/, in any case, or a *.code-workspace —, and writes a file
// of a name like them that is none.
func TestWriteRefusesTheSettingsOfTheIDE(t *testing.T) {
	c := newCourse(t, "lesson-1")
	for _, path := range []string{
		"lesson-1/.vscode/settings.json",
		"lesson-1/.vscode/tasks.json",
		"lesson-1/sub/.VSCode/launch.json",
		"lesson-1/x.code-workspace",
		"lesson-1/sub/X.Code-Workspace",
	} {
		c.refused(t, WriteName, map[string]string{"path": path, "content": "{}"}, "a setting of the learner's IDE")
	}
	if _, err := os.Stat(filepath.Join(c.workspace, "lesson-1", ".vscode")); err == nil {
		t.Error("a folder .vscode was made")
	}
	for _, path := range []string{"lesson-1/vscode/settings.json", "lesson-1/.vscode", "lesson-1/code-workspace.md"} {
		if text, failed := c.call(t, WriteName, map[string]string{"path": path, "content": "x"}); failed {
			t.Errorf("%s: %s", path, text)
		}
	}
}

// TestRun: run gives the course's container the command, in its folder, and says how it ended under
// an id of its own, which the state keeps; a command that timed out is said so.
func TestRun(t *testing.T) {
	c := newCourse(t, "lesson-1")
	if err := os.MkdirAll(filepath.Join(c.workspace, "lesson-1", "racy"), 0o700); err != nil {
		t.Fatal(err)
	}
	runID := regexp.MustCompile(`^Run (run-[0-9a-f]{16}): `)

	c.container.result = container.Result{Code: 1, Output: "WARNING: DATA RACE\nFAIL\n"}
	text, failed := c.call(t, RunName, map[string]any{"command": []string{"go", "test", "-race", "-count=1", "./racy"}, "dir": "lesson-1/./"})
	if failed || !strings.HasSuffix(text, ": go test -race -count=1 ./racy exited with code 1. Its output:\nWARNING: DATA RACE\nFAIL\n") {
		t.Fatalf("a race: %s", text)
	}
	m := runID.FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no id: %s", text)
	}
	if run, ok := c.state.Ran(m[1]); !ok || run != (Run{ID: m[1], Dir: "lesson-1", Code: 1}) {
		t.Errorf("the run kept: %+v, %v", run, ok)
	}
	if got := c.container.commands(); !slices.Equal(got, []string{"lesson-1: go test -race -count=1 ./racy"}) {
		t.Errorf("the container ran %q", got)
	}

	c.container.result = container.Result{Code: 137, TimedOut: true}
	text, failed = c.call(t, RunName, map[string]any{"command": []string{"go", "test", "."}, "dir": "."})
	if failed || !strings.HasSuffix(text, ": go test . was killed at its limit of 2m0s, with no output.") {
		t.Fatalf("a run past its limit: %s", text)
	}
	m2 := runID.FindStringSubmatch(text)
	if m2 == nil || m2[1] == m[1] {
		t.Fatalf("the second run's id: %s", text)
	}
	if run, ok := c.state.Ran(m2[1]); !ok || run.Dir != "." || !run.TimedOut {
		t.Errorf("the run past its limit kept: %+v, %v", run, ok)
	}

	// The list says that a command only reads: the run keeps it, for the verdict.
	c.container.result = container.Result{Output: "package sync\n"}
	text, failed = c.call(t, RunName, map[string]any{"command": []string{"go", "doc", "sync"}, "dir": "lesson-1"})
	m3 := runID.FindStringSubmatch(text)
	if failed || m3 == nil {
		t.Fatalf("a run that reads: %s", text)
	}
	if run, ok := c.state.Ran(m3[1]); !ok || run != (Run{ID: m3[1], Dir: "lesson-1", Reads: true}) {
		t.Errorf("the run that reads kept: %+v, %v", run, ok)
	}
	if _, ok := c.state.Ran("run-0000000000000000"); ok {
		t.Error("a run that never was is kept")
	}
}

// TestRunThatDidNotRun: a run the container refused — no image, a container that crashed — or one
// with no container at all is the tool's refusal, with why, and no run is kept.
func TestRunThatDidNotRun(t *testing.T) {
	c := newCourse(t, "lesson-1")
	c.container.err = &container.NotReadyError{State: image.State{State: image.NotBuilt}}
	c.refused(t, RunName, map[string]any{"command": []string{"go", "test", "."}, "dir": "lesson-1"}, "the course's environment is not built yet")
	c.refused(t, RunName, map[string]any{"command": []string{"go", "test", "."}, "dir": "lesson-1"}, "judged by reading it")

	c.state.env.Exec = nil
	c.refused(t, RunName, map[string]any{"command": []string{"go", "test", "."}, "dir": "lesson-1"}, "no container to run it in")
	if len(c.state.runs) != 0 {
		t.Errorf("runs kept: %v", c.state.runs)
	}
}

func TestSaid(t *testing.T) {
	long := container.Result{Code: 1, Output: strings.Repeat("x", container.OutputLimit), Truncated: true}
	if got := said("run-0", []string{"go", "vet"}, "2m0s", container.Result{Output: long.Output}); !strings.HasPrefix(got, "Run run-0: go vet exited with code 0. Its output:\n") {
		t.Errorf("all of an output of the size kept: %.100q", got)
	}
	if got := said("run-1", []string{"go", "vet", "."}, "2m0s", long); !strings.HasPrefix(got, "Run run-1: go vet . exited with code 1. The last 16384 bytes of its output:\n") {
		t.Errorf("got %.100q", got)
	}
	// The most of an output that is kept, though JSON writes each of its bytes as two, is a result an
	// engine gives whole.
	if n := jsonSize(t, said("run-1", []string{"go", "vet", "."}, "2m0s", container.Result{Output: strings.Repeat("\"\n", container.OutputLimit/2), Truncated: true})); n > provider.ResultLimit {
		t.Errorf("a run's result has %d bytes as JSON", n)
	}
	if got := said("run-2", []string{"go", "vet"}, "2m0s", container.Result{}); got != "Run run-2: go vet exited with code 0, with no output." {
		t.Errorf("got %q", got)
	}
	if got := said("run-3", []string{"go", "vet"}, "2m0s", container.Result{Output: "\xff"}); !strings.HasSuffix(got, "Its output:\n�") {
		t.Errorf("got %q", got)
	}
}

// TestCheckRun: what gradus's own API checks of a command of gradus mcp, again, before the
// container runs it — the list, a folder of the workspace, no link —, and the folder it gives.
func TestCheckRun(t *testing.T) {
	c := newCourse(t, "lesson-1")
	if err := os.Symlink(c.outside, filepath.Join(c.workspace, "out")); err != nil {
		t.Fatal(err)
	}
	if dir, err := CheckRun(c.workspace, commands, RunInput{Command: []string{"go", "vet", "."}, Dir: "lesson-1/./sub/.."}); err != nil || dir != "lesson-1" {
		t.Errorf("CheckRun = %q, %v", dir, err)
	}
	for _, in := range []RunInput{
		{Command: []string{"sh", "-c", "id"}, Dir: "lesson-1"},
		{Command: []string{"go", "vet", "."}, Dir: "../outside"},
		{Command: []string{"go", "vet", "."}, Dir: "out"},
		{Command: []string{"go", "vet", "."}, Dir: "none"},
	} {
		if _, err := CheckRun(c.workspace, commands, in); err == nil {
			t.Errorf("CheckRun took %+v", in)
		}
	}
	if _, err := CheckRun(filepath.Join(c.outside, "none"), commands, RunInput{Command: []string{"go", "vet", "."}, Dir: "."}); err == nil ||
		!strings.Contains(err.Error(), "the workspace is empty") {
		t.Errorf("with no workspace: %v", err)
	}
}

// TestRunEndsWithTheCall: a run ends with the context its tool is run in, the call's, and the model
// is told so.
func TestRunEndsWithTheCall(t *testing.T) {
	c := newCourse(t, "lesson-1")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	text, failed := c.tools[RunName].Run(ctx, json.RawMessage(`{"command":["go","vet","."],"dir":"lesson-1"}`))
	if !failed || !strings.Contains(text, context.Canceled.Error()) {
		t.Errorf("a run in a context that ended: %q, %v", text, failed)
	}
}

func TestWithin(t *testing.T) {
	for _, c := range []struct {
		dir, path string
		in        bool
	}{
		{"lesson-1", "lesson-1/a", true},
		{"lesson-1/", "lesson-1/a/b", true},
		{"lesson-1", "lesson-1", false},
		{"lesson-1", "lesson-10/a", false},
		{"lesson-1", "a", false},
	} {
		if got := Within(c.dir, c.path); got != c.in {
			t.Errorf("Within(%q, %q) = %v", c.dir, c.path, got)
		}
	}
}

func TestInAnotherCase(t *testing.T) {
	for _, c := range []struct {
		dir, path string
		another   bool
	}{
		{"lessons/one", "Lessons/One", true},
		{"lessons/one", "LESSONS/one/sub", true},
		{"lessons/one", "lessons/one", false},
		{"lessons/one", "lessons/one/Sub", false},
		{"lessons/one", "Lessons", false},
		{"lessons/one", "Lessons/Two", false},
		{"lessons/one", "earlier", false},
	} {
		if got := inAnotherCase(c.dir, filepath.FromSlash(c.path)); got != c.another {
			t.Errorf("inAnotherCase(%q, %q) = %v", c.dir, c.path, got)
		}
	}
}

func TestNewID(t *testing.T) {
	a, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := newID()
	if a == b || len(a) != len("run-")+16 {
		t.Errorf("ids %q, %q", a, b)
	}
}

func TestMakeDir(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	// The workspace is made by the first lesson, and the folders on the way with it.
	got, err := MakeDir(workspace, "lessons/./01-counter/")
	if err != nil || got != "lessons/01-counter" {
		t.Fatalf("MakeDir = %q, %v", got, err)
	}
	if info, err := os.Stat(filepath.Join(workspace, "lessons", "01-counter")); err != nil || !info.IsDir() {
		t.Fatalf("the folder is not made: %v", err)
	}
	if err := os.Symlink(root, filepath.Join(workspace, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ dir, why string }{
		{"lessons/01-counter", "there already"},
		{"lessons", "there already"},
		{"file", "there already"},
		{"../outside", "no path inside the workspace"},
		{"/abs", "no path inside the workspace"},
		{".", "not the workspace itself"},
		{"link/x", "is a link"},
		{"link", "is a link"},
		{"file/x", ""},
	} {
		if _, err := MakeDir(workspace, c.dir); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("MakeDir(%q) = %v, want it refused with %q", c.dir, err, c.why)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "x")); err == nil {
		t.Error("a folder was made through the link")
	}
	if _, err := MakeDir(filepath.Join(root, "file-as-workspace\x00"), "a"); err == nil {
		t.Error("a workspace that cannot be made")
	}
}

func TestWriteAsksTheLessonAtEachWrite(t *testing.T) {
	root := t.TempDir()
	var lesson string
	state := New(Env{Workspace: root, Lesson: func() string { return lesson }})
	write := state.Tools()[0]
	input := json.RawMessage(`{"path": "a/f.go", "content": "package a"}`)
	if text, failed := write.Run(context.Background(), input); !failed || !strings.Contains(text, "no lesson is open") {
		t.Fatalf("before the lesson: %q, %v", text, failed)
	}
	lesson = "a"
	if text, failed := write.Run(context.Background(), input); failed {
		t.Fatalf("once the lesson is open: %q", text)
	}
	lesson = "b"
	if text, failed := write.Run(context.Background(), input); !failed || !strings.Contains(text, "outside the open lesson's folder") {
		t.Fatalf("once another lesson is open: %q, %v", text, failed)
	}
	if text, failed := New(Env{Workspace: root}).Tools()[0].Run(context.Background(), input); !failed || !strings.Contains(text, "no lesson is open") {
		t.Fatalf("with no Lesson: %q, %v", text, failed)
	}
}

// A course with no command to run — its kit has none, or it has no kit — has no run: the model
// reads the learner's files, and its verdicts are judged (DECISIONS.md, entry 41).
func TestACourseWithNoCommandHasNoRun(t *testing.T) {
	names := func(env Env) []string {
		var out []string
		for _, tool := range New(env).Tools() {
			out = append(out, tool.Name)
		}
		return out
	}
	if got := names(Env{Workspace: t.TempDir()}); !slices.Equal(got, []string{WriteName, ReadName}) {
		t.Errorf("with no command the tools are %v", got)
	}
	if got := names(Env{Workspace: t.TempDir(), Commands: commands}); !slices.Equal(got, []string{WriteName, ReadName, RunName}) {
		t.Errorf("with the commands the tools are %v", got)
	}
}
