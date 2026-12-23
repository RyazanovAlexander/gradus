package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/kits"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// answer is what the fake model says on every call: the call begun, its text in two pieces and
// whole, and the share of the subscription.
var answer = []provider.Event{
	provider.Started{Model: "fake-model", Version: "1.0.0"},
	provider.Delta{Text: "При"},
	provider.Delta{Text: "вет"},
	provider.Message{Text: "Привет"},
	provider.Quota{Status: "allowed", Windows: []provider.Window{{Name: "five_hour", Used: 0.25}}},
}

// logs keeps what the tutor says on its log.
type logs struct {
	mu    sync.Mutex
	lines []string
}

func (l *logs) printf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *logs) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

// newTutor is a tutor over a folder of courses of the test's own, calling p, in a context the
// test ends; it waits for its calls when the test is over.
func newTutor(t *testing.T, p provider.Provider) (*Tutor, context.CancelFunc, *logs) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	tu := New(ctx, course.NewStore(filepath.Join(t.TempDir(), "courses")), p, kittest.Registry(t))
	l := &logs{}
	tu.logf = l.printf
	t.Cleanup(func() {
		cancel()
		if err := tu.Wait(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return tu, cancel, l
}

// next is the next event of the watcher: from its backlog first, then from its events.
func next(t *testing.T, w *Watch) (Event, bool) {
	t.Helper()
	if len(w.Backlog) > 0 {
		event := w.Backlog[0]
		w.Backlog = w.Backlog[1:]
		return event, true
	}
	select {
	case event, ok := <-w.Events:
		return event, ok
	case <-time.After(5 * time.Second):
		t.Fatal("no event for 5 s")
		return nil, false
	}
}

// untilEnded is what the watcher is given up to the end of the call numbered call, that end
// included.
func untilEnded(t *testing.T, w *Watch, call int64) []Event {
	t.Helper()
	var events []Event
	for {
		event, ok := next(t, w)
		if !ok {
			t.Fatal("the watcher was let go")
		}
		events = append(events, event)
		if entry, ok := event.(Entry); ok && entry.Type == TypeCallEnded && ended(t, entry).Call == call {
			return events
		}
	}
}

// waitEnded waits for the end of the call numbered call in the course, and returns it.
func waitEnded(t *testing.T, tu *Tutor, id string, call int64) CallEnded {
	t.Helper()
	w, err := tu.Watch(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	events := untilEnded(t, w, call)
	return ended(t, events[len(events)-1].(Entry))
}

func ended(t *testing.T, entry Entry) CallEnded {
	t.Helper()
	var data CallEnded
	if err := json.Unmarshal(entry.Data, &data); err != nil {
		t.Fatal(err)
	}
	return data
}

// entries are the journal of the course, as type, author and data, one a line.
func entries(t *testing.T, tu *Tutor, id string) string {
	t.Helper()
	all, err := tu.Store().Entries(id)
	if err != nil {
		t.Fatal(err)
	}
	lines := make([]string, 0, len(all))
	for _, entry := range all {
		lines = append(lines, fmt.Sprintf("%d %s %s %s", entry.Seq, entry.By, entry.Type, entry.Data))
	}
	return strings.Join(lines, "\n")
}

func TestACourseCreatedCallsTheModelOnItsRequest(t *testing.T) {
	p := &fake.Provider{Events: answer}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Конкурентность в Go")
	if err != nil {
		t.Fatal(err)
	}
	if end := waitEnded(t, tu, created.ID, 2); end.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", end)
	}

	want := strings.Join([]string{
		`1 learner course.created {"request":"Конкурентность в Go"}`,
		`2 gradus call.started {"cause":1,"provider":"fake"}`,
		`3 model call.message {"call":2,"text":"Привет"}`,
		`4 gradus call.ended {"call":2,"model":"fake-model","version":"1.0.0","outcome":"answered"}`,
	}, "\n")
	if got := entries(t, tu, created.ID); got != want {
		t.Errorf("the journal is\n%s\nwant\n%s", got, want)
	}

	requests := p.Requests()
	if len(requests) != 1 {
		t.Fatalf("the model was called %d times", len(requests))
	}
	req := requests[0]
	if req.System != teacher.Prompt+"\n\n"+kits.Say(kittest.Kits(t))+"\n\n"+teacher.Kit || req.Now.IsZero() {
		t.Errorf("the request is %+v", req)
	}
	if len(req.Turns) != 1 || req.Turns[0].By != provider.Learner || req.Turns[0].Text != "Конкурентность в Go" ||
		!req.Turns[0].At.Equal(created.Created) {
		t.Errorf("the turns are %+v", req.Turns)
	}
}

func TestAMessageCallsTheModelOnTheWholeConversation(t *testing.T) {
	p := &fake.Provider{Events: answer}
	tu, _, _ := newTutor(t, p)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)

	w, err := tu.Watch(created.ID, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if len(w.Backlog) != 2 || w.Backlog[0] != (Call{}) {
		t.Fatalf("the backlog after the call is %+v, want no call under way and the quota", w.Backlog)
	}
	w.Backlog = nil
	sent, err := tu.Send(created.ID, "  Что такое канал?\n")
	if err != nil {
		t.Fatal(err)
	}
	if sent.Seq != 5 || sent.By != journal.Learner || sent.Type != course.TypeMessage || string(sent.Data) != `{"text":"Что такое канал?"}` {
		t.Errorf("Send returned %+v", sent)
	}

	// What a watcher is given, in order: the message, the call started, the pieces of the text,
	// the text whole, the quota, the end.
	var got []string
	for _, event := range untilEnded(t, w, 6) {
		switch e := event.(type) {
		case Entry:
			got = append(got, fmt.Sprintf("entry %d %s", e.Seq, e.Type))
		case Delta:
			got = append(got, fmt.Sprintf("delta %d %s", e.Call, e.Text))
		case Quota:
			got = append(got, fmt.Sprintf("quota %s %v", e.Status, e.Windows[0].Used))
		default:
			got = append(got, fmt.Sprintf("%T", e))
		}
	}
	want := []string{
		"entry 5 message.sent",
		"entry 6 call.started",
		"delta 6 При",
		"delta 6 вет",
		"entry 7 call.message",
		"quota allowed 0.25",
		"entry 8 call.ended",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the watcher was given\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	requests := p.Requests()
	if len(requests) != 2 {
		t.Fatalf("the model was called %d times", len(requests))
	}
	all, err := tu.Store().Entries(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	turns := requests[1].Turns
	wantTurns := []provider.Turn{
		{By: provider.Learner, At: all[0].At, Text: "Go"},
		{By: provider.Tutor, At: all[2].At, Text: "Привет"},
		{By: provider.Learner, At: all[4].At, Text: "Что такое канал?"},
	}
	if len(turns) != len(wantTurns) {
		t.Fatalf("the turns are %+v", turns)
	}
	for i, turn := range turns {
		if turn.By != wantTurns[i].By || turn.Text != wantTurns[i].Text || !turn.At.Equal(wantTurns[i].At) {
			t.Errorf("turn %d is %+v, want %+v", i, turn, wantTurns[i])
		}
	}
}

func TestAMessageWhileTheTutorAnswersIsRefused(t *testing.T) {
	hold := make(chan struct{})
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer, Hold: hold})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Send(created.ID, "Ещё вопрос"); !errors.Is(err, ErrBusy) {
		t.Fatalf("Send during the call returned %v, want ErrBusy", err)
	}
	close(hold)
	waitEnded(t, tu, created.ID, 2)
	if strings.Contains(entries(t, tu, created.ID), course.TypeMessage) {
		t.Error("a message refused is in the journal")
	}
	if _, err := tu.Send(created.ID, "Ещё вопрос"); err != nil {
		t.Errorf("Send after the call returned %v", err)
	}
	waitEnded(t, tu, created.ID, 6)
}

// renamed is a fake provider under a name of its own.
type renamed struct {
	*fake.Provider
	name string
}

func (r renamed) Name() string { return r.name }

func TestAProviderChosenDuringACallServesTheNextOne(t *testing.T) {
	hold := make(chan struct{})
	first := renamed{&fake.Provider{Events: answer, Hold: hold}, "claude-code"}
	tu, _, _ := newTutor(t, first)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	second := renamed{&fake.Provider{Events: answer}, "codex"}
	tu.Choose(second)
	close(hold)
	waitEnded(t, tu, created.ID, 2)
	if _, err := tu.Send(created.ID, "Ещё вопрос"); err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 6)
	if len(first.Requests()) != 1 || len(second.Requests()) != 1 {
		t.Errorf("the first provider took %d calls, the second %d", len(first.Requests()), len(second.Requests()))
	}
	journal := entries(t, tu, created.ID)
	if !strings.Contains(journal, `2 gradus call.started {"cause":1,"provider":"claude-code"}`) ||
		!strings.Contains(journal, `6 gradus call.started {"cause":5,"provider":"codex"}`) {
		t.Errorf("the journal names other providers:\n%s", journal)
	}
}

func TestCoursesCallTheModelEachOnItsOwn(t *testing.T) {
	hold := make(chan struct{})
	tu, _, _ := newTutor(t, &fake.Provider{Hold: hold})
	first, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	second, err := tu.Create("Rust")
	if err != nil {
		t.Fatal(err)
	}
	close(hold)
	waitEnded(t, tu, first.ID, 2)
	waitEnded(t, tu, second.ID, 2)
}

func TestAMessageThatIsNoneIsRefused(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)
	for text, want := range map[string]error{" ": course.ErrNoMessage, strings.Repeat("a", course.MaxMessage+1): course.ErrLongMessage} {
		if _, err := tu.Send(created.ID, text); !errors.Is(err, want) {
			t.Errorf("Send(%.10q…) returned %v, want %v", text, err, want)
		}
	}
	if _, err := tu.Send("2026-12-08-153012-aaaa", "Go"); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Send to no course returned %v", err)
	}
	if _, err := tu.Watch("..", 0); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Watch of no course returned %v", err)
	}
	if _, err := tu.Create(""); !errors.Is(err, course.ErrNoRequest) {
		t.Errorf("Create with no request returned %v", err)
	}
}

func TestEachEndOfACallIsWrittenWithItsOutcome(t *testing.T) {
	cases := map[Outcome]error{
		OutcomeNotFound:    fmt.Errorf("%w: claude is not found", provider.ErrNotFound),
		OutcomeNotSignedIn: provider.ErrNotSignedIn,
		OutcomeTooOld:      &provider.TooOldError{Version: "2.0.0", Least: "2.1.331"},
		OutcomeLocked:      &provider.LockError{Reason: "a tool that is not gradus's"},
		OutcomeTurns:       provider.ErrTurns,
		OutcomeTimeout:     provider.ErrTimeout,
		OutcomeUnauthorized: fmt.Errorf("%w: 401 Unauthorized: Incorrect API key provided",
			provider.ErrUnauthorized),
		OutcomeRateLimited: fmt.Errorf("%w: 429 Too Many Requests", provider.ErrRateLimited),
		OutcomeUnreachable: fmt.Errorf("%w: dial tcp 127.0.0.1:11434: connect: connection refused",
			provider.ErrUnreachable),
		OutcomeFailed: &provider.FailedError{Detail: "it fell"},
	}
	for want, err := range cases {
		t.Run(string(want), func(t *testing.T) {
			tu, _, l := newTutor(t, &fake.Provider{Err: err})
			created, createErr := tu.Create("Go")
			if createErr != nil {
				t.Fatal(createErr)
			}
			end := waitEnded(t, tu, created.ID, 2)
			if end.Outcome != want || end.Detail != err.Error() || end.Model != "" {
				t.Errorf("the call ended %+v, want %s with %q", end, want, err)
			}
			if log := l.String(); !strings.Contains(log, err.Error()) || !strings.Contains(log, want.advice(false)) {
				t.Errorf("the log is %q", log)
			}
		})
	}
}

func TestAStopEndsTheCallAndNoOtherStarts(t *testing.T) {
	tu, cancel, _ := newTutor(t, &fake.Provider{Events: answer[:2], Hold: make(chan struct{})})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := tu.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	all, err := tu.Store().Entries(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	last := all[len(all)-1]
	if last.Type != TypeCallEnded || ended(t, Entry{last}).Outcome != OutcomeStopped {
		t.Errorf("the last entry is %s %s", last.Type, last.Data)
	}
	if _, err := tu.Send(created.ID, "Ещё"); !errors.Is(err, ErrStopping) {
		t.Errorf("Send after the stop returned %v", err)
	}
	if _, err := tu.Create("Rust"); !errors.Is(err, ErrStopping) {
		t.Errorf("Create after the stop returned %v", err)
	}
	if got := entries(t, tu, created.ID); strings.Contains(got, course.TypeMessage) {
		t.Errorf("a message after the stop was written:\n%s", got)
	}
}

// stubborn is a provider that does not end its call when the context is done, only when it is
// let go.
type stubborn struct {
	go_ chan struct{}
}

func (stubborn) Name() string { return "stubborn" }

func (s stubborn) Call(context.Context, provider.Request, func(provider.Event)) error {
	<-s.go_
	return nil
}

func TestWaitGivesUpOnACallThatDoesNotEnd(t *testing.T) {
	p := stubborn{go_: make(chan struct{})}
	tu, cancel, _ := newTutor(t, p)
	if _, err := tu.Create("Go"); err != nil {
		t.Fatal(err)
	}
	cancel()
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer stop()
	if err := tu.Wait(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Wait returned %v", err)
	}
	close(p.go_)
}

func TestAWatcherWhoComesDuringAMessageIsGivenItsTextSoFar(t *testing.T) {
	hold := make(chan struct{})
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer[:3], Hold: hold})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	// The first watcher sees the text grow to the whole of what is said: the pieces it missed come
	// as one Partial, the rest as Deltas.
	first, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	var text string
	for text != "Привет" {
		event, ok := next(t, first)
		if !ok {
			t.Fatal("the watcher was let go")
		}
		switch e := event.(type) {
		case Partial:
			text = e.Text
		case Delta:
			text += e.Text
		}
	}

	second, err := tu.Watch(created.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if len(second.Backlog) != 2 || second.Backlog[0] != (Call{Call: 2}) || second.Backlog[1] != (Partial{Call: 2, Text: "Привет"}) {
		t.Errorf("the backlog after the call started is %+v", second.Backlog)
	}
	close(hold)
	waitEnded(t, tu, created.ID, 2)

	third, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	for _, event := range third.Backlog {
		if _, ok := event.(Partial); ok {
			t.Errorf("the backlog after the call has %+v", event)
		}
	}
}

func TestACallACrashCutOffIsNoCallUnderWay(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	// What a crash leaves: the call started, and never ended.
	if _, err := tu.Store().Append(created.ID, journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"}); err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	var got []string
	for _, event := range w.Backlog {
		got = append(got, fmt.Sprintf("%T %+v", event, event))
	}
	if len(w.Backlog) != 3 || w.Backlog[0].(Entry).Seq != 1 || w.Backlog[1].(Entry).Seq != 2 || w.Backlog[2] != (Call{}) {
		t.Errorf("the backlog is\n%s\nwant the two entries, then no call under way", strings.Join(got, "\n"))
	}
	// The learner can write again, and the call it makes is under way.
	hold := make(chan struct{})
	tu.provider = &fake.Provider{Events: answer[:1], Hold: hold}
	if _, err := tu.Send(created.ID, "Привет"); err != nil {
		t.Fatal(err)
	}
	again, err := tu.Watch(created.ID, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if len(again.Backlog) != 1 || again.Backlog[0] != (Call{Call: 4}) {
		t.Errorf("the backlog during the call is %+v, want the call 4 under way", again.Backlog)
	}
	close(hold)
	waitEnded(t, tu, created.ID, 4)
}

func TestALineCutOffIsSetAsideAndIsNoTurn(t *testing.T) {
	p := &fake.Provider{Events: answer}
	tu, _, _ := newTutor(t, p)
	// The course was made by gradus before it stopped, while it wrote the call started.
	before := course.NewStore(tu.Store().Dir())
	created, err := before.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	before.Close()
	file, err := os.OpenFile(course.JournalPath(tu.Store().Folder(created.ID)), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(`{"seq":2,"at":"2026-12-08T15:30:13.000+03:00","by":"gradus","type":"call.sta`); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := tu.Send(created.ID, "Привет"); err != nil {
		t.Fatal(err)
	}
	if got := waitEnded(t, tu, created.ID, 4); got.Outcome != OutcomeAnswered {
		t.Fatalf("the call ended %+v", got)
	}
	var types []string
	all, err := tu.Store().Entries(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range all {
		types = append(types, entry.Type)
	}
	if got := strings.Join(types, " "); got != "course.created line.set_aside message.sent call.started call.message call.ended" {
		t.Fatalf("the journal reads %s", got)
	}
	requests := p.Requests()
	if len(requests) != 1 {
		t.Fatalf("the model was called %d times", len(requests))
	}
	var turns []string
	for _, turn := range requests[0].Turns {
		turns = append(turns, fmt.Sprintf("%s %s", turn.By, turn.Text))
	}
	if got := strings.Join(turns, "\n"); got != "learner Go\nlearner Привет" {
		t.Errorf("the model was given\n%s\nwant the request and the message alone", got)
	}
}

func TestTheLastQuotaIsGivenToEveryWatcher(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	first, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, first.ID, 2)
	second, err := tu.Store().Create("Rust")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(second.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	want := Quota{answer[4].(provider.Quota)}
	if len(w.Backlog) != 2 || w.Backlog[0] != (Call{}) || fmt.Sprint(w.Backlog[1]) != fmt.Sprint(want) {
		t.Errorf("the backlog of another course is %+v, want %+v", w.Backlog, want)
	}
}

func TestAWatcherThatFallsBehindIsLetGo(t *testing.T) {
	var many []provider.Event
	for range watchBuffer + 1 {
		many = append(many, provider.Delta{Text: "."})
	}
	hold := make(chan struct{})
	tu, _, _ := newTutor(t, &fake.Provider{Events: many, Hold: hold})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Send(created.ID, "Go"); err != nil {
		t.Fatal(err)
	}
	// It reads nothing while the call gives more than it holds, and is let go: once the whole text
	// is said, as another watcher learns, it holds what it was given before.
	for {
		other, err := tu.Watch(created.ID, 3)
		if err != nil {
			t.Fatal(err)
		}
		other.Close()
		if len(other.Backlog) == 2 && len(other.Backlog[1].(Partial).Text) == len(many) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	received := 0
	for range w.Events {
		received++
	}
	if received != watchBuffer {
		t.Errorf("the watcher was given %d events before it was let go, want %d", received, watchBuffer)
	}
	w.Close()
	w.Close()
	close(hold)
	waitEnded(t, tu, created.ID, 3)
}

func TestAJournalThatCannotBeTurnedIntoAConversationFailsTheCall(t *testing.T) {
	for name, entry := range map[string]struct {
		typ  string
		data any
	}{
		"an unknown type": {"goal.drafted", map[string]string{"subject": "Go"}},
		"a message":       {course.TypeMessage, map[string]int{"text": 1}},
		"a model's text":  {TypeCallMessage, map[string]string{"call": "one"}},
		"the request":     {course.TypeCreated, map[string]bool{"request": true}},
	} {
		t.Run(name, func(t *testing.T) {
			p := &fake.Provider{}
			tu, _, _ := newTutor(t, p)
			created, err := tu.Store().Create("Go")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tu.Store().Append(created.ID, journal.Gradus, entry.typ, entry.data); err != nil {
				t.Fatal(err)
			}
			if _, err := tu.Send(created.ID, "Go"); err != nil {
				t.Fatal(err)
			}
			if end := waitEnded(t, tu, created.ID, 4); end.Outcome != OutcomeFailed || !strings.Contains(end.Detail, "entry 2") {
				t.Errorf("the call ended %+v", end)
			}
			if len(p.Requests()) != 0 {
				t.Error("the model was called")
			}
		})
	}
}

// losing is a provider whose call moves the course's journal away while the model's first message
// is written, and back before its second.
type losing struct {
	path string
}

func (losing) Name() string { return "losing" }

func (l losing) Call(_ context.Context, _ provider.Request, emit func(provider.Event)) error {
	if err := os.Rename(l.path, l.path+".away"); err != nil {
		return err
	}
	emit(provider.Message{Text: "Привет"})
	if err := os.Rename(l.path+".away", l.path); err != nil {
		return err
	}
	emit(provider.Message{Text: "Как дела?"})
	return nil
}

func TestAMessageOfTheModelThatIsNotWrittenFailsTheCall(t *testing.T) {
	store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.Dir(), created.ID, "state", "journal.jsonl")
	tu := New(t.Context(), store, losing{path: path}, kittest.Registry(t))
	l := &logs{}
	tu.logf = l.printf
	// Watched before the call: while the call has its journal away, the course is not there.
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if _, err := tu.Send(created.ID, "Go"); err != nil {
		t.Fatal(err)
	}
	events := untilEnded(t, w, 3)
	end := ended(t, events[len(events)-1].(Entry))
	if end.Outcome != OutcomeFailed || !strings.Contains(end.Detail, "the model's message could not be written into the journal") {
		t.Errorf("the call ended %+v", end)
	}
	// The message after the lost one is not written either: the journal has no hole in the call.
	if got := entries(t, tu, created.ID); strings.Contains(got, TypeCallMessage) {
		t.Errorf("the journal is\n%s", got)
	}
	if !strings.Contains(l.String(), end.Detail) {
		t.Errorf("the log is %q", l.String())
	}
}

func TestTheEndOfACallThatIsNotWrittenIsSaid(t *testing.T) {
	store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
	created, err := store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(store.Dir(), created.ID, "state", "journal.jsonl")
	tu := New(t.Context(), store, stubborn{go_: make(chan struct{})}, kittest.Registry(t))
	l := &logs{}
	tu.logf = l.printf
	if _, err := tu.Send(created.ID, "Go"); err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	close(tu.provider.(stubborn).go_)
	if err := tu.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(l.String(), "is not in its journal") {
		t.Errorf("the log is %q", l.String())
	}
	// No entry says that the call ended: the watcher is told that none is under way.
	if len(w.Backlog) != 1 || w.Backlog[0] != (Call{Call: 3}) {
		t.Fatalf("the backlog during the call is %+v", w.Backlog)
	}
	w.Backlog = nil
	if event, ok := next(t, w); !ok || event != (Call{}) {
		t.Errorf("the watcher was given %+v, %v, want no call under way", event, ok)
	}
}

func TestACallThatCannotStartIsSaidAndTheEntryStays(t *testing.T) {
	tu, _, l := newTutor(t, &fake.Provider{})
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	w.Backlog = nil
	// gradus begins to stop between the check of a message and the start of its call.
	r := tu.room(created.ID)
	r.mu.Lock()
	tu.mu.Lock()
	tu.stopping = true
	tu.mu.Unlock()
	tu.startOrSay(created.ID, r, 1)
	r.mu.Unlock()
	if !strings.Contains(l.String(), ErrStopping.Error()) {
		t.Errorf("the log is %q", l.String())
	}
	if r.call != 0 {
		t.Error("the course is held by a call that did not start")
	}
	// No entry says that no call started: the watcher is told so.
	if event, ok := next(t, w); !ok || event != (Call{}) {
		t.Errorf("the watcher was given %+v, %v, want no call under way", event, ok)
	}
}

func TestANewQuotaReachesTheWatchersOfEveryCourse(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	other, err := tu.Store().Create("Rust")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(other.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if len(w.Backlog) != 1 || w.Backlog[0] != (Call{}) {
		t.Fatalf("the backlog of a course with no call is %+v", w.Backlog)
	}
	w.Backlog = nil
	if _, err := tu.Create("Go"); err != nil {
		t.Fatal(err)
	}
	event, ok := next(t, w)
	if want := (Quota{answer[4].(provider.Quota)}); !ok || fmt.Sprint(event) != fmt.Sprint(want) {
		t.Errorf("the watcher of another course was given %+v, want %+v", event, want)
	}
}

func TestNoRoomIsKeptForAnIDThatNamesNoCourse(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{})
	for _, id := range []string{"2026-12-08-153012-aaaa", "2026-12-08-153012-bbbb", ".."} {
		if _, err := tu.Watch(id, 0); !errors.Is(err, course.ErrNotFound) {
			t.Errorf("Watch(%q) returned %v", id, err)
		}
		if _, err := tu.Send(id, "Go"); !errors.Is(err, course.ErrNotFound) {
			t.Errorf("Send(%q) returned %v", id, err)
		}
	}
	tu.mu.Lock()
	defer tu.mu.Unlock()
	if len(tu.rooms) != 0 {
		t.Errorf("the tutor keeps %d rooms for no course", len(tu.rooms))
	}
}

func TestOutcomeOfAnErrorAfterTheStopIsTheStop(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := outcomeOf(ctx, provider.ErrTimeout); got != OutcomeStopped {
		t.Errorf("an error after the stop is %s", got)
	}
	if got := outcomeOf(ctx, nil); got != OutcomeAnswered {
		t.Errorf("an answer after the stop is %s", got)
	}
}
