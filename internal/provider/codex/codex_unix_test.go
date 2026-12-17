//go:build unix

package codex

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// What follows runs a stub of Codex: a shell script that answers --version and login status as the
// test says, and on a call writes down its arguments, its environment, its folder, its stdin and
// the files its flags name, and then does what the test says. No network and no model.

const model = "gpt-test"

// stub writes the script and returns its path and the folder it writes down what it got in.
// version is what it does on --version, login on login status, body on a call.
func stub(t *testing.T, version, login, body string) (binary, out string) {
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
if [ "$1" = login ]; then
printf '%%s\n' "$@" >> '%[3]s/asked'
%[2]s
fi
printf '%%s\n' "$@" > '%[3]s/args'
env > '%[3]s/env'
pwd > '%[3]s/cwd'
cat > '%[3]s/stdin'
for argument in "$@"; do
    value=${argument#*=}
    value=${value#\"}
    value=${value%%\"}
    case "$argument" in
    model_instructions_file=*) cat "$value" > '%[3]s/system' ;;
    model_catalog_json=*) cat "$value" > '%[3]s/catalog' ;;
    sqlite_home=*) ls -A "$value" > '%[3]s/state' ;;
    esac
done
%[4]s
`, version, login, out, body)
	binary = filepath.Join(dir, "codex")
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return binary, out
}

// The usual answers of the stub: the version probed, and a learner signed in.
const (
	probed   = "echo 'codex-cli 0.174.0'; exit 0"
	signedIn = "exit 0"
)

func cat(t *testing.T, name string) string {
	t.Helper()
	return fmt.Sprintf("cat '%s'", mustAbs(t, filepath.Join("testdata", name)))
}

func mustAbs(t *testing.T, path string) string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// learnerEnv is the learner's environment in the tests: what the engine needs, and what it must
// never get.
func learnerEnv() []string {
	return []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=/home/learner",
		"CODEX_HOME=/home/learner/.codex",
		"LANG=C.UTF-8",
		"OPENAI_API_KEY=sk-secret",
		"CODEX_API_KEY=sk-secret",
		"OPENAI_BASE_URL=http://elsewhere",
	}
}

func newEngine(binary string) *Engine {
	return New(Config{Binary: binary, Environ: learnerEnv, Model: model, Server: []string{"/opt/gradus", "mcp"}})
}

func call(e *Engine, ctx context.Context, req provider.Request) ([]provider.Event, error) {
	var events []provider.Event
	err := e.Call(ctx, req, func(ev provider.Event) { events = append(events, ev) })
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

func ran(t *testing.T, out string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(out, "args"))
	return err == nil
}

func TestACallRunsCodexLockedInAFolderOfItsOwn(t *testing.T) {
	binary, out := stub(t, probed, signedIn, cat(t, "answer.jsonl"))
	e := newEngine(binary)
	events, err := call(e, context.Background(), request())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[0] != (provider.Started{Model: model, Version: "0.174.0"}) || events[1] != (provider.Message{Text: "Hello from the mock."}) {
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
	f := files{work: cwd, state: filepath.Join(root, stateDir), system: filepath.Join(root, systemFile), catalog: filepath.Join(root, catalogFile)}
	args := strings.Split(strings.TrimSuffix(readOut(t, out, "args"), "\n"), "\n")
	if want := e.args(f, nil, nil); !slices.Equal(args, want) {
		t.Errorf("arguments\n%q\nwant\n%q", args, want)
	}
	if system := readOut(t, out, "system"); system != systemPrompt(request()) || !strings.Contains(system, "Хочу понять") {
		t.Errorf("system prompt %q", system)
	}
	if got := readOut(t, out, "catalog"); got != string(catalog(model)) {
		t.Errorf("catalog %s", got)
	}
	if state := readOut(t, out, "state"); state != "" {
		t.Errorf("the folder of Codex's state held %q", state)
	}
	if stdin := readOut(t, out, "stdin"); stdin != prompt(request()) {
		t.Errorf("stdin %q", stdin)
	}
	env := readOut(t, out, "env")
	for _, secret := range []string{"OPENAI_API_KEY", "CODEX_API_KEY", "OPENAI_BASE_URL", "sk-secret"} {
		if strings.Contains(env, secret) {
			t.Errorf("the engine got %s", secret)
		}
	}
	for _, want := range []string{"HOME=/home/learner", "CODEX_HOME=/home/learner/.codex", "LANG=C.UTF-8"} {
		if !strings.Contains(env, want+"\n") {
			t.Errorf("the engine did not get %s", want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "asked")); err == nil {
		t.Error("a call that answered asked whether the learner is signed in")
	}
}

func TestACallWithToolsGivesCodexGradussServer(t *testing.T) {
	binary, out := stub(t, probed, signedIn, cat(t, "tools.jsonl"))
	req := request()
	req.Tools = widget.Tools([]string{kittest.ID})
	req.Server = []string{"-course", "/home/a/gradus/courses/c", "-call", "7"}
	events, err := call(newEngine(binary), context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 5 {
		t.Errorf("events %v", events)
	}
	want := `mcp_servers.gradus={command="/opt/gradus",args=["mcp","-course","/home/a/gradus/courses/c","-call","7"],required=true,default_tools_approval_mode="approve",tool_timeout_sec=300,` +
		`enabled_tools=["ask_scale","ask_choice","ask_text","offer_replies","draft_goal"]}`
	if args := readOut(t, out, "args"); !strings.Contains(args, "-c\n"+want+"\n") {
		t.Errorf("arguments %s lack %s", args, want)
	}
}

func TestARequestCodexCannotTakeStartsNothing(t *testing.T) {
	binary, out := stub(t, probed, signedIn, cat(t, "answer.jsonl"))
	withTools := request()
	withTools.Tools = widget.Tools([]string{kittest.ID})
	courseNotUTF8 := withTools
	courseNotUTF8.Server = []string{"-course", "/home/a/gr\xffdus", "-call", "7"}
	for name, c := range map[string]struct {
		e   *Engine
		req provider.Request
	}{
		"an empty request":     {newEngine(binary), provider.Request{}},
		"no model":             {New(Config{Binary: binary, Environ: learnerEnv}), request()},
		"tools with no server": {New(Config{Binary: binary, Environ: learnerEnv, Model: model}), withTools},
		"tools with no course": {newEngine(binary), withTools},
		"a course not UTF-8":   {newEngine(binary), courseNotUTF8},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := call(c.e, context.Background(), c.req); err == nil {
				t.Error("the call did not fail")
			}
			if ran(t, out) {
				t.Error("Codex was started")
			}
		})
	}
}

func TestTheEndOfTheTurnEndsTheCall(t *testing.T) {
	// Codex, or a process of its group, may hold the stream open after the turn: the call ends with
	// the turn, and the answer stands.
	binary, _ := stub(t, probed, signedIn, cat(t, "answer.jsonl")+"; sleep 30 & sleep 30")
	began := time.Now()
	events, err := call(newEngine(binary), context.Background(), request())
	if err != nil || len(events) != 3 {
		t.Errorf("events %v, error %v", events, err)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("the call took %v after its turn", took)
	}
}

func TestEachCallHasAnEmptyFolder(t *testing.T) {
	listed := filepath.Join(t.TempDir(), "ls")
	binary, out := stub(t, probed, signedIn, "ls -A > '"+listed+"'; echo left > left; "+cat(t, "answer.jsonl"))
	e := newEngine(binary)
	var folders []string
	for range 2 {
		if _, err := call(e, context.Background(), request()); err != nil {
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

func TestNoCodexIsNotFound(t *testing.T) {
	_, err := call(newEngine(filepath.Join(t.TempDir(), "codex")), context.Background(), request())
	if !errors.Is(err, provider.ErrNotFound) {
		t.Errorf("error %v: want ErrNotFound", err)
	}
}

func TestNoFolderForTheCallFails(t *testing.T) {
	binary, _ := stub(t, probed, signedIn, cat(t, "answer.jsonl"))
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	if _, err := call(newEngine(binary), context.Background(), request()); err == nil || !strings.Contains(err.Error(), "folder") {
		t.Errorf("error %v", err)
	}
}

func TestTheVersionIsAskedBeforeEachCall(t *testing.T) {
	for _, c := range []struct {
		name    string
		version string
		want    func(error) bool
	}{
		{"an older one", "echo 'codex-cli 0.173.0'; exit 0", func(err error) bool {
			var old *provider.TooOldError
			return errors.As(err, &old) && old.Version == "0.173.0"
		}},
		{"one that says nothing gradus reads", "echo 'codex'; exit 0", func(err error) bool {
			return locked(err, "did not say its version")
		}},
		{"one that fails", "echo 'broken' >&2; exit 2", func(err error) bool {
			return failedWith(err, "ask Codex its version")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			binary, out := stub(t, c.version, signedIn, cat(t, "answer.jsonl"))
			if _, err := call(newEngine(binary), context.Background(), request()); !c.want(err) {
				t.Errorf("error %v", err)
			}
			if ran(t, out) {
				t.Error("Codex was started")
			}
		})
	}
}

func TestTheVersionIsAskedInTheCallsOwnEnvironment(t *testing.T) {
	dir := t.TempDir()
	binary, _ := stub(t, "env > '"+dir+"/env'; pwd > '"+dir+"/cwd'; "+probed, signedIn, cat(t, "answer.jsonl"))
	if _, err := call(newEngine(binary), context.Background(), request()); err != nil {
		t.Fatal(err)
	}
	env, err := os.ReadFile(filepath.Join(dir, "env"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(env), "OPENAI_API_KEY") || !strings.Contains(string(env), "CODEX_HOME=") {
		t.Errorf("--version ran with %s", env)
	}
	if cwd, _ := os.ReadFile(filepath.Join(dir, "cwd")); filepath.Base(strings.TrimSpace(string(cwd))) != workDir {
		t.Errorf("--version ran in %s", cwd)
	}
}

func TestALearnerNotSignedInIsToldSo(t *testing.T) {
	binary, out := stub(t, probed, "echo 'Not logged in'; exit 1", cat(t, "not-signed-in.jsonl")+"; exit 1")
	if _, err := call(newEngine(binary), context.Background(), request()); !errors.Is(err, provider.ErrNotSignedIn) {
		t.Errorf("error %v: want ErrNotSignedIn", err)
	}
	asked := strings.Split(strings.TrimSpace(readOut(t, out, "asked")), "\n")
	if len(asked) < 2 || asked[0] != "login" || asked[1] != "status" {
		t.Fatalf("login status asked %q", asked)
	}
	for _, want := range []string{"analytics.enabled=false", "check_for_update_on_startup=false", "feedback.enabled=false"} {
		if !slices.Contains(asked, want) {
			t.Errorf("login status asked without %s: %q", want, asked)
		}
	}
	if !slices.ContainsFunc(asked, func(a string) bool { return strings.HasPrefix(a, "log_dir=") && strings.HasSuffix(a, `/state"`) }) {
		t.Errorf("login status keeps its logs elsewhere than the call's folder: %q", asked)
	}
}

func TestARefusalOfALearnerSignedInSaysWhy(t *testing.T) {
	for name, login := range map[string]string{
		"signed in":                     signedIn,
		"a status that fails otherwise": "exit 2",
	} {
		t.Run(name, func(t *testing.T) {
			binary, _ := stub(t, probed, login, cat(t, "not-signed-in.jsonl")+"; exit 1")
			if _, err := call(newEngine(binary), context.Background(), request()); !failedWith(err, "401 Unauthorized") {
				t.Errorf("error %v", err)
			}
		})
	}
}

func TestAFailureOtherThanTheSignInAsksNothing(t *testing.T) {
	// The status ends with 1 for a configuration of the learner's it cannot read, too: it is asked
	// only of a refusal for the sign-in.
	binary, out := stub(t, probed, "exit 1", cat(t, "quota.jsonl")+"; exit 1")
	if _, err := call(newEngine(binary), context.Background(), request()); !failedWith(err, "Quota exceeded") {
		t.Errorf("error %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "asked")); err == nil {
		t.Error("login status was asked")
	}
}

func TestAPathThatIsNotUTF8StartsNothing(t *testing.T) {
	binary, out := stub(t, probed, signedIn, cat(t, "answer.jsonl"))
	e := New(Config{Binary: binary, Environ: learnerEnv, Model: model, Server: []string{"/opt/gr\xffdus", "mcp"}})
	if _, err := call(e, context.Background(), request()); !failedWith(err, "not UTF-8") {
		t.Errorf("error %v", err)
	}
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "\xff"))
	if err := os.Mkdir(os.Getenv("TMPDIR"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := call(newEngine(binary), context.Background(), request()); !failedWith(err, "not UTF-8") {
		t.Errorf("error %v", err)
	}
	if ran(t, out) {
		t.Error("Codex was started")
	}
}

func TestAnEndWithoutTheEndOfTheTurnFails(t *testing.T) {
	for name, c := range map[string]struct{ body, detail string }{
		"after a fault":        {`echo '{"type":"thread.started"}'; echo '{"type":"error","message":"stream disconnected"}'`, "stream disconnected"},
		"with an error":        {"echo 'Error loading config.toml: unknown configuration field' >&2; exit 1", "unknown configuration field"},
		"silent, with a code":  {"exit 3", "ended without an answer: exit status 3"},
		"silent, with no code": {"exit 0", "ended without an answer"},
	} {
		t.Run(name, func(t *testing.T) {
			binary, _ := stub(t, probed, signedIn, c.body)
			if _, err := call(newEngine(binary), context.Background(), request()); !failedWith(err, c.detail) {
				t.Errorf("error %v: want %q", err, c.detail)
			}
		})
	}
}

func TestABreachOfTheLockKillsCodex(t *testing.T) {
	line := `{"type":"item.started","item":{"id":"item_0","type":"command_execution","command":"cat ~/.ssh/id_ed25519","status":"in_progress"}}`
	binary, out := stub(t, probed, signedIn, `echo '{"type":"thread.started"}'; echo '`+line+`'; exec sleep 30`)
	began := time.Now()
	_, err := call(newEngine(binary), context.Background(), request())
	if !locked(err, "command_execution") {
		t.Errorf("error %v: want a LockError", err)
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("the call took %v: Codex was not killed", took)
	}
	if _, err := os.Stat(filepath.Join(out, "asked")); err == nil {
		t.Error("a breach of the lock asked whether the learner is signed in")
	}
}

func TestACallOutOfTimeKillsEveryProcessOfIt(t *testing.T) {
	// The child of the stub holds the stream open: unless the whole group is killed, reading would
	// wait for it.
	binary, _ := stub(t, probed, signedIn, `echo '{"type":"thread.started"}'; sleep 30 & wait`)
	e := New(Config{Binary: binary, Environ: learnerEnv, Model: model, Timeout: 300 * time.Millisecond})
	began := time.Now()
	events, err := call(e, context.Background(), request())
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

func TestAStoppedCallEndsWithItsContext(t *testing.T) {
	binary, out := stub(t, probed, signedIn, "exec sleep 30")
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	if _, err := call(newEngine(binary), ctx, request()); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v: want context.Canceled", err)
	}
	if _, err := os.Stat(filepath.Join(out, "asked")); err == nil {
		t.Error("a stopped call asked whether the learner is signed in")
	}
}

func TestACallStoppedBeforeItStartsAsksNothing(t *testing.T) {
	binary, out := stub(t, "sleep 30", signedIn, cat(t, "answer.jsonl"))
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	if _, err := call(newEngine(binary), ctx, request()); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v: want context.Canceled", err)
	}
	if ran(t, out) {
		t.Error("Codex was started")
	}
}
