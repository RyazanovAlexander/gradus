package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
)

// The streams of testdata/: answer.sse as Anthropic's API writes one — a block of thinking whose
// text is left out, a ping, then the text —, and local.sse as a local runtime does, with no ping
// and no thinking.
func fixture(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

var at = time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)

// request is a request of two turns of the learner in a row: a call that failed between them.
var request = provider.Request{
	System: "You are the tutor.",
	Turns: []provider.Turn{
		{By: provider.Learner, At: at, Text: "Go"},
		{By: provider.Learner, At: at.Add(time.Minute), Text: "Ау?"},
	},
	Now: at.Add(2 * time.Minute),
}

// received is a request the server was sent.
type received struct {
	path   string
	header http.Header
	body   messagesRequest
}

// serve is an API that keeps what it is sent and answers it with the status and the body, a
// stream of events unless the status is a refusal.
func serve(t *testing.T, status int, body string) (*httptest.Server, chan received) {
	t.Helper()
	got := make(chan received, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r0 := received{path: r.URL.Path, header: r.Header}
		if err := json.NewDecoder(r.Body).Decode(&r0.body); err != nil {
			t.Error(err)
		}
		got <- r0
		w.Header().Set("Content-Type", "text/event-stream")
		if status >= 400 {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return server, got
}

func call(t *testing.T, a *API) ([]provider.Event, error) {
	t.Helper()
	var events []provider.Event
	err := a.Call(context.Background(), request, func(e provider.Event) { events = append(events, e) })
	return events, err
}

func TestAnAnswerIsStreamed(t *testing.T) {
	server, got := serve(t, http.StatusOK, fixture(t, "answer.sse"))
	events, err := call(t, asAnthropic(New(Config{BaseURL: server.URL, Model: "claude-opus-5-5", Key: "sk-ant-test"})))
	if err != nil {
		t.Fatal(err)
	}
	want := []provider.Event{
		provider.Started{Model: "claude-opus-5-5"},
		provider.Delta{Text: "Привет"},
		provider.Delta{Text: "! Зачем вам Go?"},
		// The tokens of the turn: message_start's, its output taken over by message_delta's.
		provider.Usage{Input: 52, Output: 24, CacheRead: 4000, CacheWrite: 300},
		provider.Message{Text: "Привет! Зачем вам Go?"},
	}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events\n%#v\nwant\n%#v", events, want)
	}

	r := <-got
	if r.path != "/v1/messages" {
		t.Errorf("the path is %s", r.path)
	}
	if r.header.Get("x-api-key") != "sk-ant-test" || r.header.Get("anthropic-version") != "2026-10-21" {
		t.Errorf("the headers are %v", r.header)
	}
	if auth, ok := r.header["Authorization"]; ok {
		t.Errorf("the key is sent in Authorization too: %q", auth)
	}
	// The system prompt and the last message, which ends with today's date, are marked for the cache.
	body := decoded(t, messagesRequest{
		Model:     "claude-opus-5-5",
		MaxTokens: 64000,
		System:    []textBlock{{Type: "text", Text: "You are the tutor.\n\nEach message of the learner opens with a line of the time it was written. A text that opens with a line [gradus] is not the learner's but gradus's, the program that runs you: what it says of the course as it stands.", Cache: marked}},
		Messages: []message{{Role: "user", Content: []any{textBlock{
			Type:  "text",
			Text:  "2026-12-08 15:30 +00:00\nGo\n\n2026-12-08 15:31 +00:00\nАу?\n\n[gradus]\n2026-12-08 15:32 +00:00\nToday is Tuesday, 2026-12-08.",
			Cache: marked,
		}}}},
		Stream: true,
	})
	if !reflect.DeepEqual(r.body, body) {
		t.Errorf("the body is\n%+v\nwant\n%+v", r.body, body)
	}
}

func TestALocalRuntimeIsCalledWithNoKey(t *testing.T) {
	server, got := serve(t, http.StatusOK, fixture(t, "local.sse"))
	events, err := call(t, New(Config{BaseURL: server.URL + "/", Model: "qwen3:8b"}))
	// A runtime may give the input only in message_delta.
	want := []provider.Event{provider.Started{Model: "qwen3:8b"}, provider.Delta{Text: "Hi"}, provider.Usage{Input: 40, Output: 2}, provider.Message{Text: "Hi"}}
	if err != nil || !reflect.DeepEqual(events, want) {
		t.Errorf("events %#v, %v", events, err)
	}
	r := <-got
	if _, ok := r.header["X-Api-Key"]; ok || r.path != "/v1/messages" {
		t.Errorf("with no key the request is %s with %v", r.path, r.header)
	}
	// A runtime is sent its system prompt as a text, no mark of the cache, and a lower limit of an answer.
	if r.body.MaxTokens != 16000 || r.body.System != api.System(request) || !reflect.DeepEqual(r.body.Messages, []message{{Role: "user", Content: "2026-12-08 15:30 +00:00\nGo\n\n2026-12-08 15:31 +00:00\nАу?\n\n[gradus]\n2026-12-08 15:32 +00:00\nToday is Tuesday, 2026-12-08."}}) {
		t.Errorf("a runtime is sent %+v", r.body)
	}
}

func TestTheModelIsTheOneThatAnswers(t *testing.T) {
	stream := `data: {"type":"message_start","message":{"model":"claude-opus-5-5"}}` + "\n\n" +
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hi"}}` + "\n\n" +
		`data: {"type":"message_stop"}` + "\n\n"
	server, _ := serve(t, http.StatusOK, stream)
	events, err := call(t, New(Config{BaseURL: server.URL, Model: "claude-opus"}))
	if err != nil || len(events) != 3 || events[0] != (provider.Started{Model: "claude-opus-5-5"}) {
		t.Errorf("events %#v, %v", events, err)
	}
}

func TestAStreamThatNamesNoModelIsTheOneAskedFor(t *testing.T) {
	for _, stream := range []string{
		"event: content_block_delta\ndata: {\"delta\":{\"type\":\"text_delta\",\"text\":\"Hi\"}}\n\nevent: message_stop\ndata: {}\n\n",
		"event: message_start\ndata: {\"message\":{}}\n\nevent: content_block_delta\ndata: {\"delta\":{\"type\":\"text_delta\",\"text\":\"Hi\"}}\n\nevent: message_stop\ndata: {}\n\n",
	} {
		server, _ := serve(t, http.StatusOK, stream)
		events, err := call(t, New(Config{BaseURL: server.URL, Model: "local"}))
		if err != nil || len(events) != 3 || events[0] != (provider.Started{Model: "local"}) {
			t.Errorf("events %#v, %v", events, err)
		}
	}
}

func TestWhatIsNotTextIsPassedOver(t *testing.T) {
	stream := "event: content_block_delta\ndata: {\"delta\":{\"type\":\"thinking_delta\",\"thinking\":\"hm\"}}\n\n" +
		"event: content_block_delta\ndata: {\"delta\":{\"type\":\"text_delta\",\"text\":\"A\"}}\n\n" +
		"event: something_new\ndata: {\"delta\":\"not an object\"}\n\n" +
		"event: content_block_delta\ndata: {\"delta\":{\"type\":\"citations_delta\",\"citation\":{}}}\n\n" +
		"event: message_stop\ndata: {}\n\n"
	server, _ := serve(t, http.StatusOK, stream)
	events, err := call(t, New(Config{BaseURL: server.URL, Model: "m"}))
	if err != nil || events[len(events)-1] != (provider.Message{Text: "A"}) {
		t.Errorf("events %#v, %v", events, err)
	}
}

func TestAnAnswerThatDidNotEndFails(t *testing.T) {
	text := "event: content_block_delta\ndata: {\"delta\":{\"type\":\"text_delta\",\"text\":\"Hi\"}}\n\n"
	stop := func(reason string) string {
		return "event: message_delta\ndata: {\"delta\":{\"stop_reason\":\"" + reason + "\"}}\n\n"
	}
	end := "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	cases := []struct {
		name    string
		stream  string
		message bool
		detail  string
	}{
		{"cut off by its length", text + stop("max_tokens") + end, true, "the answer was cut off at the model's limit of length"},
		{"refused", text + stop("refusal") + end, true, "the model stopped its answer: refusal"},
		{"cut off by the stream's end", text, false, "the stream ended before the answer did"},
		{"with no text", stop("end_turn") + end, false, "the model answered with no text"},
		{"with no event", end, false, "the model answered with no text"},
		{"by its length with no text", "event: content_block_delta\ndata: {\"delta\":{\"type\":\"thinking_delta\",\"thinking\":\"\"}}\n\n" + stop("max_tokens") + end, false, "the answer was cut off at the model's limit of length"},
		{"refused with no text", stop("refusal") + end, false, "the model stopped its answer: refusal"},
		{"by an error of another shape", text + "event: error\ndata: {\"type\":\"error\",\"message\":\"model not loaded\"}\n\n", false, `the provider: {"type":"error","message":"model not loaded"}`},
		{"overloaded", text + "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"overloaded_error\",\"message\":\"Overloaded\"}}\n\n", false, "the provider: Overloaded"},
		{"by an error of no message", text + "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"api_error\"}}\n\n", false, `the provider: {"type":"error","error":{"type":"api_error"}}`},
		{"by an event that is no JSON", "event: message_delta\ndata: {\n\n", false, "read an event of the stream: unexpected end of JSON input"},
		{"by an unnamed event that is no JSON", "data: {\n\n", false, "read an event of the stream: unexpected end of JSON input"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			server, _ := serve(t, http.StatusOK, c.stream)
			events, err := call(t, New(Config{BaseURL: server.URL, Model: "m"}))
			var failed *provider.FailedError
			if !errors.As(err, &failed) || failed.Detail != c.detail {
				t.Errorf("the call ended with %v, want %q", err, c.detail)
			}
			message := len(events) > 0 && events[len(events)-1] == provider.Event(provider.Message{Text: "Hi"})
			if message != c.message {
				t.Errorf("events %#v: a message %v, want %v", events, message, c.message)
			}
		})
	}
}

func TestALimitInTheStreamIsTheAPIs(t *testing.T) {
	stream := "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"rate_limit_error\",\"message\":\"Number of request tokens has exceeded your rate limit\"}}\n\n"
	server, _ := serve(t, http.StatusOK, stream)
	_, err := call(t, New(Config{BaseURL: server.URL, Model: "m"}))
	if !errors.Is(err, provider.ErrRateLimited) || !strings.Contains(err.Error(), "exceeded your rate limit") {
		t.Errorf("a limit in the stream is %v", err)
	}
}

func TestAnErrorBeforeTheStreamIsTheAPIs(t *testing.T) {
	server, _ := serve(t, http.StatusUnauthorized, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`)
	_, err := call(t, New(Config{BaseURL: server.URL, Model: "m", Key: "sk-ant-test"}))
	if !errors.Is(err, provider.ErrUnauthorized) || !strings.Contains(err.Error(), "invalid x-api-key") {
		t.Errorf("a refused key is %v", err)
	}
	server, _ = serve(t, http.StatusTooManyRequests, `{"type":"error","error":{"type":"rate_limit_error","message":"Rate limited"}}`)
	if _, err := call(t, New(Config{BaseURL: server.URL, Model: "m"})); !errors.Is(err, provider.ErrRateLimited) {
		t.Errorf("a limit is %v", err)
	}
	server, _ = serve(t, 529, `{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`)
	_, err = call(t, New(Config{BaseURL: server.URL, Model: "m"}))
	var failed *provider.FailedError
	if !errors.As(err, &failed) || !strings.Contains(failed.Detail, "529") || !strings.HasSuffix(failed.Detail, ": Overloaded") {
		t.Errorf("an API overloaded is %v", err)
	}
}

// hold is an API that starts its stream and then holds it open until the request ends.
func hold(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: content_block_delta\ndata: {\"delta\":{\"type\":\"text_delta\",\"text\":\"Hi\"}}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	return server
}

func TestACallThatRunsOutOfItsTimeIsStopped(t *testing.T) {
	a := New(Config{BaseURL: hold(t).URL, Model: "m", Timeout: 50 * time.Millisecond})
	if _, err := call(t, a); !errors.Is(err, provider.ErrTimeout) {
		t.Errorf("a call past its time ended with %v", err)
	}
}

func TestACallEndsWithGradus(t *testing.T) {
	a := New(Config{BaseURL: hold(t).URL, Model: "m"})
	ctx, cancel := context.WithCancel(context.Background())
	err := a.Call(ctx, request, func(e provider.Event) {
		if _, ok := e.(provider.Delta); ok {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("a call stopped by gradus ended with %v", err)
	}
}

func TestARequestWithNoTurnIsNotSent(t *testing.T) {
	a := New(Config{BaseURL: "http://127.0.0.1:1", Model: "m"})
	if err := a.Call(context.Background(), provider.Request{System: "s", Now: at}, nil); err == nil {
		t.Error("a request with no turn was called")
	}
}

func TestTheDefaults(t *testing.T) {
	a := New(Config{Model: "m"})
	if a.Name() != "anthropic" || a.URL != "https://api.anthropic.com/v1/messages" || a.Timeout != 5*time.Minute || a.Client == nil {
		t.Errorf("the defaults are %+v", a)
	}
}

func TestAnErrorInTheStreamHoldsNoKey(t *testing.T) {
	for _, stream := range []string{
		"event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"api_error\",\"message\":\"the key sk-ant-test is over its quota\"}}\n\n",
		"event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"sk-ant-test\"}}\n\n",
		"event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"rate_limit_error\",\"message\":\"sk-ant-test\"}}\n\n",
	} {
		server, _ := serve(t, http.StatusOK, stream)
		_, err := call(t, New(Config{BaseURL: server.URL, Model: "m", Key: "sk-ant-test"}))
		if err == nil || strings.Contains(err.Error(), "sk-ant-test") || !strings.Contains(err.Error(), "[the key]") {
			t.Errorf("an error that echoes the key is %v", err)
		}
	}
}

func TestARedirectIsNotFollowedByDefault(t *testing.T) {
	server := httptest.NewServer(http.RedirectHandler("http://127.0.0.1:1/v1/messages", http.StatusTemporaryRedirect))
	defer server.Close()
	_, err := call(t, New(Config{BaseURL: server.URL, Model: "m", Key: "sk-ant-test"}))
	var failed *provider.FailedError
	if !errors.As(err, &failed) || !strings.HasPrefix(failed.Detail, "307 Temporary Redirect") {
		t.Errorf("a redirect ended with %v", err)
	}
}

func TestAnErrorInTheStreamIsCut(t *testing.T) {
	stream := "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"api_error\",\"echo\":\"" + strings.Repeat("я", 4000) + "\"}}\n\n"
	server, _ := serve(t, http.StatusOK, stream)
	_, err := call(t, New(Config{BaseURL: server.URL, Model: "m"}))
	var failed *provider.FailedError
	if !errors.As(err, &failed) || len(failed.Detail) > 1100 || !strings.HasSuffix(failed.Detail, "…") {
		t.Errorf("a long error is %d bytes: %.60q", len(failed.Detail), failed.Detail)
	}
}

func TestTheTokensOfAStreamCutOffAreGivenStill(t *testing.T) {
	stream := "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"model\":\"m\",\"usage\":{\"input_tokens\":40000,\"output_tokens\":1}}}\n\n"
	server, _ := serve(t, http.StatusOK, stream)
	events, err := call(t, New(Config{BaseURL: server.URL, Model: "m", Key: "k"}))
	if err == nil {
		t.Fatal("a stream cut off before its end answered")
	}
	if last := events[len(events)-1]; last != (provider.Usage{Input: 40000, Output: 1}) {
		t.Errorf("the events end with %#v, want the tokens message_start gave", last)
	}
}

// decoded is a body as the server reads it back.
func decoded(t *testing.T, body messagesRequest) messagesRequest {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	var out messagesRequest
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestAMarkGoesOnTheBlockAskedForIfItTakesOne(t *testing.T) {
	call := toolUseBlock{Type: "tool_use", ID: "t1", Name: "run", Input: json.RawMessage(`{}`)}
	got := mark(message{Role: "assistant", Content: []any{textBlock{Type: "text", Text: "a"}, call}}, 2)
	call.Cache = marked
	if want := (message{Role: "assistant", Content: []any{textBlock{Type: "text", Text: "a"}, call}}); !reflect.DeepEqual(got, want) {
		t.Errorf("marked %+v, want %+v", got, want)
	}
	// A mark on a block before the last leaves those after it as they are, and the message given too.
	two := message{Role: "user", Content: []any{textBlock{Type: "text", Text: "a"}, textBlock{Type: "text", Text: "b"}}}
	want := message{Role: "user", Content: []any{textBlock{Type: "text", Text: "a", Cache: marked}, textBlock{Type: "text", Text: "b"}}}
	if got := mark(two, 1); !reflect.DeepEqual(got, want) || two.Content.([]any)[0].(textBlock).Cache != nil {
		t.Errorf("the first block marked: %+v, of %+v", got, two)
	}
	// Thinking takes no mark, and nothing is left to mark.
	thinking := message{Role: "assistant", Content: []any{thinkingBlock{Type: "thinking", Thinking: "hm"}}}
	if got := mark(thinking, 1); !reflect.DeepEqual(got, thinking) {
		t.Errorf("thinking marked: %+v", got)
	}
	if empty := (message{Role: "user", Content: []any{}}); !reflect.DeepEqual(mark(empty, 0), empty) {
		t.Errorf("an empty message marked: %+v", mark(empty, 0))
	}
}

// asAnthropic is the adapter as it is to Anthropic's own API, with the marks of the cache and its limit of
// an answer, though its base URL is a test's server.
func asAnthropic(a *API) *API {
	a.own = true
	return a
}

func TestOnlyAnthropicsOwnAPIIsToldApart(t *testing.T) {
	for base, want := range map[string]bool{"": true, DefaultBaseURL: true, DefaultBaseURL + "/": true, "http://localhost:11434": false} {
		if got := New(Config{BaseURL: base}).own; got != want {
			t.Errorf("the base URL %q is taken for Anthropic's own: %v", base, got)
		}
	}
}
