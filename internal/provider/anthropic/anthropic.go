// Package anthropic is the adapter of Anthropic's messages (DECISIONS.md, entry 27): the format
// of Anthropic's own API, which Ollama, llama.cpp and LM Studio also answer at /v1/messages, by a
// base URL, a model and, if the provider asks for one, a key. It is written on net/http, streams
// the answer, and reads nothing from the environment: what it calls with is given to New.
//
// The loop of a call is gradus's own, api.Loop: one request a turn of the model, the calls of
// tools it made run and their results sent with the next, as the format writes them.
package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
)

// Name is the provider's name.
const Name = "anthropic"

// DefaultBaseURL is Anthropic's own API: the address before /v1/messages, as Anthropic's SDKs and
// the local runtimes name it.
const DefaultBaseURL = "https://api.anthropic.com"

// Version is the version of the API asked for. gradus sends none of what it changed — the
// parameters of sampling —, so an older server answers the request alike.
const Version = "2026-10-21"

// The limits of tokens of an answer, which the format requires; a model's thinking counts against
// them (DECISIONS.md, entries 27 and 45).
const (
	// MaxTokens is the limit sent to Anthropic's own API: as much as every model there allows, so
	// that the time of a call ends a long answer, a kit written in one call of a tool among them,
	// and not the limit.
	MaxTokens = 64000
	// OtherMaxTokens is the limit sent to any other server of the format, whose model may have a
	// context no longer than MaxTokens: room for thinking and a short turn of the tutor.
	OtherMaxTokens = 16000
)

// Config is what a call is made with; a zero field takes its default.
type Config = api.Config

// API is an API of Anthropic's messages as a provider.
type API struct {
	api.Adapter
	// own is whether the requests go to Anthropic's own API. They alone carry marks of the cache — a
	// local runtime of the format may refuse a system prompt of blocks or a field it does not know, and
	// keeps no cache of the kind —, and ask for an answer of up to MaxTokens.
	own bool
}

var _ provider.Provider = (*API)(nil)

// New is the API as config reaches it.
func New(config Config) *API {
	base := strings.TrimSuffix(config.BaseURL, "/")
	return &API{Adapter: api.NewAdapter(config, DefaultBaseURL, "/v1/messages"), own: base == "" || base == DefaultBaseURL}
}

// Name is "anthropic".
func (a *API) Name() string {
	return Name
}

// Call asks the API for the tutor's turn and gives what the model says as it says it: one request
// a turn of the model, in gradus's own loop, api.Loop.
func (a *API) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	return a.Run(ctx, req, func(req provider.Request) api.Format { return a.conversation(req) }, emit)
}

// maxTokens is the limit of tokens of an answer the requests give.
func (a *API) maxTokens() int {
	if a.own {
		return MaxTokens
	}
	return OtherMaxTokens
}

// messagesRequest is the body of a request: the model, the limit of tokens the format requires,
// the system prompt — a text, or to Anthropic's API one block marked for the cache —, the
// conversation as messages, the tools, and the answer asked for as a stream.
type messagesRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    any       `json:"system"`
	Messages  []message `json:"messages"`
	Tools     []tool    `json:"tools,omitempty"`
	Stream    bool      `json:"stream"`
}

// message is a message: its content a text alone, or its blocks — the model's text, thinking and
// calls of tools, or the results of its calls before the learner's text.
type message struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// The blocks of a message's content, each as the format writes it.
type (
	textBlock struct {
		Type  string `json:"type"`
		Text  string `json:"text"`
		Cache *cache `json:"cache_control,omitempty"`
	}
	toolUseBlock struct {
		Type  string          `json:"type"`
		ID    string          `json:"id"`
		Name  string          `json:"name"`
		Input json.RawMessage `json:"input"`
		Cache *cache          `json:"cache_control,omitempty"`
	}
	toolResultBlock struct {
		Type      string `json:"type"`
		ToolUseID string `json:"tool_use_id"`
		Content   string `json:"content"`
		IsError   bool   `json:"is_error,omitempty"`
		Cache     *cache `json:"cache_control,omitempty"`
	}
	thinkingBlock struct {
		Type      string `json:"type"`
		Thinking  string `json:"thinking"`
		Signature string `json:"signature"`
	}
	redactedThinkingBlock struct {
		Type string `json:"type"`
		Data string `json:"data"`
	}
)

// cache is the mark of a block up to which Anthropic's API writes its cache, and from which a later
// request reads it, as long as all before the block is the same.
type cache struct {
	Type string `json:"type"`
}

// marked is the mark of the cache gradus gives: ephemeral, the cache's default time.
var marked = &cache{Type: "ephemeral"}

// conversation is a call under way: the messages so far, how many of the first of them stay the same
// until another lesson opens, where the turns the next call gives again end, the tools, the ids of
// the calls in them, and the blocks of the model's last turn.
type conversation struct {
	api      *API
	system   string
	messages []message
	settled  int
	kept     place
	tools    []tool
	turns    int
	ids      api.IDs
	last     []any
}

var _ api.Format = (*conversation)(nil)

// place is a block of the conversation: the first blocks of the first messages end with it. The zero
// place is none.
type place struct {
	messages int
	blocks   int
}

// conversation is the request's context in the format's messages and tools. To Anthropic's own API
// what the call alone says, after the turns the next call gives again, is a block of its own: the
// cache compares blocks whole, and one text of both would be another in each call.
func (a *API) conversation(req provider.Request) *conversation {
	c := &conversation{api: a, system: api.System(req), settled: api.Settled(req.Turns, req.Settled)}
	turns, kept := api.Dated(req), 0
	if a.own {
		kept = req.Kept
	}
	head, tail := api.Conversation(turns[:kept]), api.Conversation(turns[kept:])
	c.ids = api.Taken(slices.Concat(head, tail))
	for _, m := range head {
		c.messages = append(c.messages, messageOf(m))
	}
	if n := len(c.messages); n > 0 {
		c.kept = place{messages: n, blocks: len(blocksOf(c.messages[n-1]))}
	}
	for i, m := range tail {
		next := messageOf(m)
		if n := len(c.messages); i == 0 && n > 0 && c.messages[n-1].Role == next.Role {
			c.messages[n-1].Content = append(blocksOf(c.messages[n-1]), blocksOf(next)...)
			continue
		}
		c.messages = append(c.messages, next)
	}
	for _, t := range req.Tools {
		c.tools = append(c.tools, tool{Name: t.Name, Description: t.Description, InputSchema: t.Schema})
	}
	return c
}

// messageOf is a message of the conversation as the format writes it: a text alone as a text;
// otherwise blocks, the model's text before its calls, the results of its calls before the
// learner's text.
func messageOf(m api.Message) message {
	if len(m.Calls) == 0 && len(m.Results) == 0 {
		return message{Role: string(m.Role), Content: m.Text}
	}
	var blocks []any
	for _, result := range m.Results {
		blocks = append(blocks, toolResultBlock{Type: "tool_result", ToolUseID: result.ID, Content: result.Text, IsError: result.Failed})
	}
	if strings.TrimSpace(m.Text) != "" {
		blocks = append(blocks, textBlock{Type: "text", Text: m.Text})
	}
	for _, call := range m.Calls {
		blocks = append(blocks, toolUseBlock{Type: "tool_use", ID: call.ID, Name: call.Name, Input: provider.Object(call.Input)})
	}
	return message{Role: string(m.Role), Content: blocks}
}

// cached are the messages of the next request with the marks of the cache (entry 33): on the last
// message that stays the same until another lesson opens, so that the calls of a lesson read all
// before it from the cache; on the last block of the turns the next call gives again, the same in
// each request of the call, so that the next call reads the lesson's turns; and on the last message,
// so that the next request of the call's loop reads all before its own. With the system prompt's,
// the four marks the format allows. The messages the call keeps have none: each request marks its own.
func (c *conversation) cached() []message {
	if !c.api.own {
		return c.messages
	}
	out := slices.Clone(c.messages)
	if c.settled > 0 && c.settled < len(out) {
		out[c.settled-1] = mark(out[c.settled-1], len(blocksOf(out[c.settled-1])))
	}
	if n := c.kept.messages; n > 0 {
		out[n-1] = mark(out[n-1], c.kept.blocks)
	}
	if n := len(out); n > 0 {
		out[n-1] = mark(out[n-1], len(blocksOf(out[n-1])))
	}
	return out
}

// blocksOf is a copy of the blocks of the message's content, a text alone as one block.
func blocksOf(m message) []any {
	switch content := m.Content.(type) {
	case string:
		return []any{textBlock{Type: "text", Text: content}}
	case []any:
		return slices.Clone(content)
	}
	return nil
}

// mark is the message with the mark of the cache on the last of its first n blocks, a text alone made
// a block of its own; a message in which that block takes no mark, thinking, is as it was.
func mark(m message, n int) message {
	blocks := blocksOf(m)
	if n <= 0 || n > len(blocks) {
		return m
	}
	switch b := blocks[n-1].(type) {
	case textBlock:
		b.Cache = marked
		blocks[n-1] = b
	case toolUseBlock:
		b.Cache = marked
		blocks[n-1] = b
	case toolResultBlock:
		b.Cache = marked
		blocks[n-1] = b
	default:
		return m
	}
	return message{Role: m.Role, Content: blocks}
}

// systemPrompt is the system prompt of a request: to Anthropic's API one block marked for the cache,
// the first of the request's marks; to another server of the format a text, as before the marks.
func (c *conversation) systemPrompt() any {
	if !c.api.own {
		return c.system
	}
	return []textBlock{{Type: "text", Text: c.system, Cache: marked}}
}

// Turn is one request of the call and its stream read to the end.
func (c *conversation) Turn(ctx context.Context, emit func(provider.Event)) (api.Answer, error) {
	a := c.api
	c.turns++
	header := http.Header{}
	header.Set("anthropic-version", Version)
	if a.Key != "" {
		header.Set("x-api-key", a.Key)
	}
	resp, err := api.Send(ctx, a.Client, api.Post{
		URL:    a.URL,
		Header: header,
		Key:    a.Key,
		Body:   messagesRequest{Model: a.Model, MaxTokens: a.maxTokens(), System: c.systemPrompt(), Messages: c.cached(), Tools: c.tools, Stream: true},
	})
	if err != nil {
		return api.Answer{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	s := &stream{emit: emit, model: a.Model, key: a.Key, at: map[int]*part{}}
	// The tokens an event gave are given however the stream ends: the provider counted them.
	defer func() {
		if s.counted {
			emit(s.usage)
		}
	}()
	switch err := api.ReadEvents(resp.Body, s.take); {
	case errors.Is(err, errDone):
		s.done = true
	case err != nil:
		var failed *provider.FailedError
		if errors.As(err, &failed) || errors.Is(err, provider.ErrRateLimited) {
			return api.Answer{}, err
		}
		return api.Answer{}, &provider.FailedError{Detail: "read the stream: " + err.Error()}
	}
	answer, err := s.end()
	if err != nil {
		return api.Answer{}, err
	}
	c.ids.Give(answer.Calls, c.turns)
	c.last = s.blocks(answer.Calls)
	return answer, nil
}

// Answered adds the model's last turn, its blocks as they came, and the results of its calls.
func (c *conversation) Answered(results []provider.ToolResult) {
	c.messages = append(c.messages, message{Role: string(api.Assistant), Content: c.last},
		messageOf(api.Message{Role: api.User, Results: results}))
}

// errDone is the stream's last event, message_stop, read.
var errDone = errors.New("the stream is done")

// event is an event of the stream, as far as gradus reads it: its type; the model that answers,
// in message_start; the block that starts, in content_block_start; a piece of a block, in
// content_block_delta; why it ended, in message_delta; and the tokens of the turn, in both.
type event struct {
	Type    string `json:"type"`
	Message struct {
		Model string `json:"model"`
		Usage *usage `json:"usage"`
	} `json:"message"`
	Usage        *usage `json:"usage"`
	Index        int    `json:"index"`
	ContentBlock struct {
		Type      string          `json:"type"`
		Text      string          `json:"text"`
		Thinking  string          `json:"thinking"`
		Signature string          `json:"signature"`
		Data      string          `json:"data"`
		ID        string          `json:"id"`
		Name      string          `json:"name"`
		Input     json.RawMessage `json:"input"`
	} `json:"content_block"`
	Delta struct {
		Type        string `json:"type"`
		Text        string `json:"text"`
		Thinking    string `json:"thinking"`
		Signature   string `json:"signature"`
		PartialJSON string `json:"partial_json"`
		StopReason  string `json:"stop_reason"`
	} `json:"delta"`
}

// usage is the tokens of a turn as an event gives them: message_start the input and the output so
// far, message_delta the output in all and, from a runtime or a later version, the rest too. A
// field an event does not give is nil, and leaves what an earlier one gave.
type usage struct {
	Input      *int64 `json:"input_tokens"`
	Output     *int64 `json:"output_tokens"`
	CacheRead  *int64 `json:"cache_read_input_tokens"`
	CacheWrite *int64 `json:"cache_creation_input_tokens"`
}

// count takes the fields of the tokens the event gives over those given before.
func (s *stream) count(u *usage) {
	if u == nil {
		return
	}
	s.counted = true
	for _, f := range []struct{ to, from *int64 }{
		{&s.usage.Input, u.Input}, {&s.usage.Output, u.Output}, {&s.usage.CacheRead, u.CacheRead}, {&s.usage.CacheWrite, u.CacheWrite},
	} {
		if f.from != nil {
			*f.to = *f.from
		}
	}
}

// read is the events gradus reads; it passes over the others.
var read = map[string]bool{"message_start": true, "content_block_start": true, "content_block_delta": true, "message_delta": true, "message_stop": true, "error": true}

// part is a block of the model's turn as its pieces come: text, thinking, thinking redacted, or a
// call of a tool.
type part struct {
	kind      string
	text      strings.Builder
	signature string
	data      string
	id        string
	name      string
	given     json.RawMessage
	input     strings.Builder
}

// stream is what a turn's stream gave so far.
type stream struct {
	emit    func(provider.Event)
	model   string
	key     string
	started bool
	parts   []*part
	at      map[int]*part
	reason  string
	done    bool
	// usage is the tokens of the turn so far, and counted says that an event gave them.
	usage   provider.Usage
	counted bool
}

// take is an event of the stream, by the name its "event" line gives it, or by its type if it
// has none. An event of a type gradus does not read — ping, the end of a block, one Anthropic adds
// later — is passed over, as Anthropic's versions ask; so is a block of a kind gradus does not
// read, and its pieces.
func (s *stream) take(name, data string) error {
	if name == "" {
		var unnamed struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal([]byte(data), &unnamed); err != nil {
			return unreadable(err)
		}
		name = unnamed.Type
	}
	switch {
	case !read[name]:
		return nil
	case name == "error":
		return s.failure(data)
	}
	var e event
	if err := json.Unmarshal([]byte(data), &e); err != nil {
		return unreadable(err)
	}
	switch name {
	case "message_start":
		if e.Message.Model != "" {
			s.model = e.Message.Model
		}
		s.count(e.Message.Usage)
		s.start()
	case "content_block_start":
		s.open(e)
	case "content_block_delta":
		s.piece(e)
	case "message_delta":
		if e.Delta.StopReason != "" {
			s.reason = e.Delta.StopReason
		}
		s.count(e.Usage)
	case "message_stop":
		return errDone
	}
	return nil
}

// open is a block started: one of the kinds gradus reads is kept at its index, with what its
// start holds — Anthropic gives it empty, but a runtime may give a text, or a call's input, whole.
func (s *stream) open(e event) {
	b := e.ContentBlock
	switch b.Type {
	case "text", "thinking", "redacted_thinking", "tool_use":
	default:
		return
	}
	p := &part{kind: b.Type, signature: b.Signature, data: b.Data, id: b.ID, name: b.Name, given: b.Input}
	p.text.WriteString(b.Thinking)
	s.at[e.Index] = p
	s.parts = append(s.parts, p)
	if b.Type == "text" && b.Text != "" {
		s.start()
		p.text.WriteString(b.Text)
		s.emit(provider.Delta{Text: b.Text})
	}
}

// piece is a piece of the block at its index: the text, which is given as it comes, the thinking
// and its signature, or a piece of the input of a call. A piece of text whose block was not
// started — a runtime may start none — starts one.
func (s *stream) piece(e event) {
	p := s.at[e.Index]
	d := e.Delta
	if p == nil && d.Type == "text_delta" {
		p = &part{kind: "text"}
		s.at[e.Index] = p
		s.parts = append(s.parts, p)
	}
	if p == nil {
		return
	}
	switch {
	case d.Type == "text_delta" && p.kind == "text" && d.Text != "":
		s.start()
		p.text.WriteString(d.Text)
		s.emit(provider.Delta{Text: d.Text})
	case d.Type == "thinking_delta" && p.kind == "thinking":
		p.text.WriteString(d.Thinking)
	case d.Type == "signature_delta" && p.kind == "thinking":
		p.signature += d.Signature
	case d.Type == "input_json_delta" && p.kind == "tool_use":
		p.input.WriteString(d.PartialJSON)
	}
}

// failure is an error the provider met while streaming, in whatever shape it wrote it: the
// message of its "error", or else the whole event, the key redacted and the text cut. Its type
// rate_limit_error is a limit, as a 429 is; any other, an API overloaded among them, a failure.
func (s *stream) failure(data string) error {
	detail := api.Detail([]byte(data), s.key)
	if detail == "" {
		detail = api.Said(data, s.key)
	}
	var e struct {
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if json.Unmarshal([]byte(data), &e) == nil && e.Error.Type == "rate_limit_error" {
		return fmt.Errorf("%w: the provider: %s", provider.ErrRateLimited, detail)
	}
	return &provider.FailedError{Detail: "the provider: " + detail}
}

// start is the call begun, said once: by message_start, or by the first piece of text of a
// stream that gave none.
func (s *stream) start() {
	if !s.started {
		s.started = true
		s.emit(provider.Started{Model: s.model})
	}
}

// end is the turn's end once its stream has: its text and its calls, if the stream got to its end,
// and why the model stopped. A stream cut off before it gives no turn: the journal keeps messages
// whole.
func (s *stream) end() (api.Answer, error) {
	if !s.done && s.reason == "" {
		return api.Answer{}, &provider.FailedError{Detail: "the stream ended before the answer did"}
	}
	var text strings.Builder
	answer := api.Answer{Stop: stopError(s.reason)}
	for _, p := range s.parts {
		switch p.kind {
		case "text":
			text.WriteString(p.text.String())
		case "tool_use":
			answer.Calls = append(answer.Calls, api.Call{ID: p.id, Name: p.name, Input: p.inputJSON()})
		}
	}
	answer.Text = text.String()
	return answer, nil
}

// inputJSON is the input of a call: its pieces joined; with none, the input its start gave, if it
// gave one; an empty one as an empty object.
func (p *part) inputJSON() json.RawMessage {
	if p.input.Len() == 0 {
		if len(p.given) > 0 && string(p.given) != "null" {
			return p.given
		}
		return json.RawMessage("{}")
	}
	return json.RawMessage(p.input.String())
}

// blocks are the blocks of the turn as the model gave them, in order, to be given back within the
// call: its thinking with its signature unchanged, as the format requires of a turn that called
// tools, its text, and its calls under the ids the calls were given, an input that is no object
// given back as an empty one.
func (s *stream) blocks(calls []api.Call) []any {
	var blocks []any
	n := 0
	for _, p := range s.parts {
		switch p.kind {
		case "text":
			if strings.TrimSpace(p.text.String()) != "" {
				blocks = append(blocks, textBlock{Type: "text", Text: p.text.String()})
			}
		case "thinking":
			blocks = append(blocks, thinkingBlock{Type: "thinking", Thinking: p.text.String(), Signature: p.signature})
		case "redacted_thinking":
			blocks = append(blocks, redactedThinkingBlock{Type: "redacted_thinking", Data: p.data})
		case "tool_use":
			call := calls[n]
			n++
			blocks = append(blocks, toolUseBlock{Type: "tool_use", ID: call.ID, Name: call.Name, Input: provider.Object(call.Input)})
		}
	}
	return blocks
}

// stopError is why the model stopped, as the end of a call: nil for the end of its turn and for
// its calls of tools.
func stopError(reason string) error {
	switch reason {
	case "", "end_turn", "tool_use":
		return nil
	case "max_tokens":
		return &provider.FailedError{Detail: "the answer was cut off at the model's limit of length"}
	}
	return &provider.FailedError{Detail: "the model stopped its answer: " + reason}
}

// unreadable is an event of the stream that is not what its format says.
func unreadable(err error) error {
	return &provider.FailedError{Detail: "read an event of the stream: " + err.Error()}
}
