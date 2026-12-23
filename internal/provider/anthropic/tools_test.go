package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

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

// sentBlock is a block of a request's messages as the cache compares it: its message's role and its
// JSON, without the mark of the cache, which is not a part of what is compared.
type sentBlock struct {
	role   string
	json   string
	marked bool
}

// blocksSent are the blocks of the messages of a body in order, a text alone as the one block the
// format says it stands for.
func blocksSent(t *testing.T, body json.RawMessage) []sentBlock {
	t.Helper()
	var out []sentBlock
	for _, m := range sentBody(t, body).Messages {
		blocks, ok := m.Content.([]any)
		if !ok {
			blocks = []any{map[string]any{"type": "text", "text": m.Content}}
		}
		for _, b := range blocks {
			block := b.(map[string]any)
			_, marked := block["cache_control"]
			delete(block, "cache_control")
			raw, err := json.Marshal(block)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, sentBlock{role: m.Role, json: string(raw), marked: marked})
		}
	}
	return out
}

// marksOf are the indexes of the blocks marked for the cache.
func marksOf(blocks []sentBlock) []int {
	var marks []int
	for i, b := range blocks {
		if b.marked {
			marks = append(marks, i)
		}
	}
	return marks
}

// unmarked are the blocks with no mark, to compare what they hold.
func unmarked(blocks []sentBlock) []sentBlock {
	out := slices.Clone(blocks)
	for i := range out {
		out[i].marked = false
	}
	return out
}

// lessonCall is a request of a call in the chat of a lesson: the turns before it settled, the
// lesson's turns kept, and after them the route, which says it.
func lessonCall(route string, now time.Time, more ...provider.Turn) provider.Request {
	req := toolsRequest()
	req.Turns = []provider.Turn{
		{By: provider.Learner, At: at, Text: "Go"},
		{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t3", Name: "start_lesson", Input: json.RawMessage(`{"title":"Каналы"}`)}},
		{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t3", Text: "The lesson is open."}},
		{By: provider.Tutor, At: at, Text: "Начнём."},
		{By: provider.Learner, At: at, Text: "Ау?"},
	}
	req.Settled = 1
	req.Turns = append(req.Turns, more...)
	req.Kept = len(req.Turns)
	req.Turns = append(req.Turns, provider.Turn{By: provider.Gradus, At: now, Text: route})
	req.Now = now
	return req
}

func TestTheNextCallFindsWhatTheCallBeforeWroteOfTheLesson(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "local.sse"), fixture(t, "local.sse"))
	a := asAnthropic(New(Config{BaseURL: server.URL, Model: "m"}))
	first := lessonCall("The route: one node.", at)
	second := lessonCall("The route: two nodes.", at.AddDate(0, 0, 1),
		provider.Turn{By: provider.Tutor, At: at, Text: "Смотрю."},
		provider.Turn{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t7", Name: "run", Input: json.RawMessage(`{"command":["go"]}`)}},
		provider.Turn{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t7", Text: "Run t7"}},
		provider.Turn{By: provider.Tutor, At: at, Text: "Верно."},
		provider.Turn{By: provider.Learner, At: at, Text: "Дальше"})
	for _, req := range []provider.Request{first, second} {
		if err := req.Check(); err != nil {
			t.Fatal(err)
		}
		if _, err := callTools(t, a, req); err != nil {
			t.Fatal(err)
		}
	}
	before, after := blocksSent(t, (*bodies)[0]), blocksSent(t, (*bodies)[1])
	was, is := marksOf(before), marksOf(after)
	if len(was) != 3 || len(is) != 3 {
		t.Fatalf("the messages of the calls have the marks %v and %v, want three in each, with the system prompt's four", was, is)
	}
	// The mark before the last is on the end of the conversation: the last is on what the call alone says.
	wrote := was[1]
	if !strings.Contains(before[wrote].json, "Ау?") || strings.Contains(before[wrote].json, "route") {
		t.Errorf("the first call marks %s, not the learner's last words alone", before[wrote].json)
	}
	if len(after) <= wrote || !reflect.DeepEqual(unmarked(before[:wrote+1]), unmarked(after[:wrote+1])) {
		t.Errorf("the blocks the first call wrote are\n%v\nand of the second\n%v", before[:wrote+1], after)
	}
	// Anthropic's API looks for what was written among 20 blocks, the marked one the first.
	if back := is[1] - wrote; back <= 0 || back >= 20 {
		t.Errorf("the second call's mark stands %d blocks after the first's", back)
	}
}

func TestTheMarkOfTheConversationKeepsItsPlaceInTheLoop(t *testing.T) {
	text := provider.Turn{By: provider.Tutor, At: at, Text: "Верно."}
	call := provider.Turn{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t7", Name: "run", Input: json.RawMessage(`{}`)}}
	result := provider.Turn{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t7", Text: "Run t7"}}
	for name, c := range map[string]struct {
		more []provider.Turn
		// last is what the last block of the conversation holds, and joined whether what the call
		// alone says follows it in its message, which is the user's.
		last   string
		joined bool
	}{
		"after the learner's words":  {nil, "Ау?", true},
		"after a result of a tool":   {[]provider.Turn{call, result}, "tool_result", true},
		"after the tutor's own turn": {[]provider.Turn{text}, "Верно.", false},
	} {
		t.Run(name, func(t *testing.T) {
			server, bodies := turnsServer(t, fixture(t, "tools.sse"), fixture(t, "after-tools.sse"))
			if _, err := callTools(t, asAnthropic(New(Config{BaseURL: server.URL, Model: "m"})), lessonCall("The route.", at, c.more...)); err != nil {
				t.Fatal(err)
			}
			if len(*bodies) != 2 {
				t.Fatalf("%d requests", len(*bodies))
			}
			first, second := blocksSent(t, (*bodies)[0]), blocksSent(t, (*bodies)[1])
			for i, body := range *bodies {
				if n := strings.Count(string(body), `"cache_control"`); n != 4 {
					t.Errorf("request %d has %d marks of the cache, want the four the format allows", i, n)
				}
			}
			was, is := marksOf(first), marksOf(second)
			if len(was) != 3 || len(is) != 3 {
				t.Fatalf("the marks are %v and %v", was, is)
			}
			if was[1] != is[1] || !strings.Contains(first[was[1]].json, c.last) {
				t.Errorf("the conversation is marked at %d, then at %d: %s", was[1], is[1], first[was[1]].json)
			}
			if !reflect.DeepEqual(unmarked(first), unmarked(second[:len(first)])) {
				t.Errorf("the second request begins with\n%v\nnot with the first's\n%v", second[:len(first)], first)
			}
			tail := first[was[1]+1:]
			if len(tail) != 1 || !strings.Contains(tail[0].json, "The route.") || !strings.Contains(tail[0].json, "Today is") {
				t.Errorf("after the conversation the call says %v", tail)
			}
			messages := sentBody(t, (*bodies)[0]).Messages
			for i := 1; i < len(messages); i++ {
				if messages[i].Role == messages[i-1].Role {
					t.Errorf("the messages %d and %d are both of the %s", i-1, i, messages[i].Role)
				}
			}
			if blocks, _ := messages[len(messages)-1].Content.([]any); (len(blocks) > 1) != c.joined {
				t.Errorf("the last message has %d blocks", len(blocks))
			}
		})
	}
}

func TestAnotherServerIsSentTheSameWhateverTheCallKeeps(t *testing.T) {
	server, bodies := turnsServer(t, fixture(t, "local.sse"), fixture(t, "local.sse"))
	a := New(Config{BaseURL: server.URL, Model: "m"})
	kept := lessonCall("The route.", at)
	unsaid := kept
	unsaid.Kept = 0
	for _, req := range []provider.Request{kept, unsaid} {
		if _, err := callTools(t, a, req); err != nil {
			t.Fatal(err)
		}
	}
	if string((*bodies)[0]) != string((*bodies)[1]) {
		t.Errorf("a call that keeps turns sent\n%s\nand one that does not\n%s", (*bodies)[0], (*bodies)[1])
	}
	if strings.Contains(string((*bodies)[0]), "cache_control") {
		t.Errorf("a server that is not Anthropic's was sent a mark of the cache: %s", (*bodies)[0])
	}
}
