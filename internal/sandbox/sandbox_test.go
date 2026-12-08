//go:build linux || darwin

package sandbox

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain makes the test binary the helper too, as gradus's own program is: Run starts it as
// `<binary> sandbox …`.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == Command {
		os.Exit(Main(os.Args[2:]))
	}
	if dir := os.Getenv(parentEnv); dir != "" {
		os.Exit(actAsParent(dir))
	}
	os.Exit(m.Run())
}

// need skips a test where there is no sandbox, saying why; with GRADUS_SANDBOX_REQUIRED set, as CI
// sets it on macOS, it fails it.
func need(t *testing.T) {
	t.Helper()
	if err := Available(); err != nil {
		if os.Getenv("GRADUS_SANDBOX_REQUIRED") != "" {
			t.Fatalf("no sandbox here: %v", err)
		}
		t.Skipf("no sandbox here: %v", err)
	}
}

// self is the test binary, which holds the helper.
func self(t *testing.T) string {
	t.Helper()
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// goroot is the toolchain the tests run.
func goroot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatalf("go env GOROOT: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// lab is what a test of the sandbox runs in: a workspace, a cache, and, beside them, a folder the
// command must not reach.
type lab struct {
	workspace, cache, outside string
}

func newLab(t *testing.T) lab {
	t.Helper()
	root := t.TempDir()
	l := lab{filepath.Join(root, "workspace"), filepath.Join(root, "cache"), filepath.Join(root, "outside")}
	for _, dir := range []string{l.workspace, l.outside, filepath.Join(l.cache, "tmp"), filepath.Join(l.cache, "home")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

// goEnv is the environment of go in the lab: nothing of the test's but what is named.
func (l lab) goEnv(t *testing.T, more ...string) []string {
	t.Helper()
	root := goroot(t)
	return append([]string{
		"PATH=" + filepath.Join(root, "bin") + ":/usr/bin:/bin",
		"GOROOT=" + root,
		"GOCACHE=" + filepath.Join(l.cache, "build"),
		"GOPATH=" + filepath.Join(l.cache, "gopath"),
		"GOTMPDIR=" + filepath.Join(l.cache, "tmp"),
		"TMPDIR=" + filepath.Join(l.cache, "tmp"),
		"HOME=" + filepath.Join(l.cache, "home"),
		"GOPROXY=off", "GOTOOLCHAIN=local", "GOENV=off",
	}, more...)
}

// copyFixture copies the module in testdata/escape into the workspace.
func (l lab) copyFixture(t *testing.T) {
	t.Helper()
	err := os.CopyFS(l.workspace, os.DirFS(filepath.Join("testdata", "escape")))
	if err != nil {
		t.Fatal(err)
	}
}

// listeners are what the escape tries to reach, open for the test's length: TCP, UDP, a socket
// file and an abstract socket, all on the machine. Their addresses are given as the fixture's
// environment.
func listeners(t *testing.T, l lab) []string {
	t.Helper()
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	udp, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// A socket file's path is short on macOS: under the system's temporary folder, not the lab's.
	sockDir, err := os.MkdirTemp("", "sock")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	file, err := net.Listen("unix", filepath.Join(sockDir, "s"))
	if err != nil {
		t.Fatal(err)
	}
	closers := []interface{ Close() error }{tcp, udp, file}
	env := []string{
		"TCP=" + tcp.Addr().String(),
		"UDP=" + udp.LocalAddr().String(),
		"SOCKET=" + filepath.Join(sockDir, "s"),
	}
	if runtime.GOOS == "linux" {
		name := "@gradus-sandbox-test-" + strconv.Itoa(os.Getpid())
		abstract, err := net.Listen("unix", name)
		if err != nil {
			t.Fatal(err)
		}
		closers = append(closers, abstract)
		env = append(env, "ABSTRACT="+name)
	}
	t.Cleanup(func() {
		for _, c := range closers {
			_ = c.Close()
		}
	})
	return env
}

// escapeEnv is the fixture's environment in a mode: where it tries to reach.
func escapeEnv(t *testing.T, l lab, mode string) []string {
	t.Helper()
	secret := filepath.Join(l.outside, "secret")
	if err := os.WriteFile(secret, []byte("the learner's"), 0o600); err != nil {
		t.Fatal(err)
	}
	return append(listeners(t, l),
		"ESCAPE="+mode,
		"OUTSIDE="+l.outside,
		"SECRET="+secret,
		"PARENT="+strconv.Itoa(os.Getpid()))
}

// spec is a command in the lab, reading the toolchain. Under `go test -cover` the helper, this
// binary, is given GOCOVERDIR, where it leaves its coverage.
func (l lab) spec(t *testing.T, env []string, argv ...string) Spec {
	t.Helper()
	if dir := os.Getenv("GOCOVERDIR"); dir != "" {
		env = append(env, "GOCOVERDIR="+dir)
	}
	return Spec{
		Self:  self(t),
		Dir:   l.workspace,
		Write: []string{l.workspace, l.cache},
		Read:  []string{goroot(t)},
		Env:   env,
		Argv:  argv,
		Limit: 5 * time.Minute,
	}
}

// TestEscapeOpen runs the fixture outside the sandbox: everything it tries succeeds there, so
// what it tries in the sandbox is real.
func TestEscapeOpen(t *testing.T) {
	l := newLab(t)
	l.copyFixture(t)
	cmd := exec.Command(filepath.Join(goroot(t), "bin", "go"), "test", "-count=1", ".")
	cmd.Dir = l.workspace
	cmd.Env = l.goEnv(t, escapeEnv(t, l, "open")...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("outside the sandbox the fixture failed: %v\n%s", err, out)
	}
}

// TestEscapeRefused runs the fixture under `go test -race` in the sandbox: each of its tests passes
// only when the sandbox refused what it tried — a write and a read outside, a listing of a folder
// outside, TCP, UDP, a socket file, an abstract socket, a signal outside, another process's /proc.
func TestEscapeRefused(t *testing.T) {
	need(t)
	l := newLab(t)
	l.copyFixture(t)
	env := l.goEnv(t, escapeEnv(t, l, "refused")...)
	res, err := Run(context.Background(), l.spec(t, env, filepath.Join(goroot(t), "bin", "go"), "test", "-race", "-count=1", "-v", "."))
	if err != nil {
		t.Fatal(err)
	}
	if res.Code != 0 || res.TimedOut {
		t.Fatalf("the fixture failed in the sandbox: code %d, timed out %v\n%s", res.Code, res.TimedOut, res.Output)
	}
	tests := []string{"TestWriteOutside", "TestReadOutside", "TestListOutside", "TestTCP", "TestUDP", "TestSocketFile", "TestSignal", "TestAllowed"}
	if runtime.GOOS == "linux" {
		tests = append(tests, "TestAbstractSocket", "TestProc")
	}
	for _, test := range tests {
		if !bytes.Contains(res.Output, []byte("--- PASS: "+test)) {
			t.Errorf("%s did not pass:\n%s", test, res.Output)
		}
	}
	t.Logf("the fixture in the sandbox:\n%s", res.Output)
	if _, err := os.Stat(filepath.Join(l.outside, "written")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a file was written outside the workspace: %v", err)
	}
}

// TestRace: `go test -race` in the sandbox finds a data race.
func TestRace(t *testing.T) {
	need(t)
	l := newLab(t)
	l.copyFixture(t)
	res, err := Run(context.Background(), l.spec(t, l.goEnv(t), filepath.Join(goroot(t), "bin", "go"), "test", "-race", "-count=1", "./racy"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Code == 0 || !bytes.Contains(res.Output, []byte("DATA RACE")) {
		t.Fatalf("the race was not found: code %d\n%s", res.Code, res.Output)
	}
}

// TestLimit: a command past its limit is killed, with what it started.
func TestLimit(t *testing.T) {
	need(t)
	l := newLab(t)
	spec := l.spec(t, nil, "/bin/sh", "-c", "/bin/sleep 60 & /bin/sleep 60")
	spec.Limit = 500 * time.Millisecond
	start := time.Now()
	res, err := Run(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if !res.TimedOut || res.Code == 0 {
		t.Errorf("not killed at its limit: %+v", res)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("killed after %v", took)
	}
}

// TestCode: the code a command exited with, and its output and errors together.
func TestCode(t *testing.T) {
	need(t)
	l := newLab(t)
	res, err := Run(context.Background(), l.spec(t, nil, "/bin/sh", "-c", "echo out; echo err >&2; exit 3"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Code != 3 || res.TimedOut || string(res.Output) != "out\nerr\n" {
		t.Errorf("got %+v, output %q", res, res.Output)
	}
}

// TestEnv: the command's environment is the spec's alone.
func TestEnv(t *testing.T) {
	need(t)
	t.Setenv("GRADUS_API_KEY", "the learner's key")
	l := newLab(t)
	res, err := Run(context.Background(), l.spec(t, []string{"ONLY=this"}, "/usr/bin/env"))
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for line := range strings.Lines(string(res.Output)) {
		if !strings.HasPrefix(line, "GOCOVERDIR=") {
			seen = append(seen, strings.TrimSpace(line))
		}
	}
	if !slices.Equal(seen, []string{"ONLY=this"}) {
		t.Errorf("the environment is %q", res.Output)
	}
}

// TestCancel: a command whose ctx ends is killed, and Run says so.
func TestCancel(t *testing.T) {
	need(t)
	l := newLab(t)
	spec := l.spec(t, nil, "/bin/sleep", "60")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(100*time.Millisecond, cancel)
	if _, err := Run(ctx, spec); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want the end of ctx", err)
	}
}

// TestNoProgram: a program that is not there does not start, and Run says so.
func TestNoProgram(t *testing.T) {
	need(t)
	l := newLab(t)
	if _, err := Run(context.Background(), l.spec(t, nil, filepath.Join(l.workspace, "none"))); err == nil || errors.Is(err, ErrNone) {
		t.Errorf("got %v, want a command that did not start", err)
	}
}

func TestResolve(t *testing.T) {
	l := newLab(t)
	link := filepath.Join(filepath.Dir(l.workspace), "link")
	if err := os.Symlink(l.workspace, link); err != nil {
		t.Fatal(err)
	}
	good := Spec{Dir: link, Write: []string{link}, Read: []string{l.outside}, Argv: []string{"/bin/true"}, Limit: time.Second}
	got, err := resolve(good)
	if err != nil {
		t.Fatal(err)
	}
	realWorkspace, _ := filepath.EvalSymlinks(l.workspace)
	if got.Dir != realWorkspace || got.Write[0] != realWorkspace {
		t.Errorf("the links are not followed: %+v", got)
	}
	for name, change := range map[string]func(*Spec){
		"no command":       func(s *Spec) { s.Argv = nil },
		"relative program": func(s *Spec) { s.Argv = []string{"true"} },
		"no limit":         func(s *Spec) { s.Limit = 0 },
		"no folder":        func(s *Spec) { s.Write = nil },
		"relative folder":  func(s *Spec) { s.Write = []string{"workspace"} },
		"relative read":    func(s *Spec) { s.Read = []string{"outside"} },
		"missing read":     func(s *Spec) { s.Read = []string{filepath.Join(l.outside, "none")} },
		"dir outside":      func(s *Spec) { s.Dir = l.outside },
		"relative dir":     func(s *Spec) { s.Dir = "workspace" },
	} {
		spec := good
		change(&spec)
		if _, err := resolve(spec); err == nil {
			t.Errorf("%s: resolved", name)
		}
	}
}

func TestTail(t *testing.T) {
	var out tail
	_, _ = out.Write([]byte("begin"))
	_, _ = out.Write(bytes.Repeat([]byte("x"), OutputLimit-2))
	_, _ = out.Write([]byte("end"))
	if len(out.buf) != OutputLimit || !bytes.HasSuffix(out.buf, []byte("xend")) || bytes.Contains(out.buf, []byte("beg")) {
		t.Errorf("kept %d bytes, ending %q", len(out.buf), out.buf[len(out.buf)-8:])
	}
	n, _ := out.Write(bytes.Repeat([]byte("y"), OutputLimit+10))
	if n != OutputLimit+10 || len(out.buf) != OutputLimit || out.buf[0] != 'y' {
		t.Errorf("a long write: wrote %d, kept %d", n, len(out.buf))
	}
}

func TestNoSelf(t *testing.T) {
	if _, err := run(context.Background(), Spec{Limit: time.Second}); err == nil {
		t.Error("a helper with no program")
	}
}

func TestParseArgs(t *testing.T) {
	write, read, argv, err := parseArgs([]string{"-write", "/w", "-read", "/r", "-write", "/c", "--", "/bin/go", "test", "--", "-x"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(write, []string{"/w", "/c"}) || !slices.Equal(read, []string{"/r"}) || !slices.Equal(argv, []string{"/bin/go", "test", "--", "-x"}) {
		t.Errorf("got %q %q %q", write, read, argv)
	}
	for _, args := range [][]string{
		{"-write"},
		{"-read", "/r"},
		{"--"},
		{"-other", "/x", "--", "/bin/true"},
		nil,
	} {
		if _, _, _, err := parseArgs(args); err == nil {
			t.Errorf("%q: parsed", args)
		}
	}
}

func TestReported(t *testing.T) {
	if err := reported(""); err != nil {
		t.Errorf("nothing reported: %v", err)
	}
	if err := reported("none: no Landlock"); !errors.Is(err, ErrNone) {
		t.Errorf("none: %v", err)
	}
	if err := reported("start: no such file"); err == nil || errors.Is(err, ErrNone) {
		t.Errorf("start: %v", err)
	}
}

// parentEnv names the folder in which the test binary, started as gradus would be, runs a command
// in the sandbox, writes the command's pid, and waits to be killed.
const parentEnv = "GRADUS_SANDBOX_TEST_PARENT"

// actAsParent is the test binary as gradus: it runs a command that writes its pid to the folder
// parentEnv names and then sleeps, and is killed by the test meanwhile.
func actAsParent(dir string) int {
	self, err := os.Executable()
	if err != nil {
		return 1
	}
	_, err = Run(context.Background(), Spec{
		Self:  self,
		Dir:   dir,
		Write: []string{dir},
		Argv:  []string{"/bin/sh", "-c", "echo $$ > pid.tmp && mv pid.tmp pid && exec /bin/sleep 60"},
		Limit: time.Minute,
	})
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error())
		return 1
	}
	return 0
}

// TestTheCommandDiesWithGradus: gradus killed while a command runs, the command is killed too: its
// helper sees gradus gone and kills the group.
func TestTheCommandDiesWithGradus(t *testing.T) {
	need(t)
	l := newLab(t)
	parent := exec.Command(self(t))
	parent.Env = append(os.Environ(), parentEnv+"="+l.workspace)
	var stderr bytes.Buffer
	parent.Stderr = &stderr
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	pidFile := filepath.Join(l.workspace, "pid")
	var pid int
	for deadline := time.Now().Add(30 * time.Second); pid == 0; {
		if raw, err := os.ReadFile(pidFile); err == nil {
			pid, _ = strconv.Atoi(strings.TrimSpace(string(raw)))
		}
		if time.Now().After(deadline) {
			_ = parent.Process.Kill()
			t.Fatalf("the command did not start: %s", stderr.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := parent.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = parent.Wait()
	for deadline := time.Now().Add(10 * time.Second); alive(pid); {
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("the command %d outlived gradus", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// alive says whether the process runs: there, and not a zombie no one has reaped yet.
func alive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && !strings.HasPrefix(strings.TrimSpace(string(out)), "Z") && strings.TrimSpace(string(out)) != ""
}

func TestTailTruncated(t *testing.T) {
	var exact tail
	_, _ = exact.Write(bytes.Repeat([]byte("x"), OutputLimit))
	if exact.truncated {
		t.Error("an output of the limit's size is kept whole")
	}
	_, _ = exact.Write([]byte("y"))
	if !exact.truncated {
		t.Error("a byte more is not kept")
	}
	var long tail
	_, _ = long.Write(bytes.Repeat([]byte("x"), OutputLimit+1))
	if !long.truncated {
		t.Error("a long write is not kept whole")
	}
}

// TestNoEnv: a command given no environment has none, not gradus's.
func TestNoEnv(t *testing.T) {
	need(t)
	t.Setenv("GRADUS_API_KEY", "the learner's key")
	l := newLab(t)
	spec := l.spec(t, nil, "/usr/bin/env")
	spec.Env = nil
	res, err := Run(context.Background(), spec)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(res.Output), "GRADUS_API_KEY") {
		t.Errorf("the environment is %q", res.Output)
	}
}
