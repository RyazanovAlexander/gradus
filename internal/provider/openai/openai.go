// Package openai is the adapter of the OpenAI-compatible chat completions (DECISIONS.md, entry
// 27): the format that reaches OpenAI, OpenRouter and the local runtimes, Ollama and llama.cpp
// among them, by a base URL, a model and, if the provider asks for one, a key. It is written on
// net/http, streams the answer, and reads nothing from the environment: what it calls with is
// given to New.
//
// The loop of a call is gradus's own: one request a turn. Until gradus gives the model tools, a
// turn is the whole call.
package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
)

// Name is the provider's name.
const Name = "openai"

// DefaultBaseURL is OpenAI's own API.
const DefaultBaseURL = "https://api.openai.com/v1"

// Config is what a call is made with; a zero field takes its default.
type Config struct {
	// BaseURL is where the API is, the path before /chat/completions: by default DefaultBaseURL.
	BaseURL string
	// Model is the model asked for, by the provider's name of it.
	Model string
	// Key is the key sent as a bearer token; "" sends none, as a local model needs.
	Key string
	// Client sends the requests: by default api.Client, which follows no redirect.
	Client *http.Client
	// Timeout is how long a call may take: by default api.DefaultTimeout.
	Timeout time.Duration
}

// API is an OpenAI-compatible API as a provider.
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
	a.url = strings.TrimSuffix(a.url, "/") + "/chat/completions"
	if a.client == nil {
		a.client = api.Client()
	}
	if a.timeout <= 0 {
		a.timeout = api.DefaultTimeout
	}
	return a
}

// Name is "openai".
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

// chatRequest is the body of a request: the model, the system prompt and the conversation as
// messages, and the answer asked for as a stream. No limit of tokens is sent: OpenAI has
// replaced max_tokens, and a local runtime keeps a limit of its own.
type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// turn is one request of the call and its stream read to the end.
func (a *API) turn(ctx context.Context, req provider.Request, emit func(provider.Event)) error {
	messages := []chatMessage{{Role: "system", Content: api.System(req)}}
	for _, m := range api.Conversation(req.Turns) {
		messages = append(messages, chatMessage{Role: string(m.Role), Content: m.Text})
	}
	header := http.Header{}
	if a.key != "" {
		header.Set("Authorization", "Bearer "+a.key)
	}
	resp, err := api.Send(ctx, a.client, api.Post{
		URL:    a.url,
		Header: header,
		Key:    a.key,
		Body:   chatRequest{Model: a.model, Messages: messages, Stream: true},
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
		if errors.As(err, &failed) {
			return err
		}
		return &provider.FailedError{Detail: "read the stream: " + err.Error()}
	}
	return s.end()
}

// errDone is the stream's last event, "[DONE]", read.
var errDone = errors.New("the stream is done")

// chunk is an event of the stream: the model that answers, a piece of the text of the first
// choice and why it ended, or an error the provider met while streaming.
type chunk struct {
	Model   string `json:"model"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error json.RawMessage `json:"error"`
}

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
			detail = api.Redact(string(c.Error), s.key)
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
	for _, choice := range c.Choices {
		if choice.Index != 0 {
			continue
		}
		if choice.Delta.Content != "" {
			s.text.WriteString(choice.Delta.Content)
			s.emit(provider.Delta{Text: choice.Delta.Content})
		}
		if choice.FinishReason != "" {
			s.reason = choice.FinishReason
		}
	}
	return nil
}

// end is the turn's end once its stream has: the message whole, if the stream got to its end,
// and why the model stopped. A stream cut off before it gives no message: the journal keeps
// messages whole.
func (s *stream) end() error {
	if !s.done && s.reason == "" {
		return &provider.FailedError{Detail: "the stream ended before the answer did"}
	}
	if s.text.Len() == 0 {
		return &provider.FailedError{Detail: "the model answered with no text"}
	}
	s.emit(provider.Message{Text: s.text.String()})
	switch s.reason {
	case "", "stop":
		return nil
	case "length":
		return &provider.FailedError{Detail: "the answer was cut off at the model's limit of length"}
	}
	return &provider.FailedError{Detail: "the model stopped its answer: " + s.reason}
}
