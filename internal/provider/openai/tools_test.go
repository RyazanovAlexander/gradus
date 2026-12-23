package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// The streams of testdata/ with calls of tools: tools.sse as OpenAI writes one — the text, then two
// calls, the input of each in pieces —; whole-calls.sse as a runtime that streams each call whole,
// with no index and no id, and ends the turn with "stop"; after-tools.sse, a turn with no text.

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
			http.Error(w, `{"error":{"message":"no more turns"}}`, http.StatusBadRequest)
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
	Messages []map[string]any `json:"messages"`
	Tools    []map[string]any `json:"tools"`
}

func read(t *testing.T, body json.RawMessage) sent {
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

func TestTheModelCallsToolsAndIsGivenTheirResults(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "tools.sse"), fixture(t, "after-tools.sse"))
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "gpt-5.1"}), toolsRequest())
	if err != nil {
		t.Fatalf("a call whose last turn has no text ended with %v", err)
	}
	scale := json.RawMessage(`{"title":"Темы","steps":["не знаю","знаю"],"topics":["каналы"]}`)
	want := []provider.Event{
		provider.Started{Model: "gpt-5.1-2026-11-13"},
		provider.Delta{Text: "Оцените"},
		provider.Delta{Text: " темы."},
		// Each request of the call gives its own tokens.
		provider.Usage{Input: 900, Output: 60},
		provider.Message{Text: "Оцените темы."},
		provider.ToolUse{ID: "call_scale", Name: widget.Scale, Input: scale},
		provider.ToolResult{ID: "call_scale", Text: "The scale is shown to the learner. Their answer comes as a later turn of theirs."},
		provider.ToolUse{ID: "call_replies", Name: widget.Replies, Input: json.RawMessage(`{"replies":["Начнём"]}`)},
		provider.ToolResult{ID: "call_replies", Text: "The replies are shown over the learner's field."},
	}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events\n%#v\nwant\n%#v", events, want)
	}
	if len(*bodies) != 2 {
		t.Fatalf("%d requests", len(*bodies))
	}

	first := read(t, (*bodies)[0])
	if len(first.Tools) != len(widget.Tools([]string{kittest.ID})) {
		t.Fatalf("the tools sent are %v", first.Tools)
	}
	tool := first.Tools[0]
	function, _ := tool["function"].(map[string]any)
	if tool["type"] != "function" || function["name"] != widget.Scale || function["description"] == "" || function["parameters"] == nil {
		t.Errorf("the first tool is %v", tool)
	}

	second := read(t, (*bodies)[1])
	turn := second.Messages[len(second.Messages)-3:]
	wantTurn := []map[string]any{
		{"role": "assistant", "content": "Оцените темы.", "tool_calls": []any{
			map[string]any{"id": "call_scale", "type": "function", "function": map[string]any{"name": widget.Scale, "arguments": string(scale)}},
			map[string]any{"id": "call_replies", "type": "function", "function": map[string]any{"name": widget.Replies, "arguments": `{"replies":["Начнём"]}`}},
		}},
		{"role": "tool", "tool_call_id": "call_scale", "content": "The scale is shown to the learner. Their answer comes as a later turn of theirs."},
		{"role": "tool", "tool_call_id": "call_replies", "content": "The replies are shown over the learner's field."},
	}
	if !reflect.DeepEqual(turn, wantTurn) {
		t.Errorf("the turn given back is\n%v\nwant\n%v", turn, wantTurn)
	}
	if len(second.Tools) != len(first.Tools) {
		t.Errorf("the second request has %d tools", len(second.Tools))
	}
}

func TestCallsStreamedWholeAreTakenOneByOne(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "whole-calls.sse"), fixture(t, "answer.sse"))
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "qwen3:8b"}), toolsRequest())
	if err != nil {
		t.Fatal(err)
	}
	var uses []provider.ToolUse
	var results []provider.ToolResult
	for _, e := range events {
		switch e := e.(type) {
		case provider.ToolUse:
			uses = append(uses, e)
		case provider.ToolResult:
			results = append(results, e)
		}
	}
	wantUses := []provider.ToolUse{
		{ID: "gradus_1_1", Name: widget.Text, Input: json.RawMessage(`{"title":"Зачем вам Go?"}`)},
		{ID: "gradus_1_2", Name: widget.Replies, Input: json.RawMessage(`{}`)},
	}
	if !reflect.DeepEqual(uses, wantUses) {
		t.Errorf("the calls are %#v", uses)
	}
	if len(results) != 2 || results[0].Failed || !results[1].Failed || results[1].ID != "gradus_1_2" {
		t.Errorf("the results are %#v", results)
	}
	if last := events[len(events)-1]; last != provider.Event(provider.Message{Text: "Привет! Зачем вам Go?"}) {
		t.Errorf("the last event is %#v", last)
	}
	second := read(t, (*bodies)[1])
	calls, _ := second.Messages[len(second.Messages)-3]["tool_calls"].([]any)
	if len(calls) != 2 || second.Messages[len(second.Messages)-1]["tool_call_id"] != "gradus_1_2" {
		t.Errorf("the turn given back is %v", second.Messages)
	}
}

func TestTheHistoryHoldsTheCallsAndTheirResults(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "answer.sse"))
	req := request
	req.Turns = []provider.Turn{
		{By: provider.Learner, At: at, Text: "Go"},
		{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t3", Name: widget.Text, Input: json.RawMessage(`"no object"`)}},
		{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t3", Text: "Nothing is shown.", Failed: true}},
		{By: provider.Learner, At: at, Text: "Ау?"},
	}
	if _, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), req); err != nil {
		t.Fatal(err)
	}
	got := read(t, (*bodies)[0]).Messages[1:]
	want := []map[string]any{
		{"role": "user", "content": "2026-12-08 15:30 +00:00\nGo"},
		{"role": "assistant", "tool_calls": []any{
			map[string]any{"id": "t3", "type": "function", "function": map[string]any{"name": widget.Text, "arguments": "{}"}},
		}},
		{"role": "tool", "tool_call_id": "t3", "content": "Nothing is shown."},
		{"role": "user", "content": "2026-12-08 15:30 +00:00\nАу?\n\n[gradus]\n2026-12-08 15:32 +00:00\nToday is Tuesday, 2026-12-08."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the messages are\n%v\nwant\n%v", got, want)
	}
}

func TestARequestWithNoToolSendsNone(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "answer.sse"))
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

func TestACallThatKeepsCallingRunsOutOfItsTurns(t *testing.T) {
	streams := make([]string, api.MaxTurns)
	for i := range streams {
		streams[i] = fixture(t, "whole-calls.sse")
	}
	server, bodies := turnsServer(t, streams...)
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest())
	if !errors.Is(err, provider.ErrTurns) || len(*bodies) != api.MaxTurns {
		t.Errorf("ended with %v after %d requests", err, len(*bodies))
	}
	if _, ok := events[len(events)-1].(provider.ToolResult); !ok {
		t.Errorf("the last event is %#v", events[len(events)-1])
	}
	if ids := read(t, (*bodies)[api.MaxTurns-1]).Messages; ids[len(ids)-1]["tool_call_id"] != fmt.Sprintf("gradus_%d_2", api.MaxTurns-1) {
		t.Errorf("the last result given back is %v", ids[len(ids)-1])
	}
}

func TestTheCallsOfAnAnswerCutOffAreNotRun(t *testing.T) {
	stream := `data: {"model":"m","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"c","function":{"name":"ask_text","arguments":"{\"title\":"}}]}}]}` + "\n\n" +
		`data: {"model":"m","choices":[{"index":0,"delta":{},"finish_reason":"length"}]}` + "\n\n" + "data: [DONE]\n\n"
	server, bodies := turnsServer(t, stream)
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest())
	var failed *provider.FailedError
	if !errors.As(err, &failed) || failed.Detail != "the answer was cut off at the model's limit of length" || len(*bodies) != 1 {
		t.Errorf("ended with %v after %d requests", err, len(*bodies))
	}
	for _, e := range events {
		if _, ok := e.(provider.ToolUse); ok {
			t.Errorf("a call cut off was run: %#v", e)
		}
	}
}

func TestACallWhoseNameComesAgainIsOneCall(t *testing.T) {
	stream := `data: {"model":"m","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"c1","function":{"name":"ask_text","arguments":"{\"ti"}}]}}]}` + "\n\n" +
		`data: {"model":"m","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"name":"ask_text","arguments":"tle\":\"Go?\"}"}}]}}]}` + "\n\n" +
		`data: {"model":"m","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}` + "\n\n" + "data: [DONE]\n\n"
	server, _ := turnsServer(t, stream, fixture(t, "answer.sse"))
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest())
	if err != nil {
		t.Fatal(err)
	}
	want := provider.ToolUse{ID: "c1", Name: widget.Text, Input: json.RawMessage(`{"title":"Go?"}`)}
	if !reflect.DeepEqual(events[1], provider.Event(want)) {
		t.Errorf("the call is %#v", events[1])
	}
	if result, ok := events[2].(provider.ToolResult); !ok || result.Failed {
		t.Errorf("the result is %#v", events[2])
	}
}

func TestTheIdsOfACallAreItsOwnAcrossItsTurns(t *testing.T) {
	turn := `data: {"model":"m","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_0","function":{"name":"ask_text","arguments":"{\"title\":\"Go?\"}"}}]}}]}` + "\n\n" +
		`data: {"model":"m","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}` + "\n\n" + "data: [DONE]\n\n"
	server, bodies := turnsServer(t, turn, turn, fixture(t, "answer.sse"))
	if _, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest()); err != nil {
		t.Fatal(err)
	}
	var ids []any
	for _, m := range read(t, (*bodies)[2]).Messages {
		if m["role"] == "tool" {
			ids = append(ids, m["tool_call_id"])
		}
	}
	if !reflect.DeepEqual(ids, []any{"call_0", "gradus_2_1"}) {
		t.Errorf("the results are of %v", ids)
	}
}

func TestAMessageHasItsContentButOneOfCallsAlone(t *testing.T) {
	for _, c := range []struct {
		message chatMessage
		want    string
	}{
		{chatMessage{Role: "tool", ToolCallID: "t3"}, `{"role":"tool","content":"","tool_call_id":"t3"}`},
		{chatMessage{Role: "assistant", ToolCalls: []toolCall{{ID: "t3", Type: "function"}}}, `{"role":"assistant","tool_calls":[{"id":"t3","type":"function","function":{"name":"","arguments":""}}]}`},
		{chatMessage{Role: "assistant", Content: "Hi", ToolCalls: []toolCall{{ID: "t3", Type: "function"}}}, `{"role":"assistant","content":"Hi","tool_calls":[{"id":"t3","type":"function","function":{"name":"","arguments":""}}]}`},
	} {
		got, err := json.Marshal(c.message)
		if err != nil || string(got) != c.want {
			t.Errorf("%+v is %s, %v; want %s", c.message, got, err, c.want)
		}
	}
}

// The turn a model thought before is thinking.sse, as llama.cpp b13368 streams Qwen4-35B-A3B: comments
// that keep the connection, a first piece whose content is null, the thought in reasoning_content,
// the text, a call whose input comes in pieces, the end with "tool_calls", the tokens with no choice.

func TestWhatTheModelThoughtIsGivenBackWithinTheCallAlone(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "thinking.sse"), fixture(t, "answer.sse"))
	events, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest())
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if d, ok := e.(provider.Delta); ok && strings.Contains(d.Text, "Learner") {
			t.Errorf("the thought is given as the text: %#v", d)
		}
	}
	second := read(t, (*bodies)[1]).Messages
	turn := second[len(second)-2]
	if turn["reasoning_content"] != "Learner wants Go." || turn["content"] != "Начнём." || turn["reasoning"] != nil {
		t.Errorf("the turn given back is %v", turn)
	}
	for _, m := range read(t, (*bodies)[0]).Messages {
		if _, ok := m["reasoning_content"]; ok {
			t.Errorf("a message of the history has a thought: %v", m)
		}
	}
}

func TestAServerThatRefusesAThoughtIsGivenNone(t *testing.T) {
	var given []bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		messages := read(t, body).Messages
		with := false
		for _, m := range messages {
			_, has := m["reasoning_content"]
			with = with || has
		}
		given = append(given, with)
		if with {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":{"message":"messages.2: property 'reasoning_content' is unsupported"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		if messages[len(messages)-1]["role"] == "tool" {
			_, _ = io.WriteString(w, fixture(t, "answer.sse"))
			return
		}
		_, _ = io.WriteString(w, fixture(t, "thinking.sse"))
	}))
	t.Cleanup(server.Close)
	a := New(Config{BaseURL: server.URL, Model: "strict"})
	for range 2 {
		events, err := callTools(t, a, toolsRequest())
		if err != nil {
			t.Fatal(err)
		}
		if last := events[len(events)-1]; last != provider.Event(provider.Message{Text: "Привет! Зачем вам Go?"}) {
			t.Errorf("the call ended with %#v", last)
		}
	}
	// The first call gives the thought back, is refused and goes on without; the second gives none.
	if !reflect.DeepEqual(given, []bool{false, true, false, false, false}) {
		t.Errorf("the requests gave the thought back: %v", given)
	}
}

func TestAThoughtIsGivenBackUnderTheNameItCameBy(t *testing.T) {
	call := `"tool_calls":[{"index":0,"id":"c","function":{"name":"ask_text","arguments":"{\"title\":\"Go?\"}"}}]`
	for _, c := range []struct {
		delta string
		want  map[string]any
	}{
		{`"reasoning":"Hm."`, map[string]any{"reasoning": "Hm."}},
		{`"reasoning":"Hm.","reasoning_content":"Hm."`, map[string]any{"reasoning": "Hm.", "reasoning_content": "Hm."}},
		{`"reasoning":null,"reasoning_content":{"text":"Hm."}`, map[string]any{}},
		{`"content":""`, map[string]any{}},
	} {
		stream := `data: {"model":"m","choices":[{"index":0,"delta":{` + c.delta + `}}]}` + "\n\n" +
			`data: {"model":"m","choices":[{"index":0,"delta":{` + call + `},"finish_reason":"tool_calls"}]}` + "\n\n" + "data: [DONE]\n\n"
		server, bodies := turnsServer(t, stream, fixture(t, "answer.sse"))
		if _, err := callTools(t, New(Config{BaseURL: server.URL, Model: "m"}), toolsRequest()); err != nil {
			t.Fatalf("%s: %v", c.delta, err)
		}
		messages := read(t, (*bodies)[1]).Messages
		got := map[string]any{}
		for _, name := range []string{"reasoning", "reasoning_content"} {
			if v, ok := messages[len(messages)-2][name]; ok {
				got[name] = v
			}
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s is given back as %v, want %v", c.delta, got, c.want)
		}
	}
}
