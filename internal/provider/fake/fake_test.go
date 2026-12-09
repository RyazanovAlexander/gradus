package fake

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

func request(text string) provider.Request {
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	return provider.Request{
		System: "You are a tutor.",
		Turns:  []provider.Turn{{By: provider.Learner, At: at, Text: text}},
		Now:    at,
	}
}

func collect(t *testing.T, p *Provider, ctx context.Context, req provider.Request) ([]provider.Event, error) {
	t.Helper()
	var got []provider.Event
	err := p.Call(ctx, req, func(e provider.Event) { got = append(got, e) })
	return got, err
}

func TestACallGivesItsEventsAndEndsAsTold(t *testing.T) {
	events := []provider.Event{provider.Started{Model: "m"}, provider.Delta{Text: "При"}, provider.Message{Text: "Привет"}}
	failed := &provider.FailedError{Detail: "boom"}
	p := &Provider{Events: events, Err: failed}

	got, err := collect(t, p, context.Background(), request("Go"))
	if !reflect.DeepEqual(got, events) {
		t.Errorf("events %v, want %v", got, events)
	}
	if !errors.Is(err, failed) {
		t.Errorf("error %v, want %v", err, failed)
	}
	if p.Name() != Name {
		t.Errorf("name %q", p.Name())
	}
}

func TestTheRequestsAreKeptInOrder(t *testing.T) {
	p := &Provider{}
	for _, text := range []string{"first", "second"} {
		if _, err := collect(t, p, context.Background(), request(text)); err != nil {
			t.Fatal(err)
		}
	}
	got := p.Requests()
	if len(got) != 2 || got[0].Turns[0].Text != "first" || got[1].Turns[0].Text != "second" {
		t.Errorf("requests %+v", got)
	}
}

func TestARequestWithoutATurnIsRefused(t *testing.T) {
	p := &Provider{Events: []provider.Event{provider.Delta{Text: "x"}}}
	req := request("Go")
	req.Turns = nil
	got, err := collect(t, p, context.Background(), req)
	if err == nil || len(got) != 0 {
		t.Errorf("events %v, error %v: want none and an error", got, err)
	}
}

func TestAHeldCallWaitsForItsRelease(t *testing.T) {
	hold := make(chan struct{})
	p := &Provider{Events: []provider.Event{provider.Delta{Text: "x"}}, Hold: hold}
	done := make(chan error)
	go func() {
		_, err := collect(t, p, context.Background(), request("Go"))
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("the call ended before it was released: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	close(hold)
	if err := <-done; err != nil {
		t.Errorf("error %v", err)
	}
}

func TestAHeldCallEndsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	p := &Provider{Hold: make(chan struct{})}
	time.AfterFunc(10*time.Millisecond, cancel)
	if _, err := collect(t, p, ctx, request("Go")); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v, want context.Canceled", err)
	}
}

func TestACallOfADoneContextGivesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p := &Provider{Events: []provider.Event{provider.Delta{Text: "x"}}}
	got, err := collect(t, p, ctx, request("Go"))
	if !errors.Is(err, context.Canceled) || len(got) != 0 {
		t.Errorf("events %v, error %v", got, err)
	}
}

func TestRunToolsGivesTheResultOfTheRequestsTool(t *testing.T) {
	req := request("Go")
	var inputs []string
	req.Tools = []provider.Tool{{Name: "note", Run: func(_ context.Context, input json.RawMessage) (string, bool) {
		inputs = append(inputs, string(input))
		return "noted", false
	}}}
	p := &Provider{RunTools: true, Events: []provider.Event{
		provider.ToolUse{ID: "a", Name: "note", Input: json.RawMessage(`{"n":1}`)},
		provider.ToolUse{ID: "b", Name: "other", Input: json.RawMessage(`{}`)},
		provider.Message{Text: "Готово"},
	}}
	got, err := collect(t, p, context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := []provider.Event{
		provider.ToolUse{ID: "a", Name: "note", Input: json.RawMessage(`{"n":1}`)},
		provider.ToolResult{ID: "a", Text: "noted"},
		provider.ToolUse{ID: "b", Name: "other", Input: json.RawMessage(`{}`)},
		provider.ToolResult{ID: "b", Text: "there is no tool other", Failed: true},
		provider.Message{Text: "Готово"},
	}
	if !reflect.DeepEqual(got, want) || len(inputs) != 1 || inputs[0] != `{"n":1}` {
		t.Errorf("events %+v, inputs %q", got, inputs)
	}
}

func TestAfterIsGivenTheResultsSoFar(t *testing.T) {
	req := request("Go")
	n := 0
	req.Tools = []provider.Tool{{Name: "count", Run: func(context.Context, json.RawMessage) (string, bool) {
		n++
		return "count " + string(rune('0'+n)), false
	}}}
	var given []provider.ToolResult
	p := &Provider{RunTools: true, Events: []provider.Event{
		provider.ToolUse{ID: "a", Name: "count", Input: json.RawMessage(`{}`)},
	}, After: func(results []provider.ToolResult) []provider.Event {
		given = results
		return []provider.Event{
			provider.ToolUse{ID: "b", Name: "count", Input: json.RawMessage(`{"after":"` + results[0].Text + `"}`)},
			provider.Message{Text: "Готово"},
		}
	}}
	got, err := collect(t, p, context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	want := []provider.Event{
		provider.ToolUse{ID: "a", Name: "count", Input: json.RawMessage(`{}`)},
		provider.ToolResult{ID: "a", Text: "count 1"},
		provider.ToolUse{ID: "b", Name: "count", Input: json.RawMessage(`{"after":"count 1"}`)},
		provider.ToolResult{ID: "b", Text: "count 2"},
		provider.Message{Text: "Готово"},
	}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(given, []provider.ToolResult{{ID: "a", Text: "count 1"}}) {
		t.Errorf("events %+v, given %+v", got, given)
	}

	// A call whose context is done before After gives nothing more.
	ctx, cancel := context.WithCancel(context.Background())
	p = &Provider{Events: []provider.Event{provider.Message{Text: "a"}}, After: func([]provider.ToolResult) []provider.Event {
		cancel()
		return []provider.Event{provider.Message{Text: "b"}}
	}}
	got, err = collect(t, p, ctx, req)
	if !errors.Is(err, context.Canceled) || len(got) != 1 {
		t.Errorf("a call cancelled before After = %+v, %v", got, err)
	}
}
