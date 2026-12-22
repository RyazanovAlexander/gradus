//go:build unix

package claudecode

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// withTools is the request with the tools of the chat, and one call of a tool and its result in
// its conversation.
func withTools() provider.Request {
	req := request()
	at := req.Turns[0].At
	req.Tools = widget.Tools([]string{kittest.ID})
	req.Server = []string{"-course", "/home/a/gradus/courses/c", "-call", "7"}
	req.Turns = append(req.Turns,
		provider.Turn{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t3", Name: widget.Text, Input: json.RawMessage(`{"title":"Зачем?"}`)}},
		provider.Turn{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t3", Text: "shown"}},
	)
	return req
}

func TestACallWithToolsGivesClaudeCodeGradussServer(t *testing.T) {
	listed := filepath.Join(t.TempDir(), "ls")
	binary, out := stub(t, "exit 1", "ls -A > '"+listed+"'; "+catFixture(t, "tools.jsonl"))
	e := New(Config{Binary: binary, Environ: learnerEnv, Server: []string{"/opt/gradus", "mcp"}})
	req := withTools()
	var events []provider.Event
	if err := e.Call(context.Background(), req, func(ev provider.Event) { events = append(events, ev) }); err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, ev := range without(events) {
		switch ev.(type) {
		case provider.ToolUse:
			kinds = append(kinds, "use")
		case provider.ToolResult:
			kinds = append(kinds, "result")
		case provider.Message:
			kinds = append(kinds, "message")
		}
	}
	if !slices.Equal(kinds, []string{"use", "result", "message"}) {
		t.Errorf("events %v", events)
	}

	root := filepath.Dir(strings.TrimSpace(readOut(t, out, "cwd")))
	args := strings.Split(strings.TrimSuffix(readOut(t, out, "args"), "\n"), "\n")
	want := e.args(filepath.Join(root, systemFile), filepath.Join(root, mcpFile), names(req.Tools))
	if !slices.Equal(args, want) {
		t.Errorf("arguments\n%q\nwant\n%q", args, want)
	}
	if got := readOut(t, out, "mcp"); got != string(mcpConfig(append([]string{"/opt/gradus", "mcp"}, req.Server...))) || !strings.Contains(got, `"args":["mcp","-course","/home/a/gradus/courses/c","-call","7"]`) {
		t.Errorf("the configuration of the server %s", got)
	}
	if ls, err := os.ReadFile(listed); err != nil || len(ls) != 0 {
		t.Errorf("the folder Claude Code runs in held %q (%v)", ls, err)
	}
	if stdin := readOut(t, out, "stdin"); stdin != prompt(req) || !strings.Contains(stdin, `"tool":{"id":"t3","name":"mcp__gradus__ask_text"`) {
		t.Errorf("stdin %q", stdin)
	}
}

func TestACallWithToolsAndNoServerStartsNothing(t *testing.T) {
	binary, out := stub(t, "exit 1", catFixture(t, "tools.jsonl"))
	err := newEngine(binary).Call(context.Background(), withTools(), func(provider.Event) {})
	if !failedWith(err, "no command of gradus's MCP server") {
		t.Errorf("error %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "args")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("Claude Code was started")
	}
}

func TestACallWithToolsIsStoppedByAnInitWithoutGradussServer(t *testing.T) {
	binary, _ := stub(t, "exit 1", catFixture(t, "answer.jsonl"))
	e := New(Config{Binary: binary, Environ: learnerEnv, Server: []string{"/opt/gradus", "mcp"}})
	err := e.Call(context.Background(), withTools(), func(provider.Event) {})
	var lock *provider.LockError
	if !errors.As(err, &lock) || !strings.Contains(lock.Reason, "did not start gradus's MCP server") {
		t.Errorf("error %v: want a LockError", err)
	}
}

// TestProbeWithTools calls the real Claude Code of the machine, signed in, with gradus's MCP
// server built from cmd/gradus: it is run by hand, with GRADUS_CLAUDE_PROBE=1, and spends a little
// of the subscription. The build of the interface, web/dist/, has to be there.
func TestProbeWithTools(t *testing.T) {
	if os.Getenv("GRADUS_CLAUDE_PROBE") != "1" {
		t.Skip("set GRADUS_CLAUDE_PROBE=1 to call the real Claude Code")
	}
	gradus := filepath.Join(t.TempDir(), "gradus")
	build := exec.Command("go", "build", "-o", gradus, "github.com/RyazanovAlexander/gradus/cmd/gradus")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build gradus: %v\n%s", err, out)
	}
	req := request()
	req.System = "You are a tutor. In this turn call the tool ask_text once, then write one short sentence."
	req.Tools = widget.Tools([]string{kittest.ID})
	req.Server = []string{"-course", "/home/a/gradus/courses/c", "-call", "7"}
	var events []provider.Event
	err := New(Config{Server: []string{gradus, "mcp"}}).Call(context.Background(), req, func(ev provider.Event) {
		events = append(events, ev)
		t.Logf("%T %+v", ev, ev)
	})
	if err != nil {
		t.Fatal(err)
	}
	var use *provider.ToolUse
	for _, ev := range events {
		switch ev := ev.(type) {
		case provider.ToolUse:
			use = &ev
		case provider.ToolResult:
			if use == nil || ev.ID != use.ID {
				t.Errorf("a result %+v of no call before it", ev)
			}
		}
	}
	if use == nil || use.Name != widget.Text {
		t.Errorf("no call of %s", widget.Text)
	}
}

func TestACallWithToolsAndAServerOfNoProgramStartsNothing(t *testing.T) {
	binary, out := stub(t, "exit 1", catFixture(t, "tools.jsonl"))
	e := New(Config{Binary: binary, Environ: learnerEnv, Server: []string{"", "mcp"}})
	if err := e.Call(context.Background(), withTools(), func(provider.Event) {}); !failedWith(err, "no command of gradus's MCP server") {
		t.Errorf("error %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "args")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("Claude Code was started")
	}
}

// A call with tools whose request names no course and call, or names them by a path that is not
// UTF-8, which the configuration of JSON would change, starts nothing.
func TestACallWithToolsAndNoCourseForTheServerStartsNothing(t *testing.T) {
	binary, out := stub(t, "exit 1", catFixture(t, "tools.jsonl"))
	e := New(Config{Binary: binary, Environ: learnerEnv, Server: []string{"/opt/gradus", "mcp"}})
	none := withTools()
	none.Server = nil
	if err := e.Call(context.Background(), none, func(provider.Event) {}); !failedWith(err, "given no course and call") {
		t.Errorf("error %v", err)
	}
	notUTF8 := withTools()
	notUTF8.Server = []string{"-course", "/home/a/gr\xffdus", "-call", "7"}
	if err := e.Call(context.Background(), notUTF8, func(provider.Event) {}); !failedWith(err, "not UTF-8") {
		t.Errorf("error %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "args")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("Claude Code was started")
	}
}
