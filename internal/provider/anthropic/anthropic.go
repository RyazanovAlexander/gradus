// Package anthropic is the adapter of Anthropic's messages (DECISIONS.md, entry 27): the format
// of Anthropic's own API, which Ollama, llama.cpp and LM Studio also answer at /v1/messages, by a
// base URL, a model and, if the provider asks for one, a key. It is written on net/http, streams
// the answer, and reads nothing from the environment: what it calls with is given to New.
//
// The loop of a call is gradus's own: one request a turn. Until gradus gives the model tools, a
// turn is the whole call.
package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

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

// MaxTokens is the limit of tokens of an answer, which the format requires: room for a model's
// thinking, which counts against it, and a short turn of the tutor, well below what any current
// model allows.
const MaxTokens = 16000

// Config is what a call is made with; a zero field takes its default.
type Config struct {
	// BaseURL is where the API is, the address before /v1/messages: by default DefaultBaseURL.
	BaseURL string
	// Model is the model asked for, by the provider's name of it.
	Model string
	// Key is the key sent in x-api-key; "" sends none, as a local model needs.
	Key string
	// Client sends the requests: by default api.Client, which follows no redirect.
	Client *http.Client
	// Timeout is how long a call may take: by default api.DefaultTimeout.
	Timeout time.Duration
}

// API is an API of Anthropic's messages as a provider.
type API struct {
	url     string
	model   string
	key     string
	client  *http.Client
	timeout time.Duration
}

var _ provider.Provider = (*API)(nil)

// New is the API as config reaches it.
func New(config Config) *API {
	a := &API{url: config.BaseURL, model: config.Model, key: config.Key, client: config.Client, timeout: config.Timeout}
	if a.url == "" {
		a.url = DefaultBaseURL
	}
	a.url = strings.TrimSuffix(a.url, "/") + "/v1/messages"
	if a.client == nil {
		a.client = api.Client()
	}
	if a.timeout <= 0 {
		a.timeout = api.DefaultTimeout
	}
	return a
}

// Name is "anthropic".
func (a *API) Name() string {
	return Name
}

// Call asks the API for the tutor's turn and gives what the model says as it says it.
func (a *API) Call(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	if err := req.Check(); err != nil {
		return err
	}
	limited, cancel := context.WithTimeoutCause(ctx, a.timeout, provider.ErrTimeout)
	defer cancel()
	err := a.turn(limited, req, emit)
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(context.Cause(limited), provider.ErrTimeout):
		return provider.ErrTimeout
	}
	return err
}

// messagesRequest is the body of a request: the model, the limit of tokens the format requires,
// the system prompt, the conversation as messages, and the answer asked for as a stream.
type messagesRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system"`
	Messages  []message `json:"messages"`
	Stream    bool      `json:"stream"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// turn is one request of the call and its stream read to the end.
func (a *API) turn(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	var messages []message
	for _, m := range api.Conversation(req.Turns) {
		messages = append(messages, message{Role: string(m.Role), Content: m.Text})
	}
	header := http.Header{}
	header.Set("anthropic-version", Version)
	if a.key != "" {
		header.Set("x-api-key", a.key)
	}
	resp, err := api.Send(ctx, a.client, api.Post{
		URL:    a.url,
		Header: header,
		Key:    a.key,
		Body:   messagesRequest{Model: a.model, MaxTokens: MaxTokens, System: api.System(req), Messages: messages, Stream: true},
	})
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	s := &stream{emit: emit, model: a.model, key: a.key}
	switch err := api.ReadEvents(resp.Body, s.take); {
	case errors.Is(err, errDone):
		s.done = true
	case err != nil:
		var failed *provider.FailedError
		if errors.As(err, &failed) || errors.Is(err, provider.ErrRateLimited) {
			return err
		}
		return &provider.FailedError{Detail: "read the stream: " + err.Error()}
	}
	return s.end()
}

// errDone is the stream's last event, message_stop, read.
var errDone = errors.New("the stream is done")

// event is an event of the stream, as far as gradus reads it: its type; the model that answers,
// in message_start; a piece of the answer, in content_block_delta; why it ended, in
// message_delta.
type event struct {
	Type    string `json:"type"`
	Message struct {
		Model string `json:"model"`
	} `json:"message"`
	Delta struct {
		Type       string `json:"type"`
		Text       string `json:"text"`
		StopReason string `json:"stop_reason"`
	} `json:"delta"`
}

// read is the events gradus reads; it passes over the others.
var read = map[string]bool{"message_start": true, "content_block_delta": true, "message_delta": true, "message_stop": true, "error": true}

// stream is what a turn's stream gave so far.
type stream struct {
	emit    func(provider.Event)
	model   string
	key     string
	started bool
	text    strings.Builder
	reason  string
	done    bool
}

// take is an event of the stream, by the name its "event" line gives it, or by its type if it
// has none. An event of a type gradus does not read — ping, the start and the end of a block, one
// Anthropic adds later — is passed over, as Anthropic's versions ask; so is a piece of a block
// that is not text, such as the model's thinking.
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
		s.start()
	case "content_block_delta":
		if e.Delta.Type == "text_delta" && e.Delta.Text != "" {
			s.start()
			s.text.WriteString(e.Delta.Text)
			s.emit(provider.Delta{Text: e.Delta.Text})
		}
	case "message_delta":
		if e.Delta.StopReason != "" {
			s.reason = e.Delta.StopReason
		}
	case "message_stop":
		return errDone
	}
	return nil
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

// end is the turn's end once its stream has: the message whole, if the stream got to its end,
// and why the model stopped. A stream cut off before it gives no message: the journal keeps
// messages whole. A model that stopped before any text — its limit spent on thinking — is told by
// why it stopped.
func (s *stream) end() error {
	if !s.done && s.reason == "" {
		return &provider.FailedError{Detail: "the stream ended before the answer did"}
	}
	stopped := stopError(s.reason)
	if s.text.Len() == 0 {
		if stopped != nil {
			return stopped
		}
		return &provider.FailedError{Detail: "the model answered with no text"}
	}
	s.emit(provider.Message{Text: s.text.String()})
	return stopped
}

// stopError is why the model stopped, as the end of a call: nil for the end of its turn.
func stopError(reason string) error {
	switch reason {
	case "", "end_turn":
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
