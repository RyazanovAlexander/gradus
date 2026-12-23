// Package openai is the adapter of the OpenAI-compatible chat completions (DECISIONS.md, entry
// 27): the format that reaches OpenAI, OpenRouter and the local runtimes, Ollama and llama.cpp
// among them, by a base URL, a model and, if the provider asks for one, a key. It is written on
// net/http, streams the answer, and reads nothing from the environment: what it calls with is
// given to New.
//
// The loop of a call is gradus's own, api.Loop: one request a turn of the model, the calls of
// tools it made run and their results sent with the next, as the format writes them.
package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
)

// Name is the provider's name.
const Name = "openai"

// DefaultBaseURL is OpenAI's own API.
const DefaultBaseURL = "https://api.openai.com/v1"

// Config is what a call is made with; a zero field takes its default.
type Config = api.Config

// API is an OpenAI-compatible API as a provider. plain is a server that refused the tokens asked
// for, stream_options: from then on its requests ask for none (DECISIONS.md, entry 42). thoughtless
// is one that refused what its model thought given back: from then on it is given none.
type API struct {
	api.Adapter
	plain       atomic.Bool
	thoughtless atomic.Bool
}

var _ provider.Provider = (*API)(nil)

// New is the API as config reaches it.
func New(config Config) *API {
	return &API{Adapter: api.NewAdapter(config, DefaultBaseURL, "/chat/completions")}
}

// Name is "openai".
func (a *API) Name() string {
	return Name
}

// Call asks the API for the tutor's turn and gives what the model says as it says it: one request
// a turn of the model, in gradus's own loop, api.Loop.
func (a *API) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	return a.Run(ctx, req, func(req provider.Request) api.Format { return a.conversation(req) }, emit)
}

// chatRequest is the body of a request: the model, the system prompt and the conversation as
// messages, the tools, and the answer asked for as a stream, which ends with the tokens of the
// request (DECISIONS.md, entry 42), unless the server refused to be asked. No limit of tokens is
// sent: OpenAI has replaced max_tokens, and a local runtime keeps a limit of its own.
type chatRequest struct {
	Model         string         `json:"model"`
	Messages      []chatMessage  `json:"messages"`
	Tools         []chatTool     `json:"tools,omitempty"`
	Stream        bool           `json:"stream"`
	StreamOptions *streamOptions `json:"stream_options,omitempty"`
}

// streamOptions asks the stream for a last chunk with the tokens of the request.
type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

// chatMessage is a message: the system prompt, the learner's, the model's with its calls of
// tools, or the result of one call, "tool".
type chatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	thought
}

// thought is what the model thought before its turn. The format has no field for it, and each
// server that shows it names its own: llama.cpp and DeepSeek reasoning_content, Ollama, vLLM and
// OpenRouter reasoning. It is given back within the call under the name it came by, and to no
// server that gave none: the chat template of a model that thinks writes it before the calls of
// the turn, and the server's cache holds the turn with it.
type thought struct {
	ReasoningContent words `json:"reasoning_content,omitempty"`
	Reasoning        words `json:"reasoning,omitempty"`
}

// words is a text of a field the format does not set: any value but a string is none.
type words string

// UnmarshalJSON takes a string, and passes over any other value.
func (w *words) UnmarshalJSON(data []byte) error {
	var text string
	if json.Unmarshal(data, &text) == nil {
		*w = words(text)
	}
	return nil
}

// MarshalJSON writes the message with its content, which the format requires, but for a message
// of the model's calls with no text, which has none.
func (m chatMessage) MarshalJSON() ([]byte, error) {
	type plain chatMessage
	if m.Content != "" || len(m.ToolCalls) == 0 {
		return json.Marshal(plain(m))
	}
	return json.Marshal(struct {
		plain
		Content string `json:"content,omitempty"`
	}{plain: plain(m)})
}

type toolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function functionCall `json:"function"`
}

// functionCall is a call's tool and its input, which the format gives as a string of JSON.
type functionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type chatTool struct {
	Type     string       `json:"type"`
	Function functionTool `json:"function"`
}

type functionTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// conversation is a call under way: the messages so far, the tools, the ids of the calls in them,
// and the model's last turn with what it thought before it.
type conversation struct {
	api      *API
	messages []chatMessage
	tools    []chatTool
	turns    int
	ids      api.IDs
	last     api.Answer
	thought  thought
}

var _ api.Format = (*conversation)(nil)

// conversation is the request's context in the format's messages and tools.
func (a *API) conversation(req provider.Request) *conversation {
	c := &conversation{api: a, messages: []chatMessage{{Role: "system", Content: api.System(req)}}}
	history := api.Conversation(api.Dated(req))
	c.ids = api.Taken(history)
	for _, m := range history {
		c.messages = append(c.messages, messages(m)...)
	}
	for _, t := range req.Tools {
		c.tools = append(c.tools, chatTool{Type: "function", Function: functionTool{Name: t.Name, Description: t.Description, Parameters: t.Schema}})
	}
	return c
}

// messages is a message of the conversation as the format writes it: the model's text and calls in
// one message; the results of its calls each in a message of its own, then the learner's text.
func messages(m api.Message) []chatMessage {
	if m.Role == api.Assistant {
		message := chatMessage{Role: "assistant", Content: m.Text}
		for _, call := range m.Calls {
			message.ToolCalls = append(message.ToolCalls, toolCall{ID: call.ID, Type: "function", Function: functionCall{
				Name:      call.Name,
				Arguments: string(provider.Object(call.Input)),
			}})
		}
		return []chatMessage{message}
	}
	var out []chatMessage
	for _, result := range m.Results {
		out = append(out, chatMessage{Role: "tool", ToolCallID: result.ID, Content: result.Text})
	}
	if m.Text != "" {
		out = append(out, chatMessage{Role: "user", Content: m.Text})
	}
	return out
}

// Turn is one request of the call and its stream read to the end.
func (c *conversation) Turn(ctx context.Context, emit func(provider.Event)) (api.Answer, error) {
	a := c.api
	c.turns++
	header := http.Header{}
	if a.Key != "" {
		header.Set("Authorization", "Bearer "+a.Key)
	}
	body := chatRequest{Model: a.Model, Messages: c.messages, Tools: c.tools, Stream: true}
	if !a.plain.Load() {
		body.StreamOptions = &streamOptions{IncludeUsage: true}
	}
	post := api.Post{URL: a.URL, Header: header, Key: a.Key, Body: body}
	resp, err := api.Send(ctx, a.Client, post)
	for err != nil && c.without(&body, err) {
		post.Body = body
		resp, err = api.Send(ctx, a.Client, post)
	}
	if err != nil {
		return api.Answer{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	s := &stream{emit: emit, model: a.Model, key: a.Key, at: map[int]*pending{}}
	// The tokens a chunk gave are given however the stream ends: the provider counted them.
	defer func() {
		if s.usage != nil {
			emit(*s.usage)
		}
	}()
	switch err := api.ReadEvents(resp.Body, s.take); {
	case errors.Is(err, errDone):
		s.done = true
	case err != nil:
		var failed *provider.FailedError
		if errors.As(err, &failed) {
			return api.Answer{}, err
		}
		return api.Answer{}, &provider.FailedError{Detail: "read the stream: " + err.Error()}
	}
	answer, err := s.end()
	if err != nil {
		return api.Answer{}, err
	}
	c.ids.Give(answer.Calls, c.turns)
	c.last = answer
	c.thought = thought{ReasoningContent: words(s.reasoningContent.String()), Reasoning: words(s.reasoning.String())}
	return answer, nil
}

// without takes out of the body a field the server refused, by the error it answered with, and says
// whether it took one: a server that validates the body strictly may refuse a field it does not
// know, and neither the tokens nor what the model thought is worth the call, which is made again
// without, as the later ones are.
func (c *conversation) without(body *chatRequest, err error) bool {
	var failed *provider.FailedError
	if !errors.As(err, &failed) {
		return false
	}
	if body.StreamOptions != nil && strings.Contains(failed.Detail, "stream_options") {
		c.api.plain.Store(true)
		body.StreamOptions = nil
		return true
	}
	if !strings.Contains(failed.Detail, "reasoning") {
		return false
	}
	// The messages of the body are the conversation's own: the next turn has them without it too.
	took := false
	for i := range c.messages {
		took = took || c.messages[i].thought != thought{}
		c.messages[i].thought = thought{}
	}
	if took {
		c.api.thoughtless.Store(true)
	}
	return took
}

// Answered adds the model's last turn, with what it thought before it, and the results of its calls.
func (c *conversation) Answered(results []provider.ToolResult) {
	turn := messages(api.Message{Role: api.Assistant, Text: c.last.Text, Calls: c.last.Calls})
	if !c.api.thoughtless.Load() {
		turn[0].thought = c.thought
	}
	c.messages = append(c.messages, turn...)
	c.messages = append(c.messages, messages(api.Message{Role: api.User, Results: results})...)
}

// errDone is the stream's last event, "[DONE]", read.
var errDone = errors.New("the stream is done")

// chunk is an event of the stream: the model that answers, a piece of the text and of the calls of
// tools of the first choice and why it ended, the tokens of the request, which the last one gives
// — the input with those read from the cache among them —, or an error the provider met while
// streaming.
type chunk struct {
	Model   string `json:"model"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			thought
			Content   string `json:"content"`
			ToolCalls []struct {
				Index    int    `json:"index"`
				ID       string `json:"id"`
				Function struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		Prompt     int64 `json:"prompt_tokens"`
		Completion int64 `json:"completion_tokens"`
		Details    *struct {
			Cached int64 `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
	Error json.RawMessage `json:"error"`
}

// pending is a call of a tool whose pieces are still coming.
type pending struct {
	id        string
	name      string
	arguments strings.Builder
}

// stream is what a turn's stream gave so far.
type stream struct {
	emit    func(provider.Event)
	model   string
	key     string
	started bool
	text    strings.Builder
	// reasoningContent and reasoning are what the model thought, by the field it came in.
	reasoningContent strings.Builder
	reasoning        strings.Builder
	calls            []*pending
	at               map[int]*pending
	reason           string
	done             bool
	// usage is the tokens of the request, once a chunk gave them.
	usage *provider.Usage
}

// take is an event of the stream.
func (s *stream) take(_, data string) error {
	if data == "[DONE]" {
		return errDone
	}
	var c chunk
	if err := json.Unmarshal([]byte(data), &c); err != nil {
		return &provider.FailedError{Detail: "read an event of the stream: " + err.Error()}
	}
	if len(c.Error) > 0 && string(c.Error) != "null" {
		detail := api.Detail([]byte(data), s.key)
		if detail == "" {
			detail = api.Said(string(c.Error), s.key)
		}
		return &provider.FailedError{Detail: "the provider: " + detail}
	}
	if !s.started {
		s.started = true
		if c.Model != "" {
			s.model = c.Model
		}
		s.emit(provider.Started{Model: s.model})
	}
	if u := c.Usage; u != nil {
		cached := int64(0)
		if u.Details != nil {
			cached = u.Details.Cached
		}
		s.usage = &provider.Usage{Input: max(0, u.Prompt-cached), Output: u.Completion, CacheRead: cached}
	}
	for _, choice := range c.Choices {
		if choice.Index != 0 {
			continue
		}
		if choice.Delta.Content != "" {
			s.text.WriteString(choice.Delta.Content)
			s.emit(provider.Delta{Text: choice.Delta.Content})
		}
		s.reasoningContent.WriteString(string(choice.Delta.ReasoningContent))
		s.reasoning.WriteString(string(choice.Delta.Reasoning))
		for _, piece := range choice.Delta.ToolCalls {
			s.piece(piece.Index, piece.ID, piece.Function.Name, piece.Function.Arguments)
		}
		if choice.FinishReason != "" {
			s.reason = choice.FinishReason
		}
	}
	return nil
}

// piece is a piece of a call of a tool at the index. The first piece of a call gives its id and its
// name, the rest of the pieces of its input, and may give the id and the name again. A piece at an
// index taken is a call of its own if it gives another id, or, with no id, a name once the input
// of the call there is whole: a runtime that streams each call whole may number none.
func (s *stream) piece(index int, id, name, arguments string) {
	p := s.at[index]
	if p == nil || id != "" && p.id != "" && id != p.id || id == "" && name != "" && p.name != "" && json.Valid([]byte(p.arguments.String())) {
		p = &pending{id: id}
		s.at[index] = p
		s.calls = append(s.calls, p)
	}
	if p.id == "" {
		p.id = id
	}
	if p.name == "" {
		p.name = name
	}
	p.arguments.WriteString(arguments)
}

// end is the turn's end once its stream has: its text and its calls, if the stream got to its end,
// and why the model stopped. A stream cut off before it gives no turn: the journal keeps messages
// whole. A runtime may end a turn of calls with "stop", as with its end.
func (s *stream) end() (api.Answer, error) {
	if !s.done && s.reason == "" {
		return api.Answer{}, &provider.FailedError{Detail: "the stream ended before the answer did"}
	}
	answer := api.Answer{Text: s.text.String()}
	for _, p := range s.calls {
		input := p.arguments.String()
		if input == "" {
			input = "{}"
		}
		answer.Calls = append(answer.Calls, api.Call{ID: p.id, Name: p.name, Input: json.RawMessage(input)})
	}
	switch s.reason {
	case "", "stop", "tool_calls":
	case "length":
		answer.Stop = &provider.FailedError{Detail: "the answer was cut off at the model's limit of length"}
	default:
		answer.Stop = &provider.FailedError{Detail: "the model stopped its answer: " + s.reason}
	}
	return answer, nil
}
