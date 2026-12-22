//go:build unix

package claudecode

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// What follows runs a stub of Claude Code: a shell script that writes down its arguments, its
// environment, its folder and its stdin, and then does what the test says. No network and no
// model.

// stub writes the script and returns its path and the folder it writes down what it got in.
// version is what it says to --version; body is what it does on a call.
func stub(t *testing.T, version, body string) (binary, out string) {
	t.Helper()
	dir := t.TempDir()
	out = filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	script := fmt.Sprintf(`#!/bin/sh
if [ "$1" = --version ]; then
%s
fi
printf '%%s\n' "$@" > '%[2]s/args'
env > '%[2]s/env'
pwd > '%[2]s/cwd'
cat > '%[2]s/stdin'
previous=
for argument in "$@"; do
    if [ "$previous" = --system-prompt-file ]; then cat "$argument" > '%[2]s/system'; fi
    if [ "$previous" = --mcp-config ]; then cat "$argument" > '%[2]s/mcp'; fi
    previous=$argument
done
%[3]s
`, version, out, body)
	binary = filepath.Join(dir, "claude")
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return binary, out
}

// catFixture is a body of the stub that writes the fixture of testdata/ as its stream.
func catFixture(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("cat '%s'", path)
}

// learnerEnv is the learner's environment in the tests: what the engine needs, and what it must
// never get.
func learnerEnv() []string {
	return []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=/home/learner",
		"LANG=C.UTF-8",
		"ANTHROPIC_API_KEY=sk-ant-secret",
		"ANTHROPIC_BASE_URL=http://elsewhere",
		"CLAUDE_CODE_OAUTH_TOKEN=token",
	}
}

func newEngine(binary string) *Engine {
	return New(Config{Binary: binary, Environ: learnerEnv})
}

func request() provider.Request {
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	return provider.Request{
		System: "You are a tutor.",
		// The learner's request is settled: the system prompt gives it, and stdin the rest.
		Turns: []provider.Turn{
			{By: provider.Learner, At: at, Text: "Хочу понять конкурентность в Go."},
			{By: provider.Gradus, At: at, Text: "The route: none yet."},
		},
		Settled: 1,
		Now:     at,
	}
}

func call(e *Engine, ctx context.Context) ([]provider.Event, error) {
	var events []provider.Event
	err := e.Call(ctx, request(), func(ev provider.Event) { events = append(events, ev) })
	return events, err
}

func readOut(t *testing.T, out, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(out, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestACallRunsClaudeCodeLockedInAFolderOfItsOwn(t *testing.T) {
	binary, out := stub(t, "exit 1", catFixture(t, "answer.jsonl"))
	e := newEngine(binary)
	events, err := call(e, context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 5 || events[1] != (provider.Delta{Text: "Привет!"}) {
		t.Errorf("events %v", events)
	}

	cwd := strings.TrimSpace(readOut(t, out, "cwd"))
	root := filepath.Dir(cwd)
	if filepath.Base(cwd) != workDir || !strings.HasPrefix(filepath.Base(root), "gradus-engine-") {
		t.Errorf("the engine ran in %s", cwd)
	}
	if _, err := os.Stat(root); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder of the call is still there: %v", err)
	}

	args := strings.Split(strings.TrimSuffix(readOut(t, out, "args"), "\n"), "\n")
	if want := e.args(filepath.Join(root, systemFile), "", nil); !slices.Equal(args, want) {
		t.Errorf("arguments\n%q\nwant\n%q", args, want)
	}
	if system := readOut(t, out, "system"); system != systemPrompt(request()) || !strings.Contains(system, "Хочу понять") {
		t.Errorf("system prompt %q", system)
	}
	if stdin := readOut(t, out, "stdin"); stdin != prompt(request()) {
		t.Errorf("stdin %q", stdin)
	}
	env := readOut(t, out, "env")
	for _, secret := range []string{"ANTHROPIC_API_KEY", "ANTHROPIC_BASE_URL", "CLAUDE_CODE_OAUTH_TOKEN", "sk-ant-secret"} {
		if strings.Contains(env, secret) {
			t.Errorf("the engine got %s", secret)
		}
	}
	for _, want := range append([]string{"HOME=/home/learner", "LANG=C.UTF-8"}, switches...) {
		if !strings.Contains(env, want+"\n") {
			t.Errorf("the engine did not get %s", want)
		}
	}
}

func TestTheResultEndsTheCall(t *testing.T) {
	// Claude Code, or a process of its group, may hold the stream open after the result: the call
	// ends with the result, and the answer stands.
	binary, _ := stub(t, "exit 1", catFixture(t, "answer.jsonl")+"; sleep 30 & sleep 30")
	began := time.Now()
	events, err := call(newEngine(binary), context.Background())
	if err != nil || len(events) != 5 {
		t.Errorf("events %v, error %v", events, err)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("the call took %v after its result", took)
	}
}

func TestAResultStandsOnceTheCallIsStopped(t *testing.T) {
	// The caller's context is done after the result came: the answer the call gave stands.
	binary, _ := stub(t, "exit 1", catFixture(t, "answer.jsonl")+"; exec sleep 30")
	ctx, cancel := context.WithCancel(context.Background())
	err := newEngine(binary).Call(ctx, request(), func(ev provider.Event) {
		if _, ok := ev.(provider.Quota); ok {
			cancel()
		}
	})
	if err != nil {
		t.Errorf("error %v", err)
	}
}

func TestEachCallHasAnEmptyFolder(t *testing.T) {
	// The stub lists its folder, then leaves a file in it, which the next call must not find.
	listed := filepath.Join(t.TempDir(), "ls")
	binary, out := stub(t, "exit 1", "ls -A > '"+listed+"'; echo left > left; "+catFixture(t, "answer.jsonl"))
	e := newEngine(binary)
	var folders []string
	for range 2 {
		if _, err := call(e, context.Background()); err != nil {
			t.Fatal(err)
		}
		folders = append(folders, strings.TrimSpace(readOut(t, out, "cwd")))
		if ls, err := os.ReadFile(listed); err != nil || len(ls) != 0 {
			t.Errorf("the folder of the call held %q (%v)", ls, err)
		}
	}
	if folders[0] == folders[1] {
		t.Errorf("two calls ran in one folder, %s", folders[0])
	}
}

func TestNoClaudeCodeIsNotFound(t *testing.T) {
	_, err := call(newEngine(filepath.Join(t.TempDir(), "claude")), context.Background())
	if !errors.Is(err, provider.ErrNotFound) {
		t.Errorf("error %v: want ErrNotFound", err)
	}
}

func TestAClaudeCodeThatDoesNotStartFails(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(binary, []byte("#!/no/such/shell\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := call(newEngine(binary), context.Background()); !failedWith(err, "start Claude Code") {
		t.Errorf("error %v", err)
	}
}

func TestNoFolderForTheCallFails(t *testing.T) {
	binary, _ := stub(t, "exit 1", catFixture(t, "answer.jsonl"))
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	if _, err := call(newEngine(binary), context.Background()); err == nil || !strings.Contains(err.Error(), "folder") {
		t.Errorf("error %v", err)
	}
}

func TestARequestThatLacksSomethingStartsNothing(t *testing.T) {
	binary, out := stub(t, "exit 1", catFixture(t, "answer.jsonl"))
	err := newEngine(binary).Call(context.Background(), provider.Request{}, func(provider.Event) {})
	if err == nil {
		t.Fatal("an empty request was called")
	}
	if _, err := os.Stat(filepath.Join(out, "args")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("Claude Code was started")
	}
}

func TestNoSignInIsSaidByTheCall(t *testing.T) {
	binary, _ := stub(t, "exit 1", catFixture(t, "not-signed-in.jsonl")+"; exit 1")
	if _, err := call(newEngine(binary), context.Background()); !errors.Is(err, provider.ErrNotSignedIn) {
		t.Errorf("error %v: want ErrNotSignedIn", err)
	}
}

func TestABreachOfTheLockKillsClaudeCode(t *testing.T) {
	line := `{"type":"system","subtype":"init","claude_code_version":"2.1.331","tools":["Bash"],"mcp_servers":[],"plugins":[]}`
	binary, _ := stub(t, "exit 1", "echo '"+line+"'; exec sleep 30")
	began := time.Now()
	_, err := call(newEngine(binary), context.Background())
	var lock *provider.LockError
	if !errors.As(err, &lock) {
		t.Errorf("error %v: want a LockError", err)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("the call took %v: Claude Code was not killed", took)
	}
}

func TestACallOutOfTimeKillsEveryProcessOfIt(t *testing.T) {
	// The child of the stub holds the stream open: unless the whole group is killed, reading would
	// wait for it.
	binary, _ := stub(t, "exit 1", "head -n 1 '"+mustAbs(t, "testdata/answer.jsonl")+"'; sleep 30 & wait")
	e := New(Config{Binary: binary, Environ: learnerEnv, Timeout: 300 * time.Millisecond})
	began := time.Now()
	events, err := call(e, context.Background())
	if !errors.Is(err, provider.ErrTimeout) {
		t.Errorf("error %v: want ErrTimeout", err)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("the call took %v", took)
	}
	if len(events) != 1 {
		t.Errorf("events %v: want Started", events)
	}
}

func TestACallLeftByAChildOutsideTheGroupStillEnds(t *testing.T) {
	// A child in a session of its own is not killed with the group, and keeps the stream open.
	binary, _ := stub(t, "exit 1", "setsid sleep 3 & sleep 30")
	if _, err := os.Stat("/usr/bin/setsid"); err != nil {
		t.Skip("no setsid here")
	}
	saved := waitDelay
	waitDelay = 200 * time.Millisecond
	t.Cleanup(func() { waitDelay = saved })
	e := New(Config{Binary: binary, Environ: learnerEnv, Timeout: 300 * time.Millisecond})
	began := time.Now()
	if _, err := call(e, context.Background()); !errors.Is(err, provider.ErrTimeout) {
		t.Errorf("error %v: want ErrTimeout", err)
	}
	if took := time.Since(began); took > waitDelay+3*time.Second {
		t.Errorf("the call took %v", took)
	}
}

func mustAbs(t *testing.T, path string) string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func TestAStoppedCallEndsWithItsContext(t *testing.T) {
	binary, _ := stub(t, "exit 1", "exec sleep 30")
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	if _, err := call(newEngine(binary), ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v: want context.Canceled", err)
	}
}

func TestAFailureBeforeInitAsksTheVersion(t *testing.T) {
	failing := "echo \"error: unknown option '--permission-prompts'\" >&2; exit 1"
	for _, c := range []struct {
		name    string
		version string
		want    func(error) bool
	}{
		{"an older one", "echo '2.1.200 (Claude Code)'; exit 0", func(err error) bool {
			var old *provider.TooOldError
			return errors.As(err, &old) && old.Version == "2.1.200 (Claude Code)\n"
		}},
		{"one gradus takes", "echo '2.1.331 (Claude Code)'; exit 0", func(err error) bool {
			return failedWith(err, "unknown option '--permission-prompts'")
		}},
		{"one that does not say", "exit 1", func(err error) bool {
			return failedWith(err, "unknown option")
		}},
		{"one that says nothing gradus reads", "echo 'Claude Code'; exit 0", func(err error) bool {
			return failedWith(err, "unknown option")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			binary, _ := stub(t, c.version, failing)
			if _, err := call(newEngine(binary), context.Background()); !c.want(err) {
				t.Errorf("error %v", err)
			}
		})
	}
}

func TestAnEndWithoutAResultFails(t *testing.T) {
	for name, body := range map[string]string{
		"after init":           "head -n 3 '" + mustAbs(t, "testdata/answer.jsonl") + "'",
		"silent, with a code":  "exit 3",
		"silent, with no code": "exit 0",
	} {
		t.Run(name, func(t *testing.T) {
			binary, _ := stub(t, "echo 2.1.331; exit 0", body)
			_, err := call(newEngine(binary), context.Background())
			if !failedWith(err, "ended without an answer") {
				t.Errorf("error %v", err)
			}
		})
	}
}

func TestTheVersionIsAskedInTheFoldersOwnEnvironment(t *testing.T) {
	dir := t.TempDir()
	binary, _ := stub(t, "env > '"+dir+"/env'; echo 2.1.331; exit 0", "exit 1")
	if _, err := call(newEngine(binary), context.Background()); err == nil {
		t.Fatal("the call did not fail")
	}
	env, err := os.ReadFile(filepath.Join(dir, "env"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(env), "ANTHROPIC_API_KEY") || !strings.Contains(string(env), "DISABLE_TELEMETRY=1") {
		t.Errorf("--version ran with %s", env)
	}
}

func TestEventsComeAsTheyAreWritten(t *testing.T) {
	// The second piece of text is written only once the first has reached the test.
	dir := t.TempDir()
	first := `{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"one"}}}`
	second := strings.Replace(first, "one", "two", 1)
	body := "head -n 1 '" + mustAbs(t, "testdata/answer.jsonl") + "'; echo '" + first + "'; " +
		"while [ ! -f '" + dir + "/seen' ]; do sleep 0.01; done; echo '" + second + "'; " +
		"echo '{\"type\":\"assistant\",\"message\":{\"content\":[{\"type\":\"text\",\"text\":\"onetwo\"}]}}'; " +
		"tail -n 1 '" + mustAbs(t, "testdata/answer.jsonl") + "'"
	binary, _ := stub(t, "exit 1", body)
	var texts []string
	err := newEngine(binary).Call(context.Background(), request(), func(ev provider.Event) {
		if d, ok := ev.(provider.Delta); ok {
			texts = append(texts, d.Text)
			if err := os.WriteFile(filepath.Join(dir, "seen"), nil, 0o600); err != nil {
				t.Error(err)
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(texts, []string{"one", "two"}) {
		t.Errorf("texts %v", texts)
	}
}

// TestProbe calls the real Claude Code of the machine, signed in or not: it is run by hand, with
// GRADUS_CLAUDE_PROBE=1, and spends a little of the subscription.
func TestProbe(t *testing.T) {
	if os.Getenv("GRADUS_CLAUDE_PROBE") != "1" {
		t.Skip("set GRADUS_CLAUDE_PROBE=1 to call the real Claude Code")
	}
	t.Run("signed in", func(t *testing.T) {
		req := request()
		req.System = "-You are a tutor. Answer in one short sentence."
		var events []provider.Event
		err := New(Config{}).Call(context.Background(), req, func(ev provider.Event) {
			events = append(events, ev)
			t.Logf("%T %+v", ev, ev)
		})
		if err != nil {
			t.Fatal(err)
		}
		kinds := map[string]bool{}
		for _, ev := range events {
			kinds[fmt.Sprintf("%T", ev)] = true
		}
		for _, want := range []string{"provider.Started", "provider.Delta", "provider.Message"} {
			if !kinds[want] {
				t.Errorf("no %s", want)
			}
		}
	})
	t.Run("not signed in", func(t *testing.T) {
		environ := func() []string {
			return []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "LANG=C.UTF-8"}
		}
		err := New(Config{Environ: environ}).Call(context.Background(), request(), func(ev provider.Event) {
			t.Logf("%T %+v", ev, ev)
		})
		if !errors.Is(err, provider.ErrNotSignedIn) {
			t.Errorf("error %v: want ErrNotSignedIn", err)
		}
	})
}
