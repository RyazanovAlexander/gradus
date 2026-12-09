package workspace

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/sandbox"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// TestMain makes the test binary the sandbox's helper too, as gradus's own program is.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == sandbox.Command {
		os.Exit(sandbox.Main(os.Args[2:]))
	}
	os.Exit(m.Run())
}

// course is a course's folder with a workspace and a cache beside it, and the state of a call on
// them with a lesson open in lesson-1/.
type course struct {
	workspace, cache, outside string
	state                     *State
	tools                     map[string]provider.Tool
}

func newCourse(t *testing.T, lesson string) course {
	t.Helper()
	root := t.TempDir()
	c := course{
		workspace: filepath.Join(root, "workspace"),
		cache:     filepath.Join(root, "cache"),
		outside:   filepath.Join(root, "outside"),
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
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c.state = New(Env{Workspace: c.workspace, Lesson: func() string { return lesson }, Cache: c.cache, Self: self, Commands: teacher.Commands})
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
	if text, failed := c.call(t, ReadName, map[string]string{"path": "lesson-1/limit.go"}); failed || text != limit {
		t.Errorf("read back %d bytes, failed %v", len(text), failed)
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
	if text, failed := c.call(t, ReadName, map[string]string{"path": "earlier/main.go"}); failed || text != "package main\n" {
		t.Errorf("read %q, failed %v", text, failed)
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

// TestRunWithNoSandbox: where there is no sandbox, run refuses, and says to judge by reading.
func TestRunWithNoSandbox(t *testing.T) {
	saved := available
	available = func() error { return fmt.Errorf("%w: none here", sandbox.ErrNone) }
	t.Cleanup(func() { available = saved })
	c := newCourse(t, "lesson-1")
	c.refused(t, RunName, map[string]any{"command": []string{"go", "test", "."}, "dir": "lesson-1"}, "judged by reading")
}

func TestRunWithNoCache(t *testing.T) {
	needSandbox(t)
	c := newCourse(t, "lesson-1")
	c.state.env.Cache = ""
	c.refused(t, RunName, map[string]any{"command": []string{"go", "vet", "."}, "dir": "lesson-1"}, "no cache")
}

// The fixture of a lesson: a test with a mutex, which also fails if it sees the learner's key or
// home, and, apart, one with a race.
const (
	goMod    = "module lesson\n\ngo 1.27\n"
	safeTest = `package lesson

import (
	"os"
	"sync"
	"testing"
)

func TestCounter(t *testing.T) {
	for _, name := range []string{"GRADUS_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN"} {
		if v := os.Getenv(name); v != "" {
			t.Fatalf("%s is seen: %q", name, v)
		}
	}
	if _, err := os.ReadDir(os.Getenv("LEARNER_HOME")); err == nil && os.Getenv("LEARNER_HOME") != "" {
		t.Fatal("the learner's home is read")
	}
	var mu sync.Mutex
	n := 0
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { mu.Lock(); n++; mu.Unlock() })
	}
	wg.Wait()
	if n != 8 {
		t.Fatal(n)
	}
}
`
	racyTest = `package racy

import (
	"sync"
	"testing"
)

func TestCounter(t *testing.T) {
	n := 0
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { n++ })
	}
	wg.Wait()
}
`
)

// TestRun writes a lesson's task with write_file and runs go test -race on it in the sandbox: the
// learner's key and home are not seen, a correct solution passes, a race is found, and each run
// is kept under its id.
func TestRun(t *testing.T) {
	needSandbox(t)
	t.Setenv("GRADUS_API_KEY", "the learner's key")
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "the learner's token")
	c := newCourse(t, "lesson-1")
	t.Setenv("LEARNER_HOME", c.outside)
	for path, content := range map[string]string{
		"lesson-1/go.mod":               goMod,
		"lesson-1/counter_test.go":      safeTest,
		"lesson-1/racy/counter_test.go": racyTest,
	} {
		if text, failed := c.call(t, WriteName, map[string]string{"path": path, "content": content}); failed {
			t.Fatal(text)
		}
	}
	runID := regexp.MustCompile(`^Run (run-[0-9a-f]{16}): `)

	text, failed := c.call(t, RunName, map[string]any{"command": []string{"go", "test", "-race", "-count=1", "."}, "dir": "lesson-1"})
	if failed || !strings.Contains(text, "exited with code 0") {
		t.Fatalf("a correct solution: %s", text)
	}
	// Go's telemetry is off in the sandbox: its child, which the sandbox forbids, says nothing into
	// the output the model and the learner read.
	if strings.Contains(text, "telemetry") {
		t.Errorf("the run speaks of telemetry: %s", text)
	}
	m := runID.FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no id: %s", text)
	}
	if run, ok := c.state.Ran(m[1]); !ok || run.Code != 0 || run.Dir != "lesson-1" || run.TimedOut {
		t.Errorf("the run kept: %+v, %v", run, ok)
	}

	text, failed = c.call(t, RunName, map[string]any{"command": []string{"go", "test", "-race", "-count=1", "./racy"}, "dir": "lesson-1"})
	if failed || strings.Contains(text, "exited with code 0") || !strings.Contains(text, "DATA RACE") {
		t.Fatalf("a race: %s", text)
	}
	if m2 := runID.FindStringSubmatch(text); m2 == nil || m2[1] == m[1] {
		t.Errorf("the second run's id: %s", text)
	}
	if _, ok := c.state.Ran("run-0000000000000000"); ok {
		t.Error("a run that never was is kept")
	}
	if entries, _ := os.ReadDir(c.outside); len(entries) > 0 {
		t.Errorf("written outside: %v", entries)
	}
}

// TestRunLimit: a command past the teacher's limit is killed, and the result says so.
func TestRunLimit(t *testing.T) {
	needSandbox(t)
	c := newCourse(t, "lesson-1")
	c.state.env.Commands.Limit = 3 * time.Second
	for path, content := range map[string]string{
		"lesson-1/go.mod":       goMod,
		"lesson-1/main_test.go": "package lesson\n\nimport \"testing\"\n\nfunc TestForever(t *testing.T) { select {} }\n",
	} {
		if text, failed := c.call(t, WriteName, map[string]string{"path": path, "content": content}); failed {
			t.Fatal(text)
		}
	}
	text, failed := c.call(t, RunName, map[string]any{"command": []string{"go", "test", "-timeout=1h", "."}, "dir": "lesson-1"})
	if failed || !strings.Contains(text, "was killed at its limit of 3s") {
		t.Errorf("got %q", text)
	}
}

func TestSaid(t *testing.T) {
	long := sandbox.Result{Code: 1, Output: []byte(strings.Repeat("x", sandbox.OutputLimit)), Truncated: true}
	if got := said("run-0", []string{"go", "vet"}, "2m0s", sandbox.Result{Output: long.Output}); !strings.HasPrefix(got, "Run run-0: go vet exited with code 0. Its output:\n") {
		t.Errorf("all of an output of the size kept: %.100q", got)
	}
	if got := said("run-1", []string{"go", "vet", "."}, "2m0s", long); !strings.HasPrefix(got, "Run run-1: go vet . exited with code 1. The last 16384 bytes of its output:\n") {
		t.Errorf("got %.100q", got)
	}
	if got := said("run-2", []string{"go", "vet"}, "2m0s", sandbox.Result{}); got != "Run run-2: go vet exited with code 0, with no output." {
		t.Errorf("got %q", got)
	}
	if got := said("run-3", []string{"go", "vet"}, "2m0s", sandbox.Result{Output: []byte{0xff}}); !strings.HasSuffix(got, "Its output:\n�") {
		t.Errorf("got %q", got)
	}
}

func TestToolchain(t *testing.T) {
	root, err := toolchain(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "bin", "go")); err != nil {
		t.Errorf("the toolchain %s has no bin/go: %v", root, err)
	}
	// A go the model could have built, in the workspace, is never taken.
	if _, err := toolchain(filepath.Dir(root), t.TempDir()); err == nil {
		t.Error("a toolchain inside the workspace is taken")
	}
	// Nor when the workspace is named through a link.
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Dir(root), link); err != nil {
		t.Fatal(err)
	}
	if _, err := toolchain(t.TempDir(), link); err == nil {
		t.Error("a toolchain inside the cache, named through a link, is taken")
	}
	if _, err := toolchain(filepath.Join(t.TempDir(), "none"), t.TempDir()); err == nil {
		t.Error("a workspace that is not there")
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := toolchain(t.TempDir(), t.TempDir()); err == nil {
		t.Error("a go not on the PATH is found")
	}
}

func TestGoEnv(t *testing.T) {
	cache := t.TempDir()
	env, err := goEnv("/go", cache)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(env, "\n")
	for _, want := range []string{"GOPROXY=off", "GOTOOLCHAIN=local", "GOENV=off", "GOROOT=/go", "HOME=" + filepath.Join(cache, "home")} {
		if !strings.Contains(joined, want) {
			t.Errorf("no %s in %q", want, env)
		}
	}
	if _, err := os.Stat(filepath.Join(cache, "tmp")); err != nil {
		t.Error(err)
	}
	// Go's telemetry is off where go looks for its mode on this OS.
	home := filepath.Join(cache, "home")
	if !strings.Contains(joined, "XDG_CONFIG_HOME="+filepath.Join(home, ".config")) {
		t.Errorf("no XDG_CONFIG_HOME in the home: %q", env)
	}
	if mode, err := os.ReadFile(filepath.Join(goConfigDir(runtime.GOOS, home), "go", "telemetry", "mode")); err != nil || strings.TrimSpace(string(mode)) != "off" {
		t.Errorf("the mode of Go's telemetry: %q, %v", mode, err)
	}
	if got := goConfigDir("darwin", "/h"); got != "/h/Library/Application Support" {
		t.Errorf("on macOS go looks in %s", got)
	}
	if _, err := goEnv("/go", filepath.Join(cache, "tmp", "x\x00")); err == nil {
		t.Error("a cache that cannot be made")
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

// needSandbox skips a test where there is no sandbox, saying why; with GRADUS_SANDBOX_REQUIRED
// set, as CI sets it on macOS, it fails it.
func needSandbox(t *testing.T) {
	t.Helper()
	if err := sandbox.Available(); err != nil {
		if os.Getenv("GRADUS_SANDBOX_REQUIRED") != "" {
			t.Fatalf("no sandbox here: %v", err)
		}
		t.Skipf("no sandbox here: %v", err)
	}
}

// TestRunEndsWithTheCall: a run ends with the context its tool is run in, the call's, and the model
// is told so.
func TestRunEndsWithTheCall(t *testing.T) {
	needSandbox(t)
	c := newCourse(t, "lesson-1")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	text, failed := c.tools[RunName].Run(ctx, json.RawMessage(`{"command":["go","vet","."],"dir":"lesson-1"}`))
	if !failed || !strings.Contains(text, "context canceled") {
		t.Errorf("a run in a context that ended: %q, %v", text, failed)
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

// TestGoEnvFollowsNoLink: a command of the sandbox may leave links in the cache, and gradus turns
// telemetry off with the learner's rights. A link that leads out of the cache writes nothing
// there: the file of the mode is replaced, not written through, and a folder that is a link out
// refuses the run.
func TestGoEnvFollowsNoLink(t *testing.T) {
	outside := t.TempDir()
	learners := filepath.Join(outside, "authorized_keys")
	if err := os.WriteFile(learners, []byte("the learner's\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	dir := filepath.Join(goConfigDir(runtime.GOOS, filepath.Join(cache, "home")), "go", "telemetry")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	mode := filepath.Join(dir, "mode")
	if err := os.Symlink(learners, mode); err != nil {
		t.Fatal(err)
	}
	if _, err := goEnv("/go", cache); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(learners); string(data) != "the learner's\n" {
		t.Errorf("the learner's file was written through the link: %q", data)
	}
	if info, err := os.Lstat(mode); err != nil || !info.Mode().IsRegular() {
		t.Errorf("the mode is not a file of its own: %v, %v", info, err)
	}

	cache = t.TempDir()
	home := filepath.Join(cache, "home")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(goConfigDir(runtime.GOOS, home))); err != nil {
		t.Fatal(err)
	}
	if _, err := goEnv("/go", cache); err == nil {
		t.Error("a folder of the cache that leads out of it is taken")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 1 {
		t.Errorf("written outside the cache: %v", entries)
	}
}

// TestGoEnvLeavesTheModeThatIsOff: a mode that says off is not written again, so a go that reads
// it while another run starts never reads it cut short.
func TestGoEnvLeavesTheModeThatIsOff(t *testing.T) {
	cache := t.TempDir()
	if _, err := goEnv("/go", cache); err != nil {
		t.Fatal(err)
	}
	mode := filepath.Join(goConfigDir(runtime.GOOS, filepath.Join(cache, "home")), "go", "telemetry", "mode")
	before, err := os.Stat(mode)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := goEnv("/go", cache); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(mode)
	if err != nil || !os.SameFile(before, after) {
		t.Errorf("the mode was replaced: %v", err)
	}
	if err := os.WriteFile(mode, []byte("local"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := goEnv("/go", cache); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(mode); string(data) != telemetryMode {
		t.Errorf("a mode turned back on stays %q", data)
	}
	if entries, _ := os.ReadDir(filepath.Dir(mode)); len(entries) != 1 {
		t.Errorf("a temporary file is left: %v", entries)
	}
}
