package api

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// turns is a format whose model answers with the turns in order, and keeps the results it is given.
type turns struct {
	answers  []Answer
	errs     []error
	asked    int
	answered [][]provider.ToolResult
}

func (f *turns) Turn(_ context.Context, emit func(provider.Event)) (Answer, error) {
	f.asked++
	emit(provider.Started{Model: "m"})
	i := f.asked - 1
	if i < len(f.errs) && f.errs[i] != nil {
		return Answer{}, f.errs[i]
	}
	if i >= len(f.answers) {
		return Answer{Text: "and so on"}, nil
	}
	return f.answers[i], nil
}

func (f *turns) Answered(results []provider.ToolResult) {
	f.answered = append(f.answered, results)
}

// tools are a tool that shows anything and one that refuses anything.
var tools = []provider.Tool{
	{Name: "show", Run: func(_ context.Context, input json.RawMessage) (string, bool) { return "shown " + string(input), false }},
	{Name: "refuse", Run: func(context.Context, json.RawMessage) (string, bool) { return "refused", true }},
}

var loopRequest = provider.Request{System: "s", Now: time.Now(), Tools: tools}

func loop(t *testing.T, f *turns) ([]provider.Event, error) {
	t.Helper()
	var events []provider.Event
	err := Loop(context.Background(), loopRequest, f, func(e provider.Event) { events = append(events, e) })
	return events, err
}

func TestATurnWithNoCallIsTheWholeCall(t *testing.T) {
	f := &turns{answers: []Answer{{Text: "Hi"}}}
	events, err := loop(t, f)
	want := []provider.Event{provider.Started{Model: "m"}, provider.Message{Text: "Hi"}}
	if err != nil || !reflect.DeepEqual(events, want) || f.asked != 1 || f.answered != nil {
		t.Errorf("events %#v, %v, asked %d", events, err, f.asked)
	}
}

func TestTheCallsOfATurnAreRunInOrderAndAnswered(t *testing.T) {
	f := &turns{answers: []Answer{
		{Text: "Оцените.", Calls: []Call{
			{ID: "a", Name: "show", Input: json.RawMessage(`{"n":1}`)},
			{ID: "b", Name: "refuse", Input: json.RawMessage(`{}`)},
			{ID: "c", Name: "draw", Input: json.RawMessage(`{}`)},
		}},
		{},
	}}
	events, err := loop(t, f)
	if err != nil {
		t.Fatalf("a turn with no text after calls ended with %v", err)
	}
	missing := provider.ToolResult{ID: "c", Text: `Nothing is shown: there is no tool "draw"; the tools are show, refuse.`, Failed: true}
	want := []provider.Event{
		provider.Started{Model: "m"},
		provider.Message{Text: "Оцените."},
		provider.ToolUse{ID: "a", Name: "show", Input: json.RawMessage(`{"n":1}`)},
		provider.ToolResult{ID: "a", Text: `shown {"n":1}`},
		provider.ToolUse{ID: "b", Name: "refuse", Input: json.RawMessage(`{}`)},
		provider.ToolResult{ID: "b", Text: "refused", Failed: true},
		provider.ToolUse{ID: "c", Name: "draw", Input: json.RawMessage(`{}`)},
		missing,
	}
	if !reflect.DeepEqual(events, want) {
		t.Errorf("events\n%#v\nwant\n%#v", events, want)
	}
	results := [][]provider.ToolResult{{{ID: "a", Text: `shown {"n":1}`}, {ID: "b", Text: "refused", Failed: true}, missing}}
	if f.asked != 2 || !reflect.DeepEqual(f.answered, results) {
		t.Errorf("asked %d, answered %#v", f.asked, f.answered)
	}
}

func TestARequestWithNoToolRefusesEveryCall(t *testing.T) {
	f := &turns{answers: []Answer{{Calls: []Call{{ID: "a", Name: "show"}}}, {Text: "ok"}}}
	var events []provider.Event
	err := Loop(context.Background(), provider.Request{}, f, func(e provider.Event) { events = append(events, e) })
	want := provider.ToolResult{ID: "a", Text: `Nothing is shown: there is no tool "show".`, Failed: true}
	if err != nil || len(events) != 4 || events[2] != provider.Event(want) {
		t.Errorf("events %#v, %v", events, err)
	}
}

func TestACallRunsOutOfItsTurns(t *testing.T) {
	call := Answer{Calls: []Call{{ID: "a", Name: "show", Input: json.RawMessage(`{}`)}}}
	f := &turns{}
	for range MaxTurns {
		f.answers = append(f.answers, call)
	}
	events, err := loop(t, f)
	if !errors.Is(err, provider.ErrTurns) || f.asked != MaxTurns || len(f.answered) != MaxTurns-1 {
		t.Fatalf("ended with %v after %d turns, %d answered", err, f.asked, len(f.answered))
	}
	if last := events[len(events)-1]; last != provider.Event(provider.ToolResult{ID: "a", Text: "shown {}"}) {
		t.Errorf("the calls of the last turn were not run: %#v", last)
	}
}

func TestTheCallsOfATurnThatStoppedAreNotRun(t *testing.T) {
	stopped := &provider.FailedError{Detail: "cut off"}
	f := &turns{answers: []Answer{{Text: "Hi", Calls: []Call{{ID: "a", Name: "show"}}, Stop: stopped}}}
	events, err := loop(t, f)
	want := []provider.Event{provider.Started{Model: "m"}, provider.Message{Text: "Hi"}}
	if !errors.Is(err, stopped) || !reflect.DeepEqual(events, want) {
		t.Errorf("events %#v, %v", events, err)
	}
}

func TestACallWithNothingSaidFails(t *testing.T) {
	_, err := loop(t, &turns{answers: []Answer{{}}})
	var failed *provider.FailedError
	if !errors.As(err, &failed) || failed.Detail != "the model answered with no text" {
		t.Errorf("an empty answer ended with %v", err)
	}
}

func TestATurnThatFailsEndsTheCall(t *testing.T) {
	refused := errors.New("refused")
	f := &turns{answers: []Answer{{Calls: []Call{{ID: "a", Name: "show"}}}}, errs: []error{nil, refused}}
	events, err := loop(t, f)
	if !errors.Is(err, refused) || f.asked != 2 {
		t.Errorf("ended with %v after %d turns", err, f.asked)
	}
	for _, e := range events {
		if _, ok := e.(provider.Message); ok {
			t.Errorf("a turn that failed gave %#v", e)
		}
	}
}

func TestEachCallOfAConversationHasAnIdOfItsOwn(t *testing.T) {
	ids := Taken([]Message{{Role: Assistant, Calls: []Call{{ID: "t3"}}}, {Role: User, Text: "hi"}})
	first := []Call{{ID: "x"}, {}, {ID: "x"}, {ID: "gradus_1_2"}, {}, {ID: "t3"}}
	ids.Give(first, 1)
	second := []Call{{ID: "x"}, {ID: "y"}}
	ids.Give(second, 2)
	var got []string
	for _, c := range append(first, second...) {
		got = append(got, c.ID)
	}
	want := []string{"x", "gradus_1_3", "gradus_1_4", "gradus_1_2", "gradus_1_5", "gradus_1_6", "gradus_2_1", "y"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the ids are %q, want %q", got, want)
	}
}

func TestATextOfSpacesIsNoText(t *testing.T) {
	f := &turns{answers: []Answer{{Text: "\n\n", Calls: []Call{{ID: "a", Name: "show"}}}, {Text: " "}}}
	events, err := loop(t, f)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if _, ok := e.(provider.Message); ok {
			t.Errorf("a text of spaces was given: %#v", e)
		}
	}
	if _, err := loop(t, &turns{answers: []Answer{{Text: " \n"}}}); err == nil {
		t.Error("a call that said only spaces answered")
	}
}

// TestAToolRunsWithinTheCallsTime: a tool is given the call's context, bounded by the adapter's
// time, so that a command it runs ends with the call, not after it.
func TestAToolRunsWithinTheCallsTime(t *testing.T) {
	ended := make(chan error, 1)
	wait := provider.Tool{Name: "wait", Run: func(ctx context.Context, _ json.RawMessage) (string, bool) {
		select {
		case <-ctx.Done():
			ended <- ctx.Err()
			return "ended", true
		case <-time.After(10 * time.Second):
			ended <- nil
			return "outlived the call", false
		}
	}}
	f := &turns{answers: []Answer{{Calls: []Call{{ID: "a", Name: "wait", Input: json.RawMessage(`{}`)}}}}}
	req := provider.Request{System: "s", Now: time.Now(), Turns: []provider.Turn{{By: provider.Learner, Text: "hi"}}, Tools: []provider.Tool{wait}}
	a := Adapter{Timeout: 50 * time.Millisecond}
	err := a.Run(context.Background(), req, func(provider.Request) Format { return asking{f} }, func(provider.Event) {})
	if !errors.Is(err, provider.ErrTimeout) {
		t.Errorf("the call ended with %v", err)
	}
	if err := <-ended; !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("the tool's context ended with %v, not with the call's time", err)
	}
}

// asking is a format whose turn asks the model as a request does: not once its context ended.
type asking struct{ *turns }

func (f asking) Turn(ctx context.Context, emit func(provider.Event)) (Answer, error) {
	if err := ctx.Err(); err != nil {
		return Answer{}, err
	}
	return f.turns.Turn(ctx, emit)
}
