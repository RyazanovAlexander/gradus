package codex

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

var started = provider.Started{Model: "gpt-test", Version: "0.174.0"}

// run reads the lines as a call's stream with the tools of the request, and gives the events it
// emitted, the stream as it ended, and what stopped it, if anything did.
func run(tools []string, lines []string) ([]provider.Event, *stream, error) {
	var events []provider.Event
	s := &stream{emit: func(ev provider.Event) { events = append(events, ev) }, tools: tools, maxCalls: DefaultMaxCalls, started: started}
	err := s.read(strings.NewReader(strings.Join(lines, "\n")))
	return events, s, err
}

// fixture is the lines of a file of testdata/, a stream Codex 0.174.0 wrote.
func fixture(t *testing.T, name string) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

func failedWith(err error, detail string) bool {
	var failed *provider.FailedError
	return errors.As(err, &failed) && strings.Contains(failed.Detail, detail)
}

func locked(err error, reason string) bool {
	var lock *provider.LockError
	return errors.As(err, &lock) && strings.Contains(lock.Reason, reason)
}

var widgets = []string{"ask_text", "draft_goal"}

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

func TestAnAnswerIsTheModelsMessage(t *testing.T) {
	events, s, stopped := run(nil, fixture(t, "answer.jsonl"))
	if stopped != nil || !s.ended || s.err != nil {
		t.Fatalf("stopped %v, ended %v, error %v", stopped, s.ended, s.err)
	}
	if want := []provider.Event{started, provider.Message{Text: "Hello from the mock."}, provider.Usage{Input: 1, Output: 1}}; !reflect.DeepEqual(events, want) {
		t.Errorf("events %#v, want %#v", events, want)
	}
}

func TestACallOfAToolIsItsUseAndItsResult(t *testing.T) {
	events, s, stopped := run(widgets, fixture(t, "tools.jsonl"))
	if stopped != nil || s.err != nil {
		t.Fatalf("stopped %v, error %v", stopped, s.err)
	}
	want := []provider.Event{
		started,
		provider.ToolUse{ID: "item_0", Name: "ask_text", Input: json.RawMessage(`{"title":"What do you know about Go?"}`)},
		provider.ToolResult{ID: "item_0", Text: "The field is shown to the learner. Their answer comes as a later turn of theirs."},
		provider.Message{Text: "Hello from the mock."},
		provider.Usage{Input: 2, Output: 2},
	}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events %#v\nwant %#v", events, want)
	}
}

func TestARefusedInputIsAFailedResult(t *testing.T) {
	events, _, _ := run(widgets, fixture(t, "refused.jsonl"))
	if len(events) != 5 || events[2] != (provider.ToolResult{ID: "item_0", Text: `Nothing is shown: the input has no "subject".`, Failed: true}) {
		t.Errorf("events %#v", events)
	}
}

func TestACallCodexDidNotMakeSaysWhy(t *testing.T) {
	line := `{"type":"item.completed","item":{"id":"item_3","type":"mcp_tool_call","server":"gradus","tool":"ask_text","arguments":{},"result":null,"error":{"message":"MCP tool call requires approval"},"status":"failed"}}`
	events, _, _ := run(widgets, []string{line})
	want := []provider.Event{
		provider.ToolUse{ID: "item_3", Name: "ask_text", Input: json.RawMessage(`{}`)},
		provider.ToolResult{ID: "item_3", Text: "MCP tool call requires approval", Failed: true},
	}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events %#v", events)
	}
}

func TestAnythingButGradussToolsStopsTheCall(t *testing.T) {
	for name, c := range map[string]struct{ line, reason string }{
		"a command":         {`{"type":"item.started","item":{"id":"item_0","type":"command_execution","command":"ls ~","status":"in_progress"}}`, "command_execution"},
		"a change of files": {`{"type":"item.started","item":{"id":"item_0","type":"file_change","changes":[]}}`, "file_change"},
		"a search":          {`{"type":"item.started","item":{"id":"item_0","type":"web_search","query":"q"}}`, "web_search"},
		"a plan":            {`{"type":"item.updated","item":{"id":"item_0","type":"todo_list","items":[]}}`, "todo_list"},
		"another server":    {`{"type":"item.started","item":{"id":"item_0","type":"mcp_tool_call","server":"other","tool":"ask_text","arguments":{}}}`, `ask_text of the server "other"`},
		"a tool not asked":  {`{"type":"item.started","item":{"id":"item_0","type":"mcp_tool_call","server":"gradus","tool":"offer_replies","arguments":{}}}`, "offer_replies"},
		"an item unknown":   {`{"type":"item.completed","item":{"id":"item_0","type":"something_new"}}`, "something_new"},
	} {
		t.Run(name, func(t *testing.T) {
			events, _, stopped := run(widgets, []string{`{"type":"thread.started"}`, c.line, `{"type":"turn.completed"}`})
			if !locked(stopped, c.reason) {
				t.Errorf("stopped %v: want a LockError naming %s", stopped, c.reason)
			}
			if len(events) != 1 {
				t.Errorf("events %v", events)
			}
		})
	}
}

func TestCodexsToolsOfResourcesAreAllowedAndNotGraduss(t *testing.T) {
	events, s, stopped := run(widgets, fixture(t, "resources.jsonl"))
	if stopped != nil || s.err != nil {
		t.Fatalf("stopped %v, error %v", stopped, s.err)
	}
	if want := []provider.Event{started, provider.Message{Text: "Hello from the mock."}, provider.Usage{Input: 2, Output: 2}}; !reflect.DeepEqual(events, want) {
		t.Errorf("events %#v", events)
	}
	if len(s.calls) != 2 {
		t.Errorf("calls counted %v", s.calls)
	}
}

func TestReasoningAndWarningsAreNotTheModelsAnswer(t *testing.T) {
	lines := []string{
		`{"type":"item.completed","item":{"id":"item_0","type":"error","message":"Model metadata not found"}}`,
		`{"type":"item.completed","item":{"id":"item_1","type":"reasoning","text":"thinking"}}`,
		`{"type":"item.completed","item":{"id":"item_2","type":"agent_message","text":"  \n"}}`,
		`{"type":"item.started","item":{"id":"item_3","type":"agent_message","text":""}}`,
		`{"type":"item.completed"}`,
		`{"type":"turn.completed"}`,
	}
	events, s, stopped := run(nil, lines)
	if stopped != nil || len(events) != 0 {
		t.Errorf("stopped %v, events %v", stopped, events)
	}
	if !failedWith(s.err, "no text") {
		t.Errorf("error %v", s.err)
	}
}

func TestTheModelMakesItsCallsAndNoMore(t *testing.T) {
	var lines []string
	for i := range DefaultMaxCalls + 1 {
		id := "item_" + string(rune('a'+i))
		lines = append(lines,
			`{"type":"item.started","item":{"id":"`+id+`","type":"mcp_tool_call","server":"gradus","tool":"ask_text","arguments":{}}}`,
			`{"type":"item.completed","item":{"id":"`+id+`","type":"mcp_tool_call","server":"gradus","tool":"ask_text","arguments":{},"result":{"content":[{"type":"text","text":"shown"}]},"status":"completed"}}`)
	}
	events, _, stopped := run(widgets, lines)
	if !errors.Is(stopped, provider.ErrTurns) {
		t.Errorf("stopped %v: want ErrTurns", stopped)
	}
	uses := 0
	for _, ev := range events {
		if _, ok := ev.(provider.ToolUse); ok {
			uses++
		}
	}
	if uses != DefaultMaxCalls || len(events) != 2*DefaultMaxCalls {
		t.Errorf("%d calls given, %d events", uses, len(events))
	}
}

func TestAFailedTurnSaysWhy(t *testing.T) {
	_, s, _ := run(nil, fixture(t, "quota.jsonl"))
	if !s.ended || !s.turnFailed || !failedWith(s.err, "Quota exceeded") {
		t.Errorf("ended %v, failed %v, error %v", s.ended, s.turnFailed, s.err)
	}
	// A turn that failed with no message of its own is told by the stream's last fault.
	_, s, _ = run(nil, []string{`{"type":"error","message":"stream disconnected"}`, `{"type":"turn.failed"}`})
	if !failedWith(s.err, "stream disconnected") {
		t.Errorf("error %v", s.err)
	}
	_, s, _ = run(nil, []string{`{"type":"turn.failed","error":{"message":""}}`})
	if !failedWith(s.err, "the turn failed") {
		t.Errorf("error %v", s.err)
	}
}

func TestTheFaultsOfTheStreamAreKept(t *testing.T) {
	_, s, _ := run(nil, fixture(t, "not-signed-in.jsonl"))
	if !s.turnFailed || !failedWith(s.err, "401 Unauthorized") || !strings.Contains(s.lastError, "401 Unauthorized") {
		t.Errorf("failed %v, error %v, last %q", s.turnFailed, s.err, s.lastError)
	}
}

func TestALineThatIsNoEventStopsTheCall(t *testing.T) {
	_, _, stopped := run(nil, []string{"Error loading config.toml: unknown configuration field"})
	if !failedWith(stopped, "not an event") {
		t.Errorf("stopped %v", stopped)
	}
}

func TestTheFlagsLockTheEngine(t *testing.T) {
	f := files{work: "/t/work", state: "/t/state", system: "/t/system-prompt.md", catalog: "/t/catalog.json"}
	got := New(Config{Model: "gpt-test"}).args(f, nil, nil)
	want := []string{
		"exec", "--json", "--ephemeral", "--skip-git-repo-check",
		"--ignore-user-config", "--ignore-rules", "--strict-config",
		"--sandbox", "read-only", "-m", "gpt-test",
		"-c", `approval_policy="never"`,
		"-c", `web_search="disabled"`,
		"-c", `model_instructions_file="/t/system-prompt.md"`,
		"-c", `model_catalog_json="/t/catalog.json"`,
		"-c", "include_permissions_instructions=false",
		"-c", "include_apps_instructions=false",
		"-c", "include_collaboration_mode_instructions=false",
		"-c", "include_environment_context=false",
		"-c", "project_doc_max_bytes=0",
		"-c", "skills.bundled.enabled=false",
		"-c", "skills.include_instructions=false",
		"-c", "agents.enabled=false",
		"-c", "tools.experimental_request_user_input.enabled=false",
		"-c", "check_for_update_on_startup=false",
		"-c", "analytics.enabled=false",
		"-c", "feedback.enabled=false",
		"-c", `sqlite_home="/t/state"`,
		"-c", `log_dir="/t/state"`,
	}
	for _, feature := range disabled {
		want = append(want, "--disable", feature)
	}
	want = append(want, "-")
	if !slices.Equal(got, want) {
		t.Errorf("flags\n%q\nwant\n%q", got, want)
	}
	if slices.ContainsFunc(got, func(a string) bool { return strings.HasPrefix(a, "mcp_servers") }) {
		t.Error("a call with no tools is given an MCP server")
	}
}

func TestTheFlagsGiveGradussServerItsTools(t *testing.T) {
	e := New(Config{Model: "gpt-test", Server: []string{`/opt/my "gradus"\bin`, "mcp"}, Timeout: 7 * time.Minute})
	got := e.args(files{}, []string{"ask_text", "draft_goal"}, []string{`/opt/my "gradus"\bin`, "mcp", "-course", "/home/a/gradus/courses/c", "-call", "7"})
	want := `mcp_servers.gradus={command="/opt/my \"gradus\"\\bin",args=["mcp","-course","/home/a/gradus/courses/c","-call","7"],required=true,` +
		`default_tools_approval_mode="approve",tool_timeout_sec=420,enabled_tools=["ask_text","draft_goal"]}`
	if i := slices.Index(got, want); i < 1 || got[i-1] != "-c" {
		t.Errorf("flags %q lack %s", got, want)
	}
}

func TestTheCatalogGivesTheModelNoToolOfCodexs(t *testing.T) {
	var got struct {
		Models []map[string]any `json:"models"`
	}
	if err := json.Unmarshal(catalog("gpt-test"), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Models) != 1 {
		t.Fatalf("models %v", got.Models)
	}
	m := got.Models[0]
	if m["slug"] != "gpt-test" || m["shell_type"] != "disabled" || !reflect.DeepEqual(m["experimental_supported_tools"], []any{}) {
		t.Errorf("model %v", m)
	}
	for _, field := range []string{"apply_patch_tool_type", "tool_mode", "web_search_tool_type", "supports_search_tool", "multi_agent_version"} {
		if _, ok := m[field]; ok {
			t.Errorf("the catalog sets %s", field)
		}
	}
	for _, field := range []string{"display_name", "supported_reasoning_levels", "visibility", "supported_in_api", "priority", "support_verbosity", "truncation_policy", "base_instructions"} {
		if _, ok := m[field]; !ok {
			t.Errorf("the catalog lacks %s, which Codex requires", field)
		}
	}
}

func TestTheEngineGetsOnlyWhatItNeeds(t *testing.T) {
	environ := []string{
		"PATH=/usr/bin", "HOME=/home/learner", "CODEX_HOME=/home/learner/.codex-work", "LANG=ru_RU.UTF-8", "LC_ALL=C",
		"HTTPS_PROXY=http://proxy:3128", "no_proxy=localhost", "SSL_CERT_FILE=/etc/ssl.pem", "SSL_CERT_DIR=/etc/ssl",
		"NODE_EXTRA_CA_CERTS=/etc/ca.pem", "TMPDIR=/tmp/l", "USER=learner", "LOGNAME=learner",
		"OPENAI_API_KEY=sk-secret", "CODEX_API_KEY=sk-secret", "OPENAI_BASE_URL=http://elsewhere", "RUST_LOG=trace",
		"CODEX_HOMEX=x", "TERM=xterm",
	}
	want := []string{
		"PATH=/usr/bin", "HOME=/home/learner", "CODEX_HOME=/home/learner/.codex-work", "LANG=ru_RU.UTF-8", "LC_ALL=C",
		"HTTPS_PROXY=http://proxy:3128", "no_proxy=localhost", "SSL_CERT_FILE=/etc/ssl.pem", "SSL_CERT_DIR=/etc/ssl",
		"NODE_EXTRA_CA_CERTS=/etc/ca.pem", "TMPDIR=/tmp/l", "USER=learner", "LOGNAME=learner",
	}
	if got := engineEnv(environ); !slices.Equal(got, want) {
		t.Errorf("environment\n%q\nwant\n%q", got, want)
	}
}

func TestThePromptNamesTheToolsAsTheModelCallsThem(t *testing.T) {
	req := request()
	at := req.Turns[0].At
	req.Turns = append(req.Turns, provider.Turn{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t3", Name: "ask_text", Input: json.RawMessage(`{"title":"T"}`)}})
	if got := prompt(req); !strings.Contains(got, `"tool":{"id":"t3","name":"ask_text","input":{"title":"T"}}`) {
		t.Errorf("prompt %s", got)
	}
}

func TestTheDefaults(t *testing.T) {
	e := New(Config{})
	if e.binary != "codex" || e.timeout != DefaultTimeout || e.maxCalls != DefaultMaxCalls || e.environ == nil || e.Name() != Name {
		t.Errorf("defaults %+v", e)
	}
}

func TestTheVersionIsHeldToTheOneProbed(t *testing.T) {
	var old *provider.TooOldError
	for _, v := range []string{"0.173.2", "0.174.0-alpha.3"} {
		if err := checkVersion(v); !errors.As(err, &old) || old.Least != LeastVersion {
			t.Errorf("%s: error %v", v, err)
		}
	}
	if !locked(checkVersion("codex"), "did not say its version") {
		t.Error("a version that cannot be read is taken")
	}
	for _, v := range []string{LeastVersion, "0.174.1-alpha.1", "0.180.1", "1.0.0"} {
		if err := checkVersion(v); err != nil {
			t.Errorf("%s: %v", v, err)
		}
	}
}

func TestTheTokensOfATurnAreThoseCodexGives(t *testing.T) {
	// Codex counts the input as OpenAI does, those read from the cache and those written to it among
	// them; gradus keeps the input apart from both.
	end := `{"type":"turn.completed","usage":{"input_tokens":12000,"cached_input_tokens":9000,"cache_write_input_tokens":500,"output_tokens":300,"reasoning_output_tokens":100}}`
	events, _, _ := run(nil, []string{`{"type":"thread.started"}`, end})
	if last := events[len(events)-1]; last != (provider.Usage{Input: 2500, Output: 300, CacheRead: 9000, CacheWrite: 500}) {
		t.Errorf("usage %#v", last)
	}
	events, _, _ = run(nil, []string{`{"type":"thread.started"}`, `{"type":"turn.completed"}`})
	for _, e := range events {
		if _, ok := e.(provider.Usage); ok {
			t.Errorf("a turn with no usage gave %#v", e)
		}
	}
}
