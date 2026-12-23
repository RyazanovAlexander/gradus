package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
)

// live serves the tutor on a free port, as Serve does, and returns its address, the function that
// stops gradus, and where the result of the stop comes. Once the test is over, it stops gradus and
// waits for Serve to return, so that no handler outlives the test.
func live(t *testing.T, p provider.Provider) (string, *tutor.Tutor, context.CancelFunc, <-chan error) {
	t.Helper()
	return liveWith(t, p, testIDE())
}

// liveWith is live with the IDE given.
func liveWith(t *testing.T, p provider.Provider, ide IDE) (string, *tutor.Tutor, context.CancelFunc, <-chan error) {
	t.Helper()
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	tu := newTutor(t, ctx, p)
	served, done := make(chan error, 1), make(chan struct{})
	go func() {
		defer close(done)
		env := testEnv()
		served <- serve(ctx, listener, signedIn(tu, env, ide, testSettings()), waitFor(tu, env, ide))
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return listener.Addr().String(), tu, cancel, served
}

// sse is one event of a stream: its name, its id and its data, or a comment.
type sse struct {
	name, id, data, comment string
}

// stream is a stream of a course's events, read as a page would. The states of the course's IDE,
// the events ide, come apart, in ides: they come when they will, between the others.
type stream struct {
	response *http.Response
	events   chan sse
	ides     chan sse
}

func watch(t *testing.T, addr, id string, header map[string]string) *stream {
	t.Helper()
	return watchPath(t, addr, "/api/courses/"+id+"/events", header)
}

// watchPath is the stream at the path, read as a page would.
func watchPath(t *testing.T, addr, path string, header map[string]string) *stream {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, "http://"+addr+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range header {
		request.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	s := &stream{response: response, events: make(chan sse, 1024), ides: make(chan sse, 1024)}
	go func() {
		defer close(s.ides)
		defer close(s.events)
		scanner := bufio.NewScanner(response.Body)
		var event sse
		for scanner.Scan() {
			line := scanner.Text()
			field, value, _ := strings.Cut(line, ": ")
			switch field {
			case "":
				if line == "" {
					if event.name == "ide" {
						s.ides <- event
					} else {
						s.events <- event
					}
					event = sse{}
				} else {
					event.comment = value
				}
			case "event":
				event.name = value
			case "id":
				event.id = value
			case "data":
				event.data = value
			}
		}
	}()
	return s
}

// next is the next event of the stream; ok is false once the stream has ended.
func (s *stream) next(t *testing.T) (sse, bool) {
	t.Helper()
	select {
	case event, ok := <-s.events:
		return event, ok
	case <-time.After(5 * time.Second):
		t.Fatal("the stream said nothing for 5 s")
		return sse{}, false
	}
}

// says reads the stream's next events, comments aside, and checks them: each as "name id data",
// with no id for an event that has none.
func (s *stream) says(t *testing.T, want ...string) {
	t.Helper()
	for _, w := range want {
		event, ok := s.next(t)
		for ok && event.comment != "" {
			event, ok = s.next(t)
		}
		if !ok {
			t.Fatalf("the stream ended, want %s", w)
		}
		got := strings.TrimSpace(strings.Join([]string{event.name, event.id, event.data}, " "))
		got = strings.Replace(got, "  ", " ", 1)
		// The time of an entry is the journal's: only what follows it is compared.
		if i := strings.Index(got, `"at":"`); i >= 0 {
			end := strings.Index(got[i+6:], `"`)
			got = got[:i] + `"at":…` + got[i+6+end+1:]
		}
		if got != w {
			t.Fatalf("the stream said\n%s\nwant\n%s", got, w)
		}
	}
}

func TestTheStreamGivesTheJournalThenWhatHappens(t *testing.T) {
	hold := make(chan struct{})
	addr, tu, _, _ := live(t, &fake.Provider{Events: []provider.Event{
		provider.Started{Model: "fake-model"},
		provider.Delta{Text: "При"},
		provider.Delta{Text: "вет"},
		provider.Message{Text: "Привет"},
		provider.Quota{Status: "allowed", Windows: []provider.Window{{Name: "five_hour", Used: 0.5, ResetsAt: time.Date(2026, 12, 8, 20, 0, 0, 0, time.UTC)}}},
	}, Hold: hold})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	s := watch(t, addr, created.ID, nil)
	if s.response.StatusCode != http.StatusOK || s.response.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("the stream is %d, %s", s.response.StatusCode, s.response.Header.Get("Content-Type"))
	}
	s.says(t, `entry 1 {"seq":1,"at":…,"by":"learner","type":"course.created","data":{"request":"Go"}}`, `call {"call":0}`)

	if _, err := tu.Send(created.ID, "Привет"); err != nil {
		t.Fatal(err)
	}
	s.says(t,
		`entry 2 {"seq":2,"at":…,"by":"learner","type":"message.sent","data":{"text":"Привет"}}`,
		`entry 3 {"seq":3,"at":…,"by":"gradus","type":"call.started","data":{"cause":2,"provider":"fake"}}`,
		`delta {"call":3,"text":"При"}`,
		`delta {"call":3,"text":"вет"}`,
		`entry 4 {"seq":4,"at":…,"by":"model","type":"call.message","data":{"call":3,"text":"Привет"}}`,
		`quota {"status":"allowed","windows":[{"name":"five_hour","used":0.5,"resetsAt":"2026-12-08T20:00:00Z"}]}`,
	)
	close(hold)
	s.says(t, `entry 5 {"seq":5,"at":…,"by":"gradus","type":"call.ended","data":{"call":3,"model":"fake-model","outcome":"answered"}}`)
}

func TestAPageThatComesAgainIsGivenWhatItMissed(t *testing.T) {
	hold := make(chan struct{})
	defer close(hold)
	addr, tu, _, _ := live(t, &fake.Provider{Events: []provider.Event{
		provider.Delta{Text: "При"},
		provider.Delta{Text: "вет"},
		provider.Quota{Status: "allowed"},
	}, Hold: hold})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	first := watch(t, addr, created.ID, nil)
	first.says(t, `entry 1 {"seq":1,"at":…,"by":"learner","type":"course.created","data":{"request":"Go"}}`, `call {"call":0}`)
	if _, err := tu.Send(created.ID, "Привет"); err != nil {
		t.Fatal(err)
	}
	first.says(t,
		`entry 2 {"seq":2,"at":…,"by":"learner","type":"message.sent","data":{"text":"Привет"}}`,
		`entry 3 {"seq":3,"at":…,"by":"gradus","type":"call.started","data":{"cause":2,"provider":"fake"}}`,
		`delta {"call":3,"text":"При"}`,
		`delta {"call":3,"text":"вет"}`,
		`quota {"status":"allowed","windows":[]}`,
	)

	// The page comes again, as a browser does, with the id of the last entry it was given.
	again := watch(t, addr, created.ID, map[string]string{"Last-Event-ID": "2"})
	again.says(t,
		`entry 3 {"seq":3,"at":…,"by":"gradus","type":"call.started","data":{"cause":2,"provider":"fake"}}`,
		`call {"call":3}`,
		`partial {"call":3,"text":"Привет"}`,
		`quota {"status":"allowed","windows":[]}`,
	)
}

func TestAStreamOfNoCourseOrAWrongIDIsRefused(t *testing.T) {
	addr, tu, _, _ := live(t, &fake.Provider{})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		id, last string
		status   int
	}{
		{"2026-12-08-153012-aaaa", "", http.StatusNotFound},
		{created.ID, "one", http.StatusBadRequest},
		{created.ID, "-1", http.StatusBadRequest},
	} {
		s := watch(t, addr, c.id, map[string]string{"Last-Event-ID": c.last})
		if s.response.StatusCode != c.status {
			t.Errorf("the stream of %s after %q is %d, want %d", c.id, c.last, s.response.StatusCode, c.status)
		}
	}
}

func TestTheStreamOutlivesTheWriteTimeout(t *testing.T) {
	savedTimeout, savedHeartbeat := writeTimeout, heartbeat
	writeTimeout, heartbeat = 100*time.Millisecond, 250*time.Millisecond
	t.Cleanup(func() { writeTimeout, heartbeat = savedTimeout, savedHeartbeat })

	addr, tu, _, _ := live(t, &fake.Provider{Events: []provider.Event{provider.Message{Text: "Привет"}}})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	s := watch(t, addr, created.ID, nil)
	s.says(t, `entry 1 {"seq":1,"at":…,"by":"learner","type":"course.created","data":{"request":"Go"}}`, `call {"call":0}`)
	// Two beats, each later than the write timeout of the one before.
	for range 2 {
		if event, ok := s.next(t); !ok || event.comment != "ping" {
			t.Fatalf("the stream said %+v, %v, want a ping", event, ok)
		}
	}
	if _, err := tu.Send(created.ID, "Привет"); err != nil {
		t.Fatal(err)
	}
	s.says(t, `entry 2 {"seq":2,"at":…,"by":"learner","type":"message.sent","data":{"text":"Привет"}}`)
}

func TestAStopEndsTheStreamsAndTheCalls(t *testing.T) {
	addr, tu, stop, served := live(t, &fake.Provider{Hold: make(chan struct{})})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Send(created.ID, "Привет"); err != nil {
		t.Fatal(err)
	}
	s := watch(t, addr, created.ID, map[string]string{"Last-Event-ID": "3"})
	stop()
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve returned %v, want nil", err)
		}
	case <-time.After(shutdownTimeout / 2):
		t.Fatal("the stop waited for the stream or the call")
	}
	// The end of the call was written before Serve returned; the stream ended with gradus.
	entries, err := tu.Store().Entries(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	var end tutor.CallEnded
	if err := json.Unmarshal(entries[len(entries)-1].Data, &end); err != nil || end.Outcome != tutor.OutcomeStopped {
		t.Errorf("the last entry is %s", entries[len(entries)-1].Data)
	}
	for {
		if _, ok := s.next(t); !ok {
			break
		}
	}
	if _, err := tu.Create("Rust"); err == nil {
		t.Error("a course was created after the stop")
	}
}

func TestHeadOfTheStreamIsItsHeadersAlone(t *testing.T) {
	addr, tu, _, _ := live(t, &fake.Provider{})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	// The connection is closed once the answer is whole: a HEAD that streamed would keep it open.
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	request := "HEAD /api/courses/" + created.ID + "/events HTTP/1.1\r\nHost: " + addr + "\r\nConnection: close\r\n\r\n"
	if _, err := conn.Write([]byte(request)); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	answer, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("the answer to HEAD did not end: %v; it was %q", err, answer)
	}
	if !strings.HasPrefix(string(answer), "HTTP/1.1 200 OK\r\n") || !strings.Contains(string(answer), "Content-Type: text/event-stream\r\n") ||
		!strings.HasSuffix(string(answer), "\r\n\r\n") {
		t.Errorf("the answer to HEAD is %q", answer)
	}
}
