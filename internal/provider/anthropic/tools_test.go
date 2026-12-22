package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// The streams of testdata/ with calls of tools: tools.sse as Anthropic's API writes one — thinking
// with its signature, thinking redacted, the text, then two calls, the input of each in pieces —;
// after-tools.sse, a turn of thinking alone, with no text.

// turnsServer is an API that answers its requests with the streams in order, and keeps the bodies
// it is sent as they came.
func turnsServer(t *testing.T, streams ...string) (*httptest.Server, *[]json.RawMessage) {
	t.Helper()
	var bodies []json.RawMessage
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		bodies = append(bodies, body)
		if len(bodies) > len(streams) {
			http.Error(w, `{"type":"error","error":{"type":"invalid_request_error","message":"no more turns"}}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, streams[len(bodies)-1])
	}))
	t.Cleanup(server.Close)
	return server, &bodies
}

// sent is a body sent, read as far as a test looks at it.
type sent struct {
	Messages []struct {
		Role    string `json:"role"`
		Content any    `json:"content"`
	} `json:"messages"`
	Tools []map[string]any `json:"tools"`
}

func sentBody(t *testing.T, body json.RawMessage) sent {
	t.Helper()
	var s sent
	if err := json.Unmarshal(body, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func toolsRequest() provider.Request {
	r := request
	r.Tools = widget.Tools([]string{kittest.ID})
	return r
}

func callTools(t *testing.T, a *API, req provider.Request) ([]provider.Event, error) {
	t.Helper()
	var events []provider.Event
	err := a.Call(context.Background(), req, func(e provider.Event) { events = append(events, e) })
	return events, err
}

// asJSON is a value as JSON reads it back, to compare with what a body held.
func asJSON(t *testing.T, value string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(value), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestTheModelCallsToolsAndIsGivenItsTurnBack(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "tools.sse"), fixture(t, "after-tools.sse"))
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "claude-opus-5-5"}), toolsRequest())
	if err != nil {
		t.Fatalf("a call whose last turn has no text ended with %v", err)
	}
	scale := json.RawMessage(`{"title": "Темы", "steps": ["не знаю", "знаю"], "topics": ["каналы"]}`)
	want := []provider.Event{
		provider.Started{Model: "claude-opus-5-5"},
		provider.Delta{Text: "Оцените темы."},
		// Each request of the call gives its own tokens.
		provider.Usage{Input: 1200, Output: 90},
		provider.Message{Text: "Оцените темы."},
		provider.ToolUse{ID: "toolu_01Scale", Name: widget.Scale, Input: scale},
		provider.ToolResult{ID: "toolu_01Scale", Text: "The scale is shown to the learner. Their answer comes as a later turn of theirs."},
		provider.ToolUse{ID: "toolu_02Replies", Name: widget.Replies, Input: json.RawMessage(`{"replies": ["Начнём"]}`)},
		provider.ToolResult{ID: "toolu_02Replies", Text: "The replies are shown over the learner's field."},
		provider.Usage{Input: 1400, Output: 3},
	}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events\n%#v\nwant\n%#v", events, want)
	}
	if len(*bodies) != 2 {
		t.Fatalf("%d requests", len(*bodies))
	}

	first := sentBody(t, (*bodies)[0])
	if len(first.Tools) != len(widget.Tools([]string{kittest.ID})) {
		t.Fatalf("the tools sent are %v", first.Tools)
	}
	if tool := first.Tools[0]; tool["name"] != widget.Scale || tool["description"] == "" || tool["input_schema"] == nil {
		t.Errorf("the first tool is %v", tool)
	}

	second := sentBody(t, (*bodies)[1]).Messages
	if len(second) != 3 {
		t.Fatalf("the second request has %d messages", len(second))
	}
	turn := second[1]
	wantTurn := asJSON(t, `[
		{"type": "thinking", "thinking": "Спрошу шкалой.", "signature": "EqQBCgIYAhIM"},
		{"type": "redacted_thinking", "data": "EmwKAhgBEgy3va3pzix"},
		{"type": "text", "text": "Оцените темы."},
		{"type": "tool_use", "id": "toolu_01Scale", "name": "ask_scale", "input": {"title": "Темы", "steps": ["не знаю", "знаю"], "topics": ["каналы"]}},
		{"type": "tool_use", "id": "toolu_02Replies", "name": "offer_replies", "input": {"replies": ["Начнём"]}}
	]`)
	if turn.Role != "assistant" || !reflect.DeepEqual(turn.Content, wantTurn) {
		t.Errorf("the turn given back is %s %v\nwant %v", turn.Role, turn.Content, wantTurn)
	}
	results := second[2]
	wantResults := asJSON(t, `[
		{"type": "tool_result", "tool_use_id": "toolu_01Scale", "content": "The scale is shown to the learner. Their answer comes as a later turn of theirs."},
		{"type": "tool_result", "tool_use_id": "toolu_02Replies", "content": "The replies are shown over the learner's field."}
	]`)
	if results.Role != "user" || !reflect.DeepEqual(results.Content, wantResults) {
		t.Errorf("the results are %s %v\nwant %v", results.Role, results.Content, wantResults)
	}
}

func TestTheHistoryHoldsTheCallsAndTheirResults(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "local.sse"))
	req := request
	req.Turns = []provider.Turn{
		{By: provider.Learner, At: at, Text: "Go"},
		{By: provider.Tutor, At: at, Text: "Зачем?"},
		{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t3", Name: widget.Text, Input: json.RawMessage(`"no object"`)}},
		{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t3", Text: "Nothing is shown.", Failed: true}},
		{By: provider.Learner, At: at, Text: "Ау?"},
	}
	// The learner's first message is settled: it, and the last block, are marked for the cache.
	req.Settled = 1
	if _, err := callTools(t, asAnthropic(New(Config{BaseURL: server.URL, Model: "m"})), req); err != nil {
		t.Fatal(err)
	}
	got := sentBody(t, (*bodies)[0]).Messages
	want := asJSON(t, `[
		{"role": "user", "content": [{"type": "text", "text": "2026-12-08 15:30 +00:00\nGo", "cache_control": {"type": "ephemeral"}}]},
		{"role": "assistant", "content": [
			{"type": "text", "text": "Зачем?"},
			{"type": "tool_use", "id": "t3", "name": "ask_text", "input": {}}
		]},
		{"role": "user", "content": [
			{"type": "tool_result", "tool_use_id": "t3", "content": "Nothing is shown.", "is_error": true},
			{"type": "text", "text": "2026-12-08 15:30 +00:00\nАу?\n\n[gradus]\n2026-12-08 15:32 +00:00\nToday is Tuesday, 2026-12-08.", "cache_control": {"type": "ephemeral"}}
		]}
	]`)
	var gotAny any
	raw, _ := json.Marshal(got)
	_ = json.Unmarshal(raw, &gotAny)
	if !reflect.DeepEqual(gotAny, want) {
		t.Errorf("the messages are\n%v\nwant\n%v", gotAny, want)
	}
}

func TestARequestWithNoToolSendsNone(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "local.sse"))
	if _, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), request); err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal((*bodies)[0], &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["tools"]; ok {
		t.Errorf("a request with no tool sent %s", raw["tools"])
	}
}

func TestTheCallsOfAnAnswerCutOffAreNotRun(t *testing.T) {
	stream := `data: {"type":"message_start","message":{"model":"m"}}` + "\n\n" +
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"toolu_1","name":"ask_text","input":{}}}` + "\n\n" +
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"title\": "}}` + "\n\n" +
		`data: {"type":"message_delta","delta":{"stop_reason":"max_tokens"}}` + "\n\n" +
		`data: {"type":"message_stop"}` + "\n\n"
	server, bodies := turnsServer(t, stream)
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest())
	var failed *provider.FailedError
	if !errors.As(err, &failed) || failed.Detail != "the answer was cut off at the model's limit of length" || len(*bodies) != 1 {
		t.Errorf("ended with %v after %d requests", err, len(*bodies))
	}
	if !reflect.DeepEqual(events, []provider.Event{provider.Started{Model: "m"}}) {
		t.Errorf("events %#v", events)
	}
}

func TestACallWithNoIDAndNoInputIsGivenThem(t *testing.T) {
	stream := `data: {"type":"message_start","message":{"model":"m"}}` + "\n\n" +
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"tool_use","name":"ask_text","input":{}}}` + "\n\n" +
		`data: {"type":"content_block_start","index":1,"content_block":{"type":"server_tool_use","id":"srv","name":"web_search","input":{}}}` + "\n\n" +
		`data: {"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{}"}}` + "\n\n" +
		`data: {"type":"message_delta","delta":{"stop_reason":"tool_use"}}` + "\n\n" +
		`data: {"type":"message_stop"}` + "\n\n"
	server, bodies := turnsServer(t, stream, fixture(t, "local.sse"))
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest())
	if err != nil {
		t.Fatal(err)
	}
	use := provider.ToolUse{ID: "gradus_1_1", Name: widget.Text, Input: json.RawMessage(`{}`)}
	if !reflect.DeepEqual(events[1], provider.Event(use)) {
		t.Errorf("the call is %#v", events[1])
	}
	if result, ok := events[2].(provider.ToolResult); !ok || !result.Failed || result.ID != use.ID {
		t.Errorf("the result is %#v", events[2])
	}
	turn := sentBody(t, (*bodies)[1]).Messages[1].Content
	want := asJSON(t, `[{"type": "tool_use", "id": "gradus_1_1", "name": "ask_text", "input": {}}]`)
	if !reflect.DeepEqual(turn, want) {
		t.Errorf("the turn given back is %v", turn)
	}
}

func TestABlockStartedWholeIsTaken(t *testing.T) {
	stream := `data: {"type":"message_start","message":{"model":"m"}}` + "\n\n" +
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":"Зачем?"}}` + "\n\n" +
		`data: {"type":"content_block_start","index":1,"content_block":{"type":"text","text":"\n\n"}}` + "\n\n" +
		`data: {"type":"content_block_start","index":2,"content_block":{"type":"tool_use","id":"toolu_1","name":"ask_text","input":{"title":"Go?"}}}` + "\n\n" +
		`data: {"type":"message_delta","delta":{"stop_reason":"tool_use"}}` + "\n\n" +
		`data: {"type":"message_stop"}` + "\n\n"
	server, bodies := turnsServer(t, stream, fixture(t, "local.sse"))
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest())
	if err != nil {
		t.Fatal(err)
	}
	want := []provider.Event{
		provider.Started{Model: "m"},
		provider.Delta{Text: "Зачем?"},
		provider.Delta{Text: "\n\n"},
		provider.Message{Text: "Зачем?\n\n"},
		provider.ToolUse{ID: "toolu_1", Name: widget.Text, Input: json.RawMessage(`{"title":"Go?"}`)},
	}
	if !reflect.DeepEqual(events[:len(want)], want) {
		t.Errorf("events\n%#v\nwant\n%#v", events, want)
	}
	turn := sentBody(t, (*bodies)[1]).Messages[1].Content
	wantTurn := asJSON(t, `[
		{"type": "text", "text": "Зачем?"},
		{"type": "tool_use", "id": "toolu_1", "name": "ask_text", "input": {"title": "Go?"}}
	]`)
	if !reflect.DeepEqual(turn, wantTurn) {
		t.Errorf("the turn given back is %v", turn)
	}
}

func TestEachRequestMarksTheSystemTheSettledAndTheLastMessage(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "tools.sse"), fixture(t, "after-tools.sse"))
	req := toolsRequest()
	req.Turns = []provider.Turn{
		{By: provider.Learner, At: at, Text: "Go"},
		{By: provider.Tutor, At: at, Text: "Зачем?"},
		{By: provider.Learner, At: at, Text: "Ау?"},
	}
	req.Settled = 2
	if _, err := callTools(t, asAnthropic(New(Config{BaseURL: server.URL, Model: "m"})), req); err != nil {
		t.Fatal(err)
	}
	if len(*bodies) != 2 {
		t.Fatalf("%d requests", len(*bodies))
	}
	var settled []any
	for i, body := range *bodies {
		var b struct {
			System   []map[string]any `json:"system"`
			Messages []struct {
				Content any `json:"content"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(body, &b); err != nil {
			t.Fatal(err)
		}
		// Four marks at most: the format refuses a fifth.
		if n := strings.Count(string(body), `"cache_control"`); n != 3 {
			t.Errorf("request %d has %d marks of the cache, want 3", i, n)
		}
		if len(b.System) != 1 || b.System[0]["cache_control"] == nil {
			t.Errorf("request %d: the system prompt is %v, not one block marked", i, b.System)
		}
		marked := func(m int) bool {
			blocks, _ := b.Messages[m].Content.([]any)
			if len(blocks) == 0 {
				return false
			}
			last, _ := blocks[len(blocks)-1].(map[string]any)
			return last["cache_control"] != nil
		}
		// The tutor's turn, the second message, ends the settled turns; the last message ends the
		// request.
		if !marked(1) || !marked(len(b.Messages)-1) {
			t.Errorf("request %d marks not the settled and the last message: %s", i, body)
		}
		var head []any
		for _, m := range b.Messages[:2] {
			head = append(head, m.Content)
		}
		if settled == nil {
			settled = head
		} else if !reflect.DeepEqual(head, settled) {
			t.Errorf("the settled messages of request %d are %v, not %v", i, head, settled)
		}
	}
}
