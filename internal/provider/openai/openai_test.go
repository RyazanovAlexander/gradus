package openai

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
)

// The streams of testdata/: answer.sse as Ollama's OpenAI-compatible API writes one, and
// openai.sse as OpenAI's and OpenRouter's do — a comment, chunks with no choice, the usage last.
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
	body   chatRequest
}

// serve is an API that keeps what it is sent and answers it with the status and the stream.
func serve(t *testing.T, status int, stream string) (*httptest.Server, chan received) {
	t.Helper()
	got := make(chan received, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r0 := received{path: r.URL.Path, header: r.Header}
		if err := json.NewDecoder(r.Body).Decode(&r0.body); err != nil {
			t.Error(err)
		}
		got <- r0
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, stream)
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
	a := New(Config{BaseURL: server.URL + "/v1/", Model: "qwen3:8b"})
	events, err := call(t, a)
	if err != nil {
		t.Fatal(err)
	}
	want := []provider.Event{
		provider.Started{Model: "qwen3:8b"},
		provider.Delta{Text: "Привет"},
		provider.Delta{Text: "! Зачем вам Go?"},
		provider.Message{Text: "Привет! Зачем вам Go?"},
	}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events\n%#v\nwant\n%#v", events, want)
	}

	r := <-got
	if r.path != "/v1/chat/completions" {
		t.Errorf("the path is %s", r.path)
	}
	if auth, ok := r.header["Authorization"]; ok {
		t.Errorf("with no key the request has Authorization %q", auth)
	}
	body := chatRequest{Model: "qwen3:8b", Stream: true, StreamOptions: &streamOptions{IncludeUsage: true}, Messages: []chatMessage{
		{Role: "system", Content: "You are the tutor.\n\nEach message of the learner opens with a line of the time it was written. A text that opens with a line [gradus] is not the learner's but gradus's, the program that runs you: what it says of the course as it stands."},
		{Role: "user", Content: "2026-12-08 15:30 +00:00\nGo\n\n2026-12-08 15:31 +00:00\nАу?\n\n[gradus]\n2026-12-08 15:32 +00:00\nToday is Tuesday, 2026-12-08."},
	}}
	if !reflect.DeepEqual(r.body, body) {
		t.Errorf("the body is\n%+v\nwant\n%+v", r.body, body)
	}
}

func TestTheModelIsTheOneThatAnswers(t *testing.T) {
	server, got := serve(t, http.StatusOK, fixture(t, "openai.sse"))
	events, err := call(t, New(Config{BaseURL: server.URL, Model: "gpt-5.1", Key: "sk-test"}))
	if err != nil {
		t.Fatal(err)
	}
	want := []provider.Event{
		provider.Started{Model: "gpt-5.1-2026-11-13"},
		provider.Delta{Text: "Hi"},
		// The input counts those read from the cache in: gradus keeps it apart.
		provider.Usage{Input: 10, Output: 2, CacheRead: 30},
		provider.Message{Text: "Hi"},
	}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events\n%#v\nwant\n%#v", events, want)
	}
	if r := <-got; r.header.Get("Authorization") != "Bearer sk-test" || r.path != "/chat/completions" {
		t.Errorf("the request is %s with Authorization %q", r.path, r.header.Get("Authorization"))
	}
}

func TestAStreamThatNamesNoModelIsTheOneAskedFor(t *testing.T) {
	stream := "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"Hi\"},\"finish_reason\":\"stop\"}]}\n\n"
	server, _ := serve(t, http.StatusOK, stream)
	events, err := call(t, New(Config{BaseURL: server.URL, Model: "local"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[0] != (provider.Started{Model: "local"}) {
		t.Errorf("events %#v", events)
	}
}

func TestOnlyTheFirstChoiceIsTaken(t *testing.T) {
	stream := "data: {\"choices\":[{\"index\":1,\"delta\":{\"content\":\"B\"}},{\"index\":0,\"delta\":{\"content\":\"A\"}}]}\n\n" +
		"data: {\"choices\":[{\"index\":1,\"delta\":{},\"finish_reason\":\"length\"},{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n"
	server, _ := serve(t, http.StatusOK, stream)
	events, err := call(t, New(Config{BaseURL: server.URL, Model: "m"}))
	if err != nil || events[len(events)-1] != (provider.Message{Text: "A"}) {
		t.Errorf("events %#v, %v", events, err)
	}
}

func TestAnAnswerThatDidNotStopFails(t *testing.T) {
	chunk := func(content, reason string) string {
		r := "null"
		if reason != "" {
			r = `"` + reason + `"`
		}
		return `data: {"model":"m","choices":[{"index":0,"delta":{"content":"` + content + `"},"finish_reason":` + r + "}]}\n\n"
	}
	cases := []struct {
		name    string
		stream  string
		message bool
		detail  string
	}{
		{"cut off by its length", chunk("Hi", "") + chunk("", "length") + "data: [DONE]\n\n", true, "the answer was cut off at the model's limit of length"},
		{"filtered", chunk("Hi", "content_filter") + "data: [DONE]\n\n", true, "the model stopped its answer: content_filter"},
		{"cut off by the stream's end", chunk("Hi", ""), false, "the stream ended before the answer did"},
		{"with no text", chunk("", "stop") + "data: [DONE]\n\n", false, "the model answered with no text"},
		{"with no chunk", "data: [DONE]\n\n", false, "the model answered with no text"},
		{"by an error", chunk("Hi", "") + `data: {"error":{"message":"the model fell over","type":"server_error"}}` + "\n\n", false, "the provider: the model fell over"},
		{"by an error of no message", chunk("Hi", "") + `data: {"error":{"code":500}}` + "\n\n", false, `the provider: {"code":500}`},
		{"by a chunk that is no JSON", "data: {\n\n", false, "read an event of the stream: unexpected end of JSON input"},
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

func TestAnErrorBeforeTheStreamIsTheAPIs(t *testing.T) {
	server, _ := serve(t, http.StatusUnauthorized, `{"error":{"message":"Incorrect API key provided: sk-te*st."}}`)
	_, err := call(t, New(Config{BaseURL: server.URL, Model: "m", Key: "sk-test"}))
	if !errors.Is(err, provider.ErrUnauthorized) || !strings.Contains(err.Error(), "Incorrect API key") {
		t.Errorf("a refused key is %v", err)
	}
	server, _ = serve(t, http.StatusTooManyRequests, `{"error":{"message":"Rate limit reached"}}`)
	if _, err := call(t, New(Config{BaseURL: server.URL, Model: "m"})); !errors.Is(err, provider.ErrRateLimited) {
		t.Errorf("a limit is %v", err)
	}
}

// hold is an API that starts its stream and then holds it open until the request ends.
func hold(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"Hi\"}}]}\n\n")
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
	if a.Name() != "openai" || a.URL != "https://api.openai.com/v1/chat/completions" || a.Timeout != 5*time.Minute || a.Client == nil {
		t.Errorf("the defaults are %+v", a)
	}
}

func TestAnErrorInTheStreamHoldsNoKey(t *testing.T) {
	for _, stream := range []string{
		`data: {"error":{"message":"the key sk-test is over its quota"}}` + "\n\n",
		`data: {"error":{"code":"sk-test"}}` + "\n\n",
	} {
		server, _ := serve(t, http.StatusOK, stream)
		_, err := call(t, New(Config{BaseURL: server.URL, Model: "m", Key: "sk-test"}))
		var failed *provider.FailedError
		if !errors.As(err, &failed) || strings.Contains(failed.Detail, "sk-test") || !strings.Contains(failed.Detail, "[the key]") {
			t.Errorf("an error that echoes the key is %v", err)
		}
	}
}

func TestARedirectIsNotFollowedByDefault(t *testing.T) {
	server := httptest.NewServer(http.RedirectHandler("http://127.0.0.1:1/v1/chat/completions", http.StatusTemporaryRedirect))
	defer server.Close()
	_, err := call(t, New(Config{BaseURL: server.URL, Model: "m", Key: "sk-test"}))
	var failed *provider.FailedError
	if !errors.As(err, &failed) || !strings.HasPrefix(failed.Detail, "307 Temporary Redirect") {
		t.Errorf("a redirect ended with %v", err)
	}
}

func TestAServerThatRefusesTheTokensAskedForIsAskedForNone(t *testing.T) {
	var asked []bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		_, with := body["stream_options"]
		asked = append(asked, with)
		if with {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = io.WriteString(w, `{"error":{"message":"Extra inputs are not permitted: stream_options"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, fixture(t, "answer.sse"))
	}))
	t.Cleanup(server.Close)
	a := New(Config{BaseURL: server.URL, Model: "strict"})
	for range 2 {
		events, err := call(t, a)
		if err != nil {
			t.Fatal(err)
		}
		if last := events[len(events)-1]; last != (provider.Message{Text: "Привет! Зачем вам Go?"}) {
			t.Errorf("the call ended with %#v", last)
		}
	}
	// Asked once, refused, asked again without; the next call asks for none.
	if !reflect.DeepEqual(asked, []bool{true, false, false}) {
		t.Errorf("the requests asked for the tokens: %v", asked)
	}
}

func TestTheTokensOfAStreamCutOffAreGivenStill(t *testing.T) {
	stream := "data: {\"model\":\"m\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"Hi\"},\"finish_reason\":null}]}\n\n" +
		"data: {\"model\":\"m\",\"choices\":[],\"usage\":{\"prompt_tokens\":50,\"completion_tokens\":3}}\n\n"
	server, _ := serve(t, http.StatusOK, stream)
	events, err := call(t, New(Config{BaseURL: server.URL, Model: "m"}))
	if err == nil {
		t.Fatal("a stream cut off before its end answered")
	}
	if last := events[len(events)-1]; last != (provider.Usage{Input: 50, Output: 3}) {
		t.Errorf("the events end with %#v, want the tokens of the request", last)
	}
}
