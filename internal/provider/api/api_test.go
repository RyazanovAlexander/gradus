package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

type event struct{ name, data string }

func readAll(t *testing.T, stream string) []event {
	t.Helper()
	var events []event
	if err := ReadEvents(strings.NewReader(stream), func(name, data string) error {
		events = append(events, event{name, data})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return events
}

func TestEventsAreReadAsTheStandardSetsThemOut(t *testing.T) {
	stream := ": a comment\n" +
		"data: {\"a\":1}\n\n" +
		"event: message_start\r\ndata: one\r\ndata:two\r\nid: 7\r\n\r\n" +
		"event: ping\n\n" +
		"data\n\n" +
		"data: cut off"
	want := []event{{"", `{"a":1}`}, {"message_start", "one\ntwo"}, {"", ""}}
	if got := readAll(t, stream); !reflect.DeepEqual(got, want) {
		t.Errorf("events %q, want %q", got, want)
	}
}

func TestReadingStopsAtTheFirstErrorOfTake(t *testing.T) {
	stop := errors.New("stop")
	var n int
	err := ReadEvents(strings.NewReader("data: 1\n\ndata: 2\n\n"), func(string, string) error {
		n++
		return stop
	})
	if !errors.Is(err, stop) || n != 1 {
		t.Errorf("ReadEvents returned %v after %d events", err, n)
	}
}

func TestALineLongerThanTheLimitFailsTheRead(t *testing.T) {
	long := "data: " + strings.Repeat("a", maxLine) + "\n\n"
	if err := ReadEvents(strings.NewReader(long), func(string, string) error { return nil }); err == nil {
		t.Error("a line longer than the limit was read")
	}
}

func TestDetailIsWhatTheServerSaid(t *testing.T) {
	cases := map[string]string{
		`{"error":{"message":"Incorrect API key provided","type":"invalid_request_error"}}`: "Incorrect API key provided",
		`{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`:       "Overloaded",
		`{"error":"model \"qwen9\" not found, try pulling it first"}`:                       `model "qwen9" not found, try pulling it first`,
		`{"detail":"nothing here"}`:    "",
		`{"error":{"code":500}}`:       "",
		"  Bad Gateway\n":              "Bad Gateway",
		"":                             "",
		strings.Repeat("я", maxDetail): strings.Repeat("я", maxDetail/2) + "…",
		"\xff\xfeok":                   "�ok",
	}
	for body, want := range cases {
		if got := Detail([]byte(body), ""); got != want {
			t.Errorf("Detail(%.40q) is %.40q, want %.40q", body, got, want)
		}
	}
}

// serve is a server that answers every request with the status and the body.
func serve(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

func TestARefusalIsAnErrorOfItsKind(t *testing.T) {
	cases := []struct {
		status int
		key    string
		kind   error
		detail string
	}{
		{http.StatusUnauthorized, "k", provider.ErrUnauthorized, "401 Unauthorized: it said no"},
		{http.StatusUnauthorized, "", provider.ErrUnauthorized, "401 Unauthorized: it said no (no key was given: GRADUS_API_KEY is not set)"},
		{http.StatusForbidden, "k", provider.ErrUnauthorized, "403 Forbidden: it said no"},
		{http.StatusTooManyRequests, "k", provider.ErrRateLimited, "429 Too Many Requests: it said no"},
	}
	for _, c := range cases {
		server := serve(t, c.status, `{"error":{"message":"it said no"}}`)
		_, err := Send(context.Background(), server.Client(), Post{URL: server.URL, Key: c.key, Body: struct{}{}})
		if !errors.Is(err, c.kind) || !strings.HasSuffix(err.Error(), ": "+c.detail) {
			t.Errorf("%d, key %q: %v", c.status, c.key, err)
		}
	}
	for status, detail := range map[int]string{
		http.StatusNotFound:            `404 Not Found: model "qwen9" not found`,
		http.StatusInternalServerError: "500 Internal Server Error: it fell",
		529:                            "529 status code 529: it fell",
	} {
		said := `{"error":"it fell"}`
		if status == http.StatusNotFound {
			said = `{"error":"model \"qwen9\" not found"}`
		}
		server := serve(t, status, said)
		_, err := Send(context.Background(), server.Client(), Post{URL: server.URL, Key: "k", Body: struct{}{}})
		var failed *provider.FailedError
		if !errors.As(err, &failed) || failed.Detail != detail {
			t.Errorf("%d: %v, want the failure %q", status, err, detail)
		}
	}
}

func TestARequestIsJSONWithTheFormatsHeaders(t *testing.T) {
	var got *http.Request
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		read, _ := io.ReadAll(r.Body)
		body = string(read)
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		_, _ = w.Write([]byte("data: ok\n\n"))
	}))
	defer server.Close()
	resp, err := Send(context.Background(), server.Client(), Post{
		URL:    server.URL + "/chat/completions",
		Header: http.Header{"X-Api-Key": {"k"}},
		Body:   map[string]string{"model": "m"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if got.Method != http.MethodPost || got.URL.Path != "/chat/completions" || body != `{"model":"m"}` {
		t.Errorf("the request is %s %s %s", got.Method, got.URL.Path, body)
	}
	for name, want := range map[string]string{
		"Content-Type": "application/json",
		"Accept":       "text/event-stream",
		"User-Agent":   "gradus",
		"X-Api-Key":    "k",
	} {
		if v := got.Header.Get(name); v != want {
			t.Errorf("%s is %q, want %q", name, v, want)
		}
	}
}

func TestAServerNotListeningIsUnreachable(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	_, err = Send(context.Background(), &http.Client{}, Post{URL: "http://" + addr + "/v1", Body: struct{}{}})
	if !errors.Is(err, provider.ErrUnreachable) {
		t.Errorf("a closed port is %v", err)
	}
}

func TestAHostThatDoesNotResolveIsUnreachable(t *testing.T) {
	_, err := Send(context.Background(), &http.Client{}, Post{URL: "http://gradus.invalid/v1", Body: struct{}{}})
	if !errors.Is(err, provider.ErrUnreachable) {
		t.Errorf("a host of .invalid is %v", err)
	}
}

func TestARequestThatCannotBeMadeFails(t *testing.T) {
	_, err := Send(context.Background(), &http.Client{}, Post{URL: "http://a b/", Body: struct{}{}})
	var failed *provider.FailedError
	if !errors.As(err, &failed) {
		t.Errorf("a bad URL is %v", err)
	}
	if _, err := Send(context.Background(), &http.Client{}, Post{URL: "http://localhost/", Body: func() {}}); err == nil {
		t.Error("a body that is no JSON was sent")
	}
}

func TestAFailureWithAResponseIsAFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hijacker, _ := w.(http.Hijacker)
		conn, _, _ := hijacker.Hijack()
		_ = conn.Close()
	}))
	defer server.Close()
	_, err := Send(context.Background(), server.Client(), Post{URL: server.URL, Body: struct{}{}})
	var failed *provider.FailedError
	if !errors.As(err, &failed) || errors.Is(err, provider.ErrUnreachable) {
		t.Errorf("a connection closed without a response is %v", err)
	}
}

func TestTheSystemPromptSaysTheTimesAndNotTheDate(t *testing.T) {
	now := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	got := System(provider.Request{System: "You are the tutor.", Now: now})
	want := "You are the tutor.\n\nEach message of the learner opens with a line of the time it was written. A text that opens with a line [gradus] is not the learner's but gradus's, the program that runs you: what it says of the course as it stands."
	if got != want {
		t.Errorf("the system prompt is %q", got)
	}
}

func TestTurnsOfOneRoleInARowAreOneMessage(t *testing.T) {
	zone := time.FixedZone("", 3*60*60)
	at := func(minute int) time.Time { return time.Date(2026, 12, 8, 15, minute, 0, 0, zone) }
	turns := []provider.Turn{
		{By: provider.Learner, At: at(0), Text: "Go"},
		{By: provider.Tutor, At: at(1), Text: "Зачем?"},
		{By: provider.Learner, At: at(2), Text: "К весне"},
		{By: provider.Learner, At: at(3), Text: "Срочно"},
		{By: provider.Learner, At: at(4), Text: "Ау?"},
		{By: provider.Tutor, At: at(5), Text: "Понял."},
		{By: provider.Tutor, At: at(5), Text: "Начнём."},
	}
	want := []Message{
		{Role: User, Text: "2026-12-08 15:00 +03:00\nGo"},
		{Role: Assistant, Text: "Зачем?"},
		{Role: User, Text: "2026-12-08 15:02 +03:00\nК весне\n\n2026-12-08 15:03 +03:00\nСрочно\n\n2026-12-08 15:04 +03:00\nАу?"},
		{Role: Assistant, Text: "Понял.\n\nНачнём."},
	}
	if got := Conversation(turns); !reflect.DeepEqual(got, want) {
		t.Errorf("the messages are\n%+v\nwant\n%+v", got, want)
	}
}

func TestACallOfAToolIsTheModelsAndItsResultTheUsers(t *testing.T) {
	at := time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)
	scale := &provider.ToolUse{ID: "t4", Name: "ask_scale", Input: json.RawMessage(`{"title":"T"}`)}
	replies := &provider.ToolUse{ID: "t6", Name: "offer_replies", Input: json.RawMessage(`"no JSON object"`)}
	turns := []provider.Turn{
		{By: provider.Learner, At: at, Text: "Go"},
		{By: provider.Tutor, At: at, Text: "Оцените темы."},
		{By: provider.Tutor, At: at, Tool: scale},
		{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t4", Text: "shown"}},
		{By: provider.Tutor, At: at, Tool: replies},
		{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t6", Text: "refused", Failed: true}},
		{By: provider.Learner, At: at, Text: "Ответ на t4"},
		{By: provider.Tutor, At: at, Tool: scale},
		{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t4", Text: "shown"}},
	}
	want := []Message{
		{Role: User, Text: "2026-12-08 15:00 +00:00\nGo"},
		{Role: Assistant, Text: "Оцените темы.", Calls: []Call{{ID: "t4", Name: "ask_scale", Input: json.RawMessage(`{"title":"T"}`)}}},
		{Role: User, Results: []provider.ToolResult{{ID: "t4", Text: "shown"}}},
		{Role: Assistant, Calls: []Call{{ID: "t6", Name: "offer_replies", Input: json.RawMessage(`{}`)}}},
		{Role: User, Text: "2026-12-08 15:00 +00:00\nОтвет на t4", Results: []provider.ToolResult{{ID: "t6", Text: "refused", Failed: true}}},
		{Role: Assistant, Calls: []Call{{ID: "t4", Name: "ask_scale", Input: json.RawMessage(`{"title":"T"}`)}}},
		{Role: User, Results: []provider.ToolResult{{ID: "t4", Text: "shown"}}},
	}
	if got := Conversation(turns); !reflect.DeepEqual(got, want) {
		t.Errorf("the messages are\n%+v\nwant\n%+v", got, want)
	}
}

func TestWhatTheServerSaidHoldsNoKey(t *testing.T) {
	body := `{"error":{"message":"Invalid API key: the-key-the-key, the-key-the-key"}}`
	if got := Detail([]byte(body), "the-key-the-key"); got != "Invalid API key: [the key], [the key]" {
		t.Errorf("the detail is %q", got)
	}
	server := serve(t, http.StatusUnauthorized, body)
	_, err := Send(context.Background(), server.Client(), Post{URL: server.URL, Key: "the-key-the-key", Body: struct{}{}})
	if !errors.Is(err, provider.ErrUnauthorized) || strings.Contains(err.Error(), "the-key") {
		t.Errorf("a refusal that echoes the key is %v", err)
	}
	if got := Redact("no key here", ""); got != "no key here" {
		t.Errorf("with no key the text is %q", got)
	}
}

func TestARedirectIsNotFollowed(t *testing.T) {
	var followed bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			followed = true
			return
		}
		http.Redirect(w, r, "/elsewhere?k=sk-test", http.StatusPermanentRedirect)
	}))
	defer server.Close()
	_, err := Send(context.Background(), Client(), Post{URL: server.URL + "/v1", Key: "sk-test", Header: http.Header{"Authorization": {"Bearer sk-test"}}, Body: struct{}{}})
	var failed *provider.FailedError
	if !errors.As(err, &failed) || followed {
		t.Fatalf("a redirect ended with %v, followed %v", err, followed)
	}
	if want := "308 Permanent Redirect (gradus follows no redirect: name the address it leads to in -base-url, /elsewhere?k=[the key])"; failed.Detail != want {
		t.Errorf("the detail is %q, want %q", failed.Detail, want)
	}
}

func TestASuccessThatIsNoStreamFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"error":{"message":"model not allowed"}}`)
	}))
	defer server.Close()
	_, err := Send(context.Background(), server.Client(), Post{URL: server.URL, Body: struct{}{}})
	var failed *provider.FailedError
	want := `the provider answered 200 OK with "application/json", not a stream of events: model not allowed`
	if !errors.As(err, &failed) || failed.Detail != want {
		t.Errorf("a success with JSON is %v", err)
	}
}

func TestLinesEndByCROrLFOrBoth(t *testing.T) {
	stream := "\ufeffdata: a\r\rdata: b\r\n\r\ndata: c\n\ndata: d\r"
	want := []event{{"", "a"}, {"", "b"}, {"", "c"}}
	if got := readAll(t, stream); !reflect.DeepEqual(got, want) {
		t.Errorf("events %q, want %q", got, want)
	}
	// Read a byte at a time, a CR LF is split between two reads.
	var got []event
	err := ReadEvents(iotest.OneByteReader(strings.NewReader("data: a\r\n\r\ndata: b\r\r")), func(name, data string) error {
		got = append(got, event{name, data})
		return nil
	})
	if err != nil || !reflect.DeepEqual(got, []event{{"", "a"}, {"", "b"}}) {
		t.Errorf("events read a byte at a time %q, %v", got, err)
	}
}

func TestATextOfGradusIsTheUsersAndSaysItIsGradus(t *testing.T) {
	at := time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC)
	turns := []provider.Turn{
		{By: provider.Learner, At: at, Text: "Подтверждаю цель"},
		{By: provider.Gradus, At: at, Text: "The route of the course, as it stands: it has no node yet."},
	}
	want := []Message{
		{Role: User, Text: "2026-12-08 15:00 +00:00\nПодтверждаю цель\n\n[gradus]\n2026-12-08 15:00 +00:00\nThe route of the course, as it stands: it has no node yet."},
	}
	if got := Conversation(turns); !reflect.DeepEqual(got, want) {
		t.Errorf("the messages are\n%+v\nwant\n%+v", got, want)
	}
}

func TestTheDateIsTheLastTurn(t *testing.T) {
	now := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	req := provider.Request{Turns: []provider.Turn{{By: provider.Learner, At: now, Text: "hi"}}, Now: now}
	got := Dated(req)
	if len(got) != 2 || got[0] != req.Turns[0] || got[1] != (provider.Turn{By: provider.Gradus, At: now, Text: "Today is Tuesday, 2026-12-08."}) {
		t.Errorf("the turns dated are %+v", got)
	}
	if len(req.Turns) != 1 {
		t.Errorf("the request's turns became %+v", req.Turns)
	}
}

func TestTheSettledMessagesAreThoseOfTheSettledTurnsAlone(t *testing.T) {
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	learner := provider.Turn{By: provider.Learner, At: at, Text: "a"}
	tutor := provider.Turn{By: provider.Tutor, At: at, Text: "b"}
	call := provider.Turn{By: provider.Tutor, At: at, Tool: &provider.ToolUse{ID: "t1", Name: "start_lesson", Input: json.RawMessage(`{}`)}}
	result := provider.Turn{By: provider.Gradus, At: at, Result: &provider.ToolResult{ID: "t1", Text: "open"}}
	route := provider.Turn{By: provider.Gradus, At: at, Text: "route"}
	for _, c := range []struct {
		name  string
		turns []provider.Turn
		n     int
		want  int
	}{
		{"none", []provider.Turn{learner, route}, 0, 0},
		// The learner's message, then the tutor's: the boundary is between two messages.
		{"between messages", []provider.Turn{learner, tutor, learner, route}, 2, 2},
		// The tutor's text and its call of a tool are one message: the boundary inside it moves to the
		// message before.
		{"inside a message", []provider.Turn{learner, tutor, call, result, route}, 2, 1},
		{"after a result", []provider.Turn{learner, call, result, tutor, route}, 3, 3},
	} {
		got := Settled(c.turns, c.n)
		if got != c.want {
			t.Errorf("%s: %d messages are settled, want %d", c.name, got, c.want)
		}
		// Those messages are the same as the settled turns make alone, and so the same in every call
		// that settles the same turns.
		alone, all := Conversation(c.turns[:c.n]), Conversation(c.turns)
		if got > 0 && !reflect.DeepEqual(alone[:got], all[:got]) {
			t.Errorf("%s: the settled messages %+v differ from those of the settled turns alone %+v", c.name, all[:got], alone[:got])
		}
	}
}
