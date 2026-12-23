package provider

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestARequestHasAPromptATurnAndATime(t *testing.T) {
	now := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	whole := Request{System: "s", Turns: []Turn{{By: Learner, At: now, Text: "Go"}}, Now: now}
	if err := whole.Check(); err != nil {
		t.Errorf("a whole request: %v", err)
	}
	// A call may keep every turn it has: gradus says nothing after them before the goal is confirmed.
	kept := whole
	kept.Kept = 1
	if err := kept.Check(); err != nil {
		t.Errorf("a request that keeps its turns: %v", err)
	}
	for name, broken := range map[string]func(*Request){
		"no system prompt": func(r *Request) { r.System = "" },
		"no turn":          func(r *Request) { r.Turns = nil },
		"no time":          func(r *Request) { r.Now = time.Time{} },
		// The last turn is never settled: it is what the call answers.
		"all settled":     func(r *Request) { r.Settled = 1 },
		"settled below 0": func(r *Request) { r.Settled = -1 },
		"kept below 0":    func(r *Request) { r.Kept = -1 },
		"kept past all":   func(r *Request) { r.Kept = 2 },
		"kept less than settled": func(r *Request) {
			r.Turns, r.Settled, r.Kept = []Turn{r.Turns[0], r.Turns[0], r.Turns[0]}, 2, 1
		},
	} {
		r := whole
		broken(&r)
		if r.Check() == nil {
			t.Errorf("%s: the request was taken", name)
		}
	}
}

func TestTheErrorsSayWhatHappened(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{&LockError{Reason: "a tool Bash"}, "stopped: a tool Bash"},
		{&TooOldError{Version: "2.1.300", Least: "2.1.331"}, "2.1.300, older than 2.1.331"},
		{&FailedError{Detail: "boom"}, "failed: boom"},
	} {
		if !strings.Contains(c.err.Error(), c.want) {
			t.Errorf("%q does not say %q", c.err, c.want)
		}
	}
	var lock *LockError
	if !errors.As(error(&LockError{}), &lock) {
		t.Error("a LockError is not found by errors.As")
	}
}

func TestTheEventsAreEvents(t *testing.T) {
	for _, e := range []Event{Started{}, Delta{}, Message{}, Quota{}} {
		e.event()
	}
}

func TestAnInputIsGivenBackAsAnObject(t *testing.T) {
	for input, want := range map[string]string{
		`{"title":"Go"}`: `{"title":"Go"}`,
		`{}`:             `{}`,
		``:               `{}`,
		`null`:           `{}`,
		`[1]`:            `{}`,
		`"text"`:         `{}`,
		`{"title":`:      `{}`,
	} {
		if got := string(Object(json.RawMessage(input))); got != want {
			t.Errorf("Object(%q) is %s, want %s", input, got, want)
		}
	}
}
