package claudecode

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// chatTools are the names of the tools of the chat, as tools.jsonl's call was given them: the
// stream of Claude Code 2.1.331 with gradus's MCP server, a call of ask_scale, its result and the
// model's text after it.
var chatTools = []string{"ask_scale", "ask_choice", "ask_text", "offer_replies", "draft_goal"}

// runWith reads the lines as a call with the tools would.
func runWith(lines, tools []string) (events []provider.Event, s *stream, stopped error) {
	s = &stream{emit: func(e provider.Event) { events = append(events, e) }, tools: tools}
	stopped = s.read(strings.NewReader(strings.Join(lines, "\n") + "\n"))
	return events, s, stopped
}

// without are the events with no Delta, no Quota and no Usage, which say nothing of the order of
// the rest.
func without(events []provider.Event) []provider.Event {
	var out []provider.Event
	for _, e := range events {
		switch e.(type) {
		case provider.Delta, provider.Quota, provider.Usage:
		default:
			out = append(out, e)
		}
	}
	return out
}

func TestACallOfAToolAndItsResultAreStreamed(t *testing.T) {
	events, s, stopped := runWith(fixture(t, "tools.jsonl"), chatTools)
	if stopped != nil || s.err != nil || !s.ended {
		t.Fatalf("stopped %v, error %v, ended %v", stopped, s.err, s.ended)
	}
	// The tokens of the whole call, its two turns, as the result gives them.
	if last := events[len(events)-1]; last != (provider.Usage{Input: 4, Output: 244, CacheRead: 2171, CacheWrite: 2707}) {
		t.Errorf("the last event %#v, want the call's usage", last)
	}
	got := without(events)
	if len(got) != 4 {
		t.Fatalf("events %#v", got)
	}
	if got[0] != (provider.Started{Model: "claude-opus-5-5", Version: "2.1.331"}) {
		t.Errorf("started %#v", got[0])
	}
	use, ok := got[1].(provider.ToolUse)
	if !ok || use.ID != "toolu_012xJNBEgrmrcj1RFW6sMu3z" || use.Name != "ask_scale" {
		t.Fatalf("the call %#v", got[1])
	}
	var input struct {
		Steps  []string
		Topics []string
	}
	if err := json.Unmarshal(use.Input, &input); err != nil || len(input.Steps) != 3 || len(input.Topics) != 2 {
		t.Errorf("the input %s: %v", use.Input, err)
	}
	want := provider.ToolResult{ID: use.ID, Text: "The scale is shown to the learner. Their answer comes as a later turn of theirs."}
	if got[2] != want {
		t.Errorf("the result %#v, want %#v", got[2], want)
	}
	if m, ok := got[3].(provider.Message); !ok || !strings.HasPrefix(m.Text, "Конкурентность") {
		t.Errorf("the message %#v", got[3])
	}
}

func TestTheInitEventHoldsTheLockOfGradussTools(t *testing.T) {
	recorded := fixture(t, "tools.jsonl")
	gradus := map[string]string{"name": "gradus", "status": "connected"}
	for _, c := range []struct {
		name   string
		lines  []string
		tools  []string
		change func(map[string]any)
		want   string
	}{
		{"a tool besides gradus's", recorded, chatTools, func(e map[string]any) {
			e["tools"] = append(e["tools"].([]any), "Bash")
		}, "tools that are not gradus's: Bash"},
		{"a tool of gradus's the request does not have", recorded, chatTools[:4], func(map[string]any) {}, "tools that are not gradus's: mcp__gradus__draft_goal"},
		{"a tool of gradus's missing", recorded, append(slices.Clone(chatTools), "ask_more"), func(map[string]any) {}, "does not offer the model gradus's tools: mcp__gradus__ask_more"},
		{"a server besides gradus's", recorded, chatTools, func(e map[string]any) {
			e["mcp_servers"] = []map[string]string{gradus, {"name": "github", "status": "connected"}}
		}, "MCP servers that are not gradus's: github"},
		{"gradus's server not connected", recorded, chatTools, func(e map[string]any) {
			e["mcp_servers"] = []map[string]string{{"name": "gradus", "status": "failed"}}
		}, `gradus's MCP server is "failed" in Claude Code, not connected`},
		{"gradus's server twice", recorded, chatTools, func(e map[string]any) {
			e["mcp_servers"] = []map[string]string{gradus, gradus}
		}, "lists gradus's MCP server 2 times"},
		{"no server of gradus", fixture(t, "answer.jsonl"), chatTools, func(map[string]any) {}, "did not start gradus's MCP server"},
		{"no list of servers", recorded, chatTools, func(e map[string]any) { delete(e, "mcp_servers") }, "did not list its MCP servers"},
		{"gradus's server for a request with no tools", recorded, nil, func(e map[string]any) { e["tools"] = []any{} }, "MCP servers for a call with no tools: gradus"},
		{"gradus's tools for a request with none", recorded, nil, func(map[string]any) {}, "tools that are not gradus's: mcp__gradus__ask_choice"},
	} {
		t.Run(c.name, func(t *testing.T) {
			events, _, stopped := runWith(withInit(t, c.lines, c.change), c.tools)
			var lock *provider.LockError
			if !errors.As(stopped, &lock) || !strings.Contains(lock.Reason, c.want) {
				t.Fatalf("stopped %v: want a LockError that says %q", stopped, c.want)
			}
			if len(events) != 0 {
				t.Errorf("events were given before the stop: %v", events)
			}
		})
	}
}

func TestTheBlocksOfAMessageComeInTheirOrder(t *testing.T) {
	lines := fixture(t, "answer.jsonl")
	message := `{"type":"assistant","message":{"content":[` +
		`{"type":"text","text":"Сначала "},{"type":"text","text":"шкала."},` +
		`{"type":"tool_use","id":"toolu_1","name":"mcp__gradus__ask_text","input":{"title":"T"}},` +
		`{"type":"text","text":"\n\n"},` +
		`{"type":"tool_use","id":"toolu_2","name":"Bash","input":{}},` +
		`{"type":"text","text":"Потом текст."}]}}`
	lines = slices.Insert(lines, 2, message)
	events, s, stopped := run(lines)
	if stopped != nil || s.err != nil {
		t.Fatalf("stopped %v, error %v", stopped, s.err)
	}
	want := []provider.Event{
		provider.Started{Model: "claude-opus-5-5", Version: "2.1.331"},
		provider.Message{Text: "Сначала шкала."},
		provider.ToolUse{ID: "toolu_1", Name: "ask_text", Input: json.RawMessage(`{"title":"T"}`)},
		// A name that is not gradus's is given as it is; a text of spaces alone is none.
		provider.ToolUse{ID: "toolu_2", Name: "Bash", Input: json.RawMessage(`{}`)},
		provider.Message{Text: "Потом текст."},
		provider.Message{Text: "Привет!"},
	}
	if got := without(events); !reflect.DeepEqual(got, want) {
		t.Errorf("events\n%#v\nwant\n%#v", got, want)
	}
}

func TestTheResultsOfCallsAreGivenAsTheyCame(t *testing.T) {
	lines := fixture(t, "answer.jsonl")
	results := `{"type":"user","message":{"role":"user","content":[` +
		`{"type":"tool_result","tool_use_id":"toolu_1","content":"Nothing is shown: no.","is_error":true},` +
		`{"type":"text","text":"not a result"},` +
		`{"type":"tool_result","tool_use_id":"toolu_2","content":[{"type":"text","text":"a"},{"type":"image","source":{}},{"type":"text","text":"b"}]},` +
		`{"type":"tool_result","tool_use_id":"toolu_3"}]}}`
	prompt := `{"type":"user","message":{"role":"user","content":"a prompt, as a text"}}`
	lines = slices.Insert(lines, 2, results, prompt, `{"type":"user"}`)
	events, s, stopped := run(lines)
	if stopped != nil || s.err != nil {
		t.Fatalf("stopped %v, error %v", stopped, s.err)
	}
	want := []provider.Event{
		provider.Started{Model: "claude-opus-5-5", Version: "2.1.331"},
		provider.ToolResult{ID: "toolu_1", Text: "Nothing is shown: no.", Failed: true},
		provider.ToolResult{ID: "toolu_2", Text: "a\nb"},
		provider.ToolResult{ID: "toolu_3"},
		provider.Message{Text: "Привет!"},
	}
	if got := without(events); !reflect.DeepEqual(got, want) {
		t.Errorf("events\n%#v\nwant\n%#v", got, want)
	}
}

func TestAResultBeforeInitStopsTheCall(t *testing.T) {
	lines := []string{`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"x","content":"y"}]}}`}
	_, _, stopped := run(lines)
	var lock *provider.LockError
	if !errors.As(stopped, &lock) {
		t.Errorf("stopped %v: want a LockError", stopped)
	}
}

func TestACallWithNoTextAndNoCallIsNoAnswer(t *testing.T) {
	lines := fixture(t, "answer.jsonl")
	for i, l := range lines {
		if strings.HasPrefix(l, `{"type":"assistant"`) {
			lines[i] = `{"type":"assistant","message":{"content":[{"type":"text","text":"\n\n"}]}}`
		}
	}
	_, s, stopped := run(lines)
	if stopped != nil || !failedWith(s.err, "the model answered with no text") {
		t.Errorf("stopped %v, error %v", stopped, s.err)
	}
	// A call of a tool alone is an answer: the widget may be all the tutor has to say.
	calls := fixture(t, "tools.jsonl")
	for i, l := range calls {
		if strings.HasPrefix(l, `{"type":"assistant"`) && strings.Contains(l, `"type":"text"`) {
			calls[i] = `{"type":"assistant","message":{"content":[]}}`
		}
	}
	if _, s, stopped := runWith(calls, chatTools); stopped != nil || s.err != nil {
		t.Errorf("stopped %v, error %v", stopped, s.err)
	}
}
