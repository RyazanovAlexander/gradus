package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

const (
	scaleInput = `{"title":"Темы","steps":["не знаком","слышал","пользуюсь"],"topics":["Каналы","context"]}`
	goalInput  = `{"subject":"Конкурентность в Go","why":"Писать конкурентный код","term":"Не указаны","finish":["Нахожу гонку"],"kit":"` + kittest.ID + `"}`
)

// asking is what the fake model does on every call: it writes a text, shows a scale and drafts the
// goal, each call of a tool under an id of the provider's, followed by its result.
var asking = []provider.Event{
	provider.Started{Model: "fake-model"},
	provider.Message{Text: "Оцените темы"},
	provider.ToolUse{ID: "call_a", Name: widget.Scale, Input: json.RawMessage(scaleInput)},
	provider.ToolResult{ID: "call_a", Text: "shown"},
	provider.ToolUse{ID: "call_b", Name: widget.Goal, Input: json.RawMessage(goalInput)},
	provider.ToolResult{ID: "call_b", Text: "shown"},
}

// asked is a course created with the tutor calling the model as asking does, its first call
// ended: the scale is the entry 4 and the draft of the goal the entry 6.
func asked(t *testing.T) (*Tutor, *fake.Provider, string) {
	t.Helper()
	p := &fake.Provider{Events: asking}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if end := waitEnded(t, tu, created.ID, 2); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}
	return tu, p, created.ID
}

func TestACallOfAToolIsWrittenWithItsResult(t *testing.T) {
	tu, p, id := asked(t)
	want := strings.Join([]string{
		`1 learner course.created {"request":"Go"}`,
		`2 gradus call.started {"cause":1,"provider":"fake"}`,
		`3 model call.message {"call":2,"text":"Оцените темы"}`,
		`4 model call.tool {"call":2,"name":"ask_scale","input":` + scaleInput + `}`,
		`5 gradus call.result {"call":2,"tool":4,"text":"shown","failed":false}`,
		`6 model call.tool {"call":2,"name":"draft_goal","input":` + goalInput + `}`,
		`7 gradus call.result {"call":2,"tool":6,"text":"shown","failed":false}`,
		`8 gradus call.ended {"call":2,"model":"fake-model","outcome":"answered"}`,
	}, "\n")
	if got := entries(t, tu, id); got != want {
		t.Errorf("the journal is\n%s\nwant\n%s", got, want)
	}
	req := p.Requests()[0]
	if len(req.Tools) != len(widget.Tools([]string{kittest.ID}))+4 || req.Tools[0].Name != widget.Scale {
		t.Errorf("the call was given the tools %+v", req.Tools)
	}
	// The draft names the course.
	if got, err := tu.Store().Get(id); err != nil || got.Name != "Конкурентность в Go" {
		t.Errorf("the course is %+v, %v", got, err)
	}
}

func TestAnAnswerToAWidgetCallsTheModelOnIt(t *testing.T) {
	tu, p, id := asked(t)
	answered, err := tu.Answer(id, 4, json.RawMessage(`{"steps":[1,2]}`))
	if err != nil {
		t.Fatal(err)
	}
	if answered.Seq != 9 || answered.By != journal.Learner || answered.Type != widget.TypeAnswered ||
		string(answered.Data) != `{"tool":4,"answer":{"steps":[1,2]}}` {
		t.Errorf("Answer returned %+v", answered)
	}
	if end := waitEnded(t, tu, id, 10); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}
	requests := p.Requests()
	if len(requests) != 2 {
		t.Fatalf("the model was called %d times", len(requests))
	}
	var got []string
	for _, turn := range requests[1].Turns {
		switch {
		case turn.Tool != nil:
			got = append(got, string(turn.By)+" tool "+turn.Tool.ID+" "+turn.Tool.Name)
		case turn.Result != nil:
			got = append(got, string(turn.By)+" result "+turn.Result.ID+" "+turn.Result.Text)
		default:
			got = append(got, string(turn.By)+" "+turn.Text)
		}
	}
	want := []string{
		"learner Go",
		"tutor Оцените темы",
		"tutor tool t4 ask_scale",
		"gradus result t4 shown",
		"tutor tool t6 draft_goal",
		"gradus result t6 shown",
		"learner Answer to the widget t4, ask_scale «Темы»:\nКаналы: слышал\ncontext: пользуюсь",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the turns are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// A widget is answered again, after the conversation went on.
	if _, err := tu.Answer(id, 4, json.RawMessage(`{"steps":[0,0]}`)); err != nil {
		t.Errorf("an answer given again is refused: %v", err)
	}
	waitEnded(t, tu, id, 18)
}

func TestAnAnswerThatFitsNoWidgetIsRefusedAndNotWritten(t *testing.T) {
	tu, p, id := asked(t)
	for _, c := range []struct {
		tool   int64
		answer string
		err    error
	}{
		{3, `{"steps":[0,0]}`, widget.ErrNoWidget},
		{6, `{}`, widget.ErrNoWidget},
		{99, `{}`, widget.ErrNoWidget},
		{4, `{"steps":[0]}`, widget.ErrBadAnswer},
	} {
		if _, err := tu.Answer(id, c.tool, json.RawMessage(c.answer)); !errors.Is(err, c.err) {
			t.Errorf("Answer(%d, %s) = %v, want %v", c.tool, c.answer, err, c.err)
		}
	}
	if _, err := tu.Answer("2026-12-08-153012-zzzz", 4, json.RawMessage(`{"steps":[0,0]}`)); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("an answer in no course = %v", err)
	}
	if got := entries(t, tu, id); strings.Contains(got, widget.TypeAnswered) {
		t.Errorf("a refused answer is written:\n%s", got)
	}
	if len(p.Requests()) != 1 {
		t.Errorf("a refused answer called the model")
	}
}

func TestTheLatestDraftIsConfirmedAndCallsTheModel(t *testing.T) {
	tu, p, id := asked(t)
	if _, err := tu.Send(id, "Срок — месяц"); err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, id, 10)
	// The second call drafted the goal again, as the entry 14.
	if _, err := tu.Confirm(id, 6); !errors.Is(err, widget.ErrNotLatest) {
		t.Errorf("Confirm of a draft replaced = %v, want ErrNotLatest", err)
	}
	if _, err := tu.Confirm(id, 12); !errors.Is(err, widget.ErrNoDraft) {
		t.Errorf("Confirm of a scale = %v, want ErrNoDraft", err)
	}
	if _, err := tu.Confirm("2026-12-08-153012-zzzz", 14); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Confirm in no course = %v", err)
	}
	confirmed, err := tu.Confirm(id, 14)
	if err != nil {
		t.Fatal(err)
	}
	if confirmed.Seq != 17 || confirmed.By != journal.Learner || confirmed.Type != widget.TypeConfirmed || string(confirmed.Data) != `{"tool":14}` {
		t.Errorf("Confirm returned %+v", confirmed)
	}
	// The confirmation calls the model (entry 32).
	if end := waitEnded(t, tu, id, 18); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}
	if got := entries(t, tu, id); !strings.Contains(got, `17 learner goal.confirmed {"tool":14}`+"\n"+`18 gradus call.started {"cause":17,"provider":"fake"}`) {
		t.Errorf("the journal is\n%s", got)
	}
	requests := p.Requests()
	if n := len(requests); n != 3 {
		t.Fatalf("the model was called %d times", n)
	}
	// The confirmation is a turn of the learner's, before the route as it stands.
	turns := requests[2].Turns
	if got := turns[len(turns)-2]; got.By != provider.Learner || got.Text != "Confirmed the draft of the goal t14." {
		t.Errorf("the confirmation is the turn %+v", got)
	}
}

func TestNoAnswerNorConfirmationWhileTheTutorAnswers(t *testing.T) {
	hold := make(chan struct{})
	p := &fake.Provider{Events: asking, Hold: hold}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for {
		event, _ := next(t, w)
		if entry, ok := event.(Entry); ok && entry.Seq == 7 {
			break
		}
	}
	if _, err := tu.Answer(created.ID, 4, json.RawMessage(`{"steps":[0,0]}`)); !errors.Is(err, ErrBusy) {
		t.Errorf("Answer during a call = %v, want ErrBusy", err)
	}
	if _, err := tu.Confirm(created.ID, 6); !errors.Is(err, ErrBusy) {
		t.Errorf("Confirm during a call = %v, want ErrBusy", err)
	}
	close(hold)
	waitEnded(t, tu, created.ID, 2)
}

func TestNoAnswerOnceGradusStops(t *testing.T) {
	tu, _, id := asked(t)
	if err := tu.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Answer(id, 4, json.RawMessage(`{"steps":[0,0]}`)); !errors.Is(err, ErrStopping) {
		t.Errorf("Answer once gradus stops = %v, want ErrStopping", err)
	}
	// A confirmation calls the model, so it is refused too, and not written.
	if _, err := tu.Confirm(id, 6); !errors.Is(err, ErrStopping) {
		t.Errorf("Confirm once gradus stops = %v, want ErrStopping", err)
	}
	if got := entries(t, tu, id); strings.Contains(got, widget.TypeConfirmed) {
		t.Errorf("a refused confirmation is written:\n%s", got)
	}
}

func TestAResultOfNoCallOfAToolFailsTheCall(t *testing.T) {
	p := &fake.Provider{Events: []provider.Event{
		provider.ToolResult{ID: "call_x", Text: "shown"},
		provider.Message{Text: "after"},
	}}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	end := waitEnded(t, tu, created.ID, 2)
	if end.Outcome != OutcomeFailed || !strings.Contains(end.Detail, `"call_x", which the model did not make`) {
		t.Errorf("the call ended %+v", end)
	}
	if got := entries(t, tu, created.ID); strings.Contains(got, "call.result") || strings.Contains(got, "after") {
		t.Errorf("the journal is\n%s", got)
	}
}

func TestAnInputThatIsNoJSONIsKeptAsAString(t *testing.T) {
	p := &fake.Provider{Events: []provider.Event{
		provider.ToolUse{ID: "a", Name: widget.Text, Input: json.RawMessage(`{"title":`)},
		provider.ToolResult{ID: "a", Text: "Nothing is shown", Failed: true},
		provider.ToolUse{ID: "b", Name: widget.Text},
	}}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)
	got := entries(t, tu, created.ID)
	for _, want := range []string{
		`3 model call.tool {"call":2,"name":"ask_text","input":"{\"title\":"}`,
		`4 gradus call.result {"call":2,"tool":3,"text":"Nothing is shown","failed":true}`,
		`5 model call.tool {"call":2,"name":"ask_text","input":{}}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the journal is\n%s\nwant in it\n%s", got, want)
		}
	}
}

// moving is a provider whose call gives its events and moves the course's journal away before the
// one numbered away, so that it is not written, and back after it.
type moving struct {
	path   string
	events []provider.Event
	away   int
}

func (moving) Name() string { return "moving" }

func (m moving) Call(_ context.Context, _ provider.Request, emit func(provider.Event)) error {
	for i, event := range m.events {
		if i == m.away {
			if err := os.Rename(m.path, m.path+".away"); err != nil {
				return err
			}
		}
		emit(event)
		if i == m.away {
			if err := os.Rename(m.path+".away", m.path); err != nil {
				return err
			}
		}
	}
	return nil
}

func TestACallOfAToolOrAResultThatIsNotWrittenFailsTheCall(t *testing.T) {
	use := provider.ToolUse{ID: "a", Name: widget.Scale, Input: json.RawMessage(scaleInput)}
	result := provider.ToolResult{ID: "a", Text: "shown"}
	for name, c := range map[string]struct {
		away int
		says string
	}{
		"the call":   {0, "the model's call of ask_scale could not be written"},
		"the result": {1, "the result of a tool could not be written"},
	} {
		t.Run(name, func(t *testing.T) {
			store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
			created, err := store.Create("Go")
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(store.Dir(), created.ID, "state", "journal.jsonl")
			events := []provider.Event{use, result, use, result}
			tu := New(t.Context(), store, moving{path: path, events: events, away: c.away}, kittest.Registry(t))
			tu.logf = (&logs{}).printf
			// Watched before the call: while the call has its journal away, the course is not there.
			w, err := tu.Watch(created.ID, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			if _, err := tu.Send(created.ID, "Go"); err != nil {
				t.Fatal(err)
			}
			written := untilEnded(t, w, 3)
			end := ended(t, written[len(written)-1].(Entry))
			if end.Outcome != OutcomeFailed || !strings.Contains(end.Detail, c.says) {
				t.Errorf("the call ended %+v", end)
			}
			// Nothing of the call after the lost entry is written.
			if got := entries(t, tu, created.ID); strings.Count(got, "call.tool") > 1 || strings.Contains(got, "call.result") {
				t.Errorf("the journal is\n%s", got)
			}
		})
	}
}

func TestTheContextPairsEveryCallOfAToolWithAResult(t *testing.T) {
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	entry := func(seq int64, by journal.Author, typ string, data any) journal.Entry {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		return journal.Entry{Seq: seq, At: at.Add(time.Duration(seq) * time.Second), By: by, Type: typ, Data: raw}
	}
	call := func(seq int64, name, input string) journal.Entry {
		return entry(seq, journal.Model, widget.TypeTool, widget.ToolCall{Call: 2, Name: name, Input: json.RawMessage(input)})
	}
	req, err := request("/course", toolset.Execution{}, kittest.Registry(t).Now(), []journal.Entry{
		entry(1, journal.Learner, course.TypeCreated, course.Created{Request: "Go"}),
		entry(2, journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"}),
		// A call of a tool whose result a crash left unwritten.
		call(3, widget.Scale, scaleInput),
		// A result written after the text the model went on with.
		call(4, widget.Goal, goalInput),
		entry(5, journal.Model, TypeCallMessage, CallMessage{Call: 2, Text: "Вот цель"}),
		entry(6, journal.Gradus, widget.TypeResult, widget.Result{Call: 2, Tool: 4, Text: "shown"}),
		// An input that was no JSON, kept as a string.
		call(7, widget.Text, `"{\"title\":"`),
		entry(8, journal.Gradus, widget.TypeResult, widget.Result{Call: 2, Tool: 7, Text: "Nothing is shown", Failed: true}),
		entry(9, journal.Gradus, TypeCallEnded, CallEnded{Call: 2, Outcome: OutcomeAnswered}),
		entry(10, journal.Learner, course.TypeMessage, course.Message{Text: "Ау"}),
		// An answer that no longer fits its widget, as a later gradus may read it.
		entry(11, journal.Learner, widget.TypeAnswered, widget.Answered{Tool: 3, Answer: json.RawMessage(`{"steps":[7,7]}`)}),
		call(12, widget.Text, `{"title":"T"}`),
	}, "system", at)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, turn := range req.Turns {
		switch {
		case turn.Tool != nil:
			got = append(got, "tool "+turn.Tool.ID+" "+string(turn.Tool.Input))
		case turn.Result != nil:
			got = append(got, "result "+turn.Result.ID+" "+turn.Result.Text)
			if turn.Result.Text == notShown && (!turn.Result.Failed || turn.By != provider.Gradus) {
				t.Errorf("the result made up is %+v", turn)
			}
		default:
			got = append(got, turn.Text)
		}
	}
	want := []string{
		"Go",
		"tool t3 " + scaleInput, "result t3 " + notShown,
		"tool t4 " + goalInput, "result t4 shown",
		"Вот цель",
		"tool t7 {}", "result t7 Nothing is shown",
		"Ау",
		"Answer to the widget t3, ask_scale:\n{\"steps\":[7,7]}",
		`tool t12 {"title":"T"}`, "result t12 " + notShown,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the turns are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestAJournalOfWidgetsThatCannotBeReadFailsTheContext(t *testing.T) {
	at := time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)
	entry := func(seq int64, typ string, data any) journal.Entry {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		return journal.Entry{Seq: seq, At: at, By: journal.Learner, Type: typ, Data: raw}
	}
	created := entry(1, course.TypeCreated, course.Created{Request: "Go"})
	scale := entry(2, widget.TypeTool, widget.ToolCall{Call: 1, Name: widget.Scale, Input: json.RawMessage(scaleInput)})
	for name, journal := range map[string][]journal.Entry{
		"a call of a tool":           {created, entry(2, widget.TypeTool, "x")},
		"a result":                   {created, scale, entry(3, widget.TypeResult, "x")},
		"an answer":                  {created, scale, entry(3, widget.TypeAnswered, "x")},
		"an answer to no call":       {created, entry(2, widget.TypeAnswered, widget.Answered{Tool: 9, Answer: json.RawMessage(`{}`)})},
		"a second result":            {created, scale, entry(3, widget.TypeResult, widget.Result{Tool: 2}), entry(4, widget.TypeResult, widget.Result{Tool: 2})},
		"a confirmation":             {created, entry(2, widget.TypeConfirmed, "x")},
		"a result of no call":        {created, entry(2, widget.TypeResult, widget.Result{Tool: 9})},
		"a confirmation of no draft": {created, scale, entry(3, widget.TypeConfirmed, widget.Confirmed{Tool: 2})},
	} {
		if _, err := request("/course", toolset.Execution{}, kittest.Registry(t).Now(), journal, "system", at); err == nil {
			t.Errorf("%s: the context is put together", name)
		}
	}
}

func TestACallOfAToolLeftWithNoResultFailsTheCall(t *testing.T) {
	p := &fake.Provider{Events: []provider.Event{
		provider.ToolUse{ID: "a", Name: widget.Text, Input: json.RawMessage(`{"title":"T"}`)},
		provider.Message{Text: "Ответьте"},
	}}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	end := waitEnded(t, tu, created.ID, 2)
	if end.Outcome != OutcomeFailed || !strings.Contains(end.Detail, "no result of a call of a tool") {
		t.Errorf("the call ended %+v", end)
	}
}
