package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
)

// removed is a removal of the course's container that says it was asked, and fails with err.
type removed struct {
	asked int
	err   error
}

func (r *removed) remove() error {
	r.asked++
	return r.err
}

func TestADeletionInterruptsTheCallAndErasesTheCourse(t *testing.T) {
	hold := make(chan struct{})
	defer close(hold)
	tu, _, logged := newTutor(t, &fake.Provider{Events: answer, Hold: hold})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	// The call has begun and holds, its message written.
	for {
		event, ok := next(t, w)
		if !ok {
			t.Fatal("the watcher was let go")
		}
		if entry, ok := event.(Entry); ok && entry.Type == TypeCallMessage {
			break
		}
	}

	var container removed
	if err := tu.Delete(created.ID, container.remove); err != nil {
		t.Fatal(err)
	}

	if container.asked != 1 {
		t.Errorf("the container was asked to go %d times, want once", container.asked)
	}
	if _, err := os.Lstat(tu.Store().Folder(created.ID)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the course's folder is still there: %v", err)
	}
	var events []Event
	for {
		event, ok := next(t, w)
		if !ok {
			break
		}
		events = append(events, event)
	}
	if len(events) == 0 || events[len(events)-1] != (Deleted{}) {
		t.Fatalf("the watcher was given %#v, want Deleted last", events)
	}
	for _, event := range events {
		if entry, ok := event.(Entry); ok {
			t.Errorf("an entry was written after the deletion began: %+v", entry)
		}
	}
	if logged.String() != "" {
		t.Errorf("the interrupted call is said on the log: %s", logged)
	}
	if _, err := tu.Send(created.ID, "Ещё"); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Send after the deletion returned %v", err)
	}
	if _, err := tu.Watch(created.ID, 0); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Watch after the deletion returned %v", err)
	}
	tu.mu.Lock()
	defer tu.mu.Unlock()
	if len(tu.rooms) != 0 {
		t.Errorf("the tutor keeps %d rooms after the deletion", len(tu.rooms))
	}
}

func TestACourseBeingDeletedTakesNothingMore(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)
	before := entries(t, tu, created.ID)

	// While the container is removed, the course takes nothing more.
	refused := func() error {
		if _, err := tu.Send(created.ID, "Ещё"); !errors.Is(err, course.ErrNotFound) {
			t.Errorf("Send during the deletion returned %v", err)
		}
		if _, err := tu.Ask(created.ID); !errors.Is(err, course.ErrNotFound) {
			t.Errorf("Ask during the deletion returned %v", err)
		}
		if _, err := tu.Watch(created.ID, 0); !errors.Is(err, course.ErrNotFound) {
			t.Errorf("Watch during the deletion returned %v", err)
		}
		if got := entries(t, tu, created.ID); got != before {
			t.Errorf("the journal changed during the deletion:\n%s\nwant\n%s", got, before)
		}
		return nil
	}
	if err := tu.Delete(created.ID, refused); err != nil {
		t.Fatal(err)
	}
	if tu.Store().Has(created.ID) {
		t.Error("the course is still there")
	}
}

func TestACourseWhoseContainerStaysIsGivenBack(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)

	container := removed{err: errors.New("docker did not answer")}
	if err := tu.Delete(created.ID, container.remove); !errors.Is(err, container.err) {
		t.Fatalf("Delete returned %v, want the container's failure", err)
	}
	// Nothing of it is erased: it goes on.
	if _, err := tu.Send(created.ID, "Ещё"); err != nil {
		t.Fatalf("Send after the failed deletion returned %v", err)
	}
	waitEnded(t, tu, created.ID, 6)

	// Asked again, it goes to its end.
	container.err = nil
	if err := tu.Delete(created.ID, container.remove); err != nil {
		t.Fatal(err)
	}
	if tu.Store().Has(created.ID) {
		t.Error("the course is still there")
	}
	if err := tu.Delete(created.ID, container.remove); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("a third deletion returned %v, want course.ErrNotFound", err)
	}
}

func TestADeletionAskedAgainTellsTheWatchersOfACourseHalfErased(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	// What an erasure that failed half-way may leave: the journal gone, the folder there.
	if err := os.Remove(course.JournalPath(tu.Store().Folder(created.ID))); err != nil {
		t.Fatal(err)
	}
	var container removed
	if err := tu.Delete(created.ID, container.remove); err != nil {
		t.Fatal(err)
	}
	var last Event
	for {
		event, ok := next(t, w)
		if !ok {
			break
		}
		last = event
	}
	if last != (Deleted{}) {
		t.Errorf("the watcher was given %#v last, want Deleted", last)
	}
	tu.mu.Lock()
	defer tu.mu.Unlock()
	if len(tu.rooms) != 0 {
		t.Errorf("the tutor keeps %d rooms after the deletion", len(tu.rooms))
	}
}

// late is a provider whose call, once interrupted, still gives what the model said: an engine whose
// output was read before it was stopped.
type late struct{ began chan struct{} }

func (late) Name() string { return "late" }

func (l late) Call(ctx context.Context, _ provider.Request, emit func(provider.Event)) error {
	close(l.began)
	<-ctx.Done()
	emit(provider.Delta{Text: "Поздно"})
	emit(provider.Message{Text: "Поздно"})
	emit(provider.ToolUse{ID: "t1", Name: "write_file", Input: json.RawMessage(`{}`)})
	emit(provider.ToolResult{ID: "t1", Text: "ok"})
	return ctx.Err()
}

func TestWhatAnInterruptedCallStillSaysIsNotWritten(t *testing.T) {
	began := make(chan struct{})
	tu, _, _ := newTutor(t, late{began: began})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	<-began
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	w.Backlog = nil
	var journal string
	keep := func() error {
		journal = entries(t, tu, created.ID)
		return nil
	}
	if err := tu.Delete(created.ID, keep); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(journal, TypeCallMessage) || strings.Contains(journal, TypeCallEnded) || strings.Contains(journal, "write_file") {
		t.Errorf("the journal of the course being deleted holds what the call said:\n%s", journal)
	}
	for {
		event, ok := next(t, w)
		if !ok {
			break
		}
		switch event.(type) {
		case Entry, Delta:
			t.Errorf("the watcher was given %#v after the deletion began", event)
		}
	}
}

func TestACourseThatIsNotThereIsNotDeleted(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{})
	var container removed
	for _, id := range []string{"2026-12-08-153012-aaaa", ".."} {
		if err := tu.Delete(id, container.remove); !errors.Is(err, course.ErrNotFound) {
			t.Errorf("Delete(%q) returned %v", id, err)
		}
	}
	tu.mu.Lock()
	defer tu.mu.Unlock()
	if len(tu.rooms) != 0 {
		t.Errorf("the tutor keeps %d rooms for no course", len(tu.rooms))
	}
}

func TestACallStartsAgainAfterAnotherCourseIsDeleted(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	kept, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, kept.ID, 2)
	gone, err := tu.Create("Rust")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, gone.ID, 2)
	var container removed
	if err := tu.Delete(gone.ID, container.remove); err != nil {
		t.Fatal(err)
	}
	if _, err := tu.Send(kept.ID, "Ещё"); err != nil {
		t.Fatalf("Send to the other course returned %v", err)
	}
	waitEnded(t, tu, kept.ID, 6)
}

// until is what the watcher is given up to the first event that last accepts, that one included.
func until(t *testing.T, w *Watch, last func(Event) bool) []Event {
	t.Helper()
	var given []Event
	for {
		event, ok := next(t, w)
		if !ok {
			t.Fatalf("the watcher was let go after %#v", given)
		}
		given = append(given, event)
		if last(event) {
			return given
		}
	}
}

// isEntry says whether the event is an entry of the type.
func isEntry(typ string) func(Event) bool {
	return func(event Event) bool {
		entry, ok := event.(Entry)
		return ok && entry.Type == typ
	}
}

// writing is a provider that is in the middle of its second message, its tokens reported, when it holds.
func writing() *fake.Provider {
	return &fake.Provider{Hold: make(chan struct{}), Events: []provider.Event{
		provider.Started{Model: "fake-model", Version: "1.0.0"},
		provider.Message{Text: "Привет"},
		provider.Usage{Input: 10, Output: 5},
		provider.Delta{Text: "Горутина — "},
		provider.Delta{Text: "это"},
	}}
}

// isSaid says whether the event tells the last of the words writing gives: as a piece of the message, or
// as the whole of it so far, to a watcher who comes once the call has said them.
func isSaid(event Event) bool {
	switch event := event.(type) {
	case Delta:
		return event.Text == "это"
	case Partial:
		return event.Text == "Горутина — это"
	}
	return false
}

// A deletion that interrupted the tutor and could not remove the container gives the course back with the
// call written to its end: the words the learner saw, and that it was interrupted.
func TestACallInterruptedByADeletionThatFailedIsWrittenToItsEnd(t *testing.T) {
	tu, _, logged := newTutor(t, writing())
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	until(t, w, isSaid)

	container := removed{err: errors.New("docker did not answer")}
	if err := tu.Delete(created.ID, container.remove); !errors.Is(err, container.err) {
		t.Fatalf("Delete returned %v, want the container's failure", err)
	}
	given := until(t, w, isEntry(TypeCallEnded))
	if len(given) < 2 || !isEntry(TypeCallMessage)(given[len(given)-2]) {
		t.Fatalf("the watcher was given %#v, want the words said and the end of the call", given)
	}
	var said CallMessage
	if err := json.Unmarshal(given[len(given)-2].(Entry).Data, &said); err != nil || said != (CallMessage{Call: 2, Text: "Горутина — это"}) {
		t.Errorf("the words written are %+v, %v", said, err)
	}
	end := ended(t, given[len(given)-1].(Entry))
	if end.Call != 2 || end.Outcome != OutcomeInterrupted || end.Model != "fake-model" || end.Version != "1.0.0" ||
		end.Usage == nil || end.Usage.Output != 5 || !strings.Contains(end.Detail, "docker did not answer") {
		t.Errorf("the call ended as %+v", end)
	}
	if !strings.Contains(logged.String(), "docker did not answer") {
		t.Errorf("the log says %q", logged)
	}
	// The course goes on: the next call is given the words as the tutor's.
	entry, err := tu.Send(created.ID, "Ещё")
	if err != nil {
		t.Fatal(err)
	}
	until(t, w, isSaid)
	turns := tu.provider.(*fake.Provider).Requests()[1].Turns
	if len(turns) < 2 || !strings.Contains(turns[len(turns)-2].Text, "Горутина — это") {
		t.Errorf("the call after it is given %+v", turns)
	}
	// Deleted at last, with its call: nothing of either is written.
	container.err = nil
	if err := tu.Delete(created.ID, container.remove); err != nil {
		t.Fatal(err)
	}
	for _, event := range until(t, w, func(event Event) bool { return event == (Deleted{}) }) {
		if e, ok := event.(Entry); ok && e.Seq > entry.Seq+1 {
			t.Errorf("an entry was written after the second deletion began: %+v", e)
		}
	}
}

// A call that had said nothing since its last message has no words to write; a course whose tutor was
// not answering is given back with nothing written.
func TestADeletionThatFailedWritesNoWordsThatWereNotSaid(t *testing.T) {
	hold := make(chan struct{})
	defer close(hold)
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer, Hold: hold})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	until(t, w, isEntry(TypeCallMessage))
	container := removed{err: errors.New("docker did not answer")}
	for range 2 {
		if err := tu.Delete(created.ID, container.remove); !errors.Is(err, container.err) {
			t.Fatalf("Delete returned %v, want the container's failure", err)
		}
	}
	journal := entries(t, tu, created.ID)
	if strings.Count(journal, TypeCallMessage) != 1 || strings.Count(journal, TypeCallEnded) != 1 || !strings.Contains(journal, string(OutcomeInterrupted)) {
		t.Errorf("the journal is\n%s\nwant the message and one end of the call", journal)
	}
}

// Of two deletions of a course at once, the one that fails first does not give the course back while the
// other goes on: it would be written to while it is erased.
func TestADeletionThatFailedDoesNotGiveBackACourseAnotherIsDeleting(t *testing.T) {
	tu, _, _ := newTutor(t, writing())
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	until(t, w, isSaid)
	before := entries(t, tu, created.ID)

	failure := errors.New("docker did not answer")
	err = tu.Delete(created.ID, func() error {
		if err := tu.Delete(created.ID, func() error { return failure }); !errors.Is(err, failure) {
			t.Errorf("the other deletion returned %v, want the container's failure", err)
		}
		if _, err := tu.Send(created.ID, "Ещё"); !errors.Is(err, course.ErrNotFound) {
			t.Errorf("Send during the deletion returned %v", err)
		}
		if got := entries(t, tu, created.ID); got != before {
			t.Errorf("the journal changed during the deletion:\n%s\nwant\n%s", got, before)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if tu.Store().Has(created.ID) {
		t.Error("the course is still there")
	}
}

// Both of them failed: the last gives the course back, and the call is written to its end once.
func TestTheLastOfTwoDeletionsThatFailedGivesTheCourseBack(t *testing.T) {
	tu, _, _ := newTutor(t, writing())
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	until(t, w, isSaid)
	failure := errors.New("docker did not answer")
	if err := tu.Delete(created.ID, func() error {
		return tu.Delete(created.ID, func() error { return failure })
	}); !errors.Is(err, failure) {
		t.Fatalf("Delete returned %v, want the container's failure", err)
	}
	if n := strings.Count(entries(t, tu, created.ID), TypeCallEnded); n != 1 {
		t.Errorf("the call is written to its end %d times, want once", n)
	}
	if _, err := tu.Send(created.ID, "Ещё"); err != nil {
		t.Errorf("Send after the deletions returned %v", err)
	}
}

// A journal that cannot be written to does not keep the course from being given back: the failure is on
// the log, and the watchers are told that no call runs.
func TestTheEndOfAnInterruptedCallThatIsNotWrittenIsSaid(t *testing.T) {
	tu, _, logged := newTutor(t, writing())
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	w, err := tu.Watch(created.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	until(t, w, isSaid)
	failure := errors.New("docker did not answer")
	if err := tu.Delete(created.ID, func() error {
		if err := os.Remove(course.JournalPath(tu.Store().Folder(created.ID))); err != nil {
			t.Fatal(err)
		}
		return failure
	}); !errors.Is(err, failure) {
		t.Fatalf("Delete returned %v, want the container's failure", err)
	}
	if !strings.Contains(logged.String(), "is not in its journal") {
		t.Errorf("the log says %q", logged)
	}
	calls := 0
	until(t, w, func(event Event) bool {
		if event == (Call{}) {
			calls++
		}
		return calls == 2
	})
}

// A course of which an erasure took a part is not given back by a deletion after it whose container
// stayed: it is refused until a deletion goes to its end.
func TestACourseHalfErasedIsNotGivenBack(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root erases a folder that is not to be written to")
	}
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	waitEnded(t, tu, created.ID, 2)
	// The erasure cannot take what lies in a folder that is not to be written to.
	stays := filepath.Join(course.WorkspacePath(tu.Store().Folder(created.ID)), "stays")
	if err := os.MkdirAll(filepath.Join(stays, "file"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(stays, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(stays, 0o700) })
	var container removed
	if err := tu.Delete(created.ID, container.remove); err == nil {
		t.Skip("the system erased a folder that is not to be written to")
	}
	container.err = errors.New("docker did not answer")
	if err := tu.Delete(created.ID, container.remove); !errors.Is(err, container.err) {
		t.Fatalf("the second deletion returned %v, want the container's failure", err)
	}
	if _, err := tu.Send(created.ID, "Ещё"); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Send to a course half erased returned %v", err)
	}
	if err := os.Chmod(stays, 0o700); err != nil {
		t.Fatal(err)
	}
	container.err = nil
	if err := tu.Delete(created.ID, container.remove); err != nil {
		t.Errorf("the third deletion returned %v", err)
	}
}

// finishing is a provider whose call has come to its own end, err, once the deletion of its course has begun.
type finishing struct {
	began, end chan struct{}
	err        error
}

func (finishing) Name() string { return "finishing" }

func (d finishing) Call(_ context.Context, _ provider.Request, emit func(provider.Event)) error {
	emit(provider.Message{Text: "Привет"})
	close(d.began)
	<-d.end
	return d.err
}

// A call that had said all it had to when the deletion began is written as answered: the answer is whole.
func TestACallThatEndedByItselfDuringADeletionThatFailedIsAnswered(t *testing.T) {
	d := finishing{began: make(chan struct{}), end: make(chan struct{})}
	tu, _, _ := newTutor(t, d)
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	<-d.began
	r := tu.room(created.ID)
	go func() {
		// The deletion has begun, and waits for the call.
		for begun := false; !begun; time.Sleep(time.Millisecond) {
			r.mu.Lock()
			begun = r.deleted
			r.mu.Unlock()
		}
		close(d.end)
	}()
	container := removed{err: errors.New("docker did not answer")}
	if err := tu.Delete(created.ID, container.remove); !errors.Is(err, container.err) {
		t.Fatalf("Delete returned %v, want the container's failure", err)
	}
	if end := waitEnded(t, tu, created.ID, 2); end.Outcome != OutcomeAnswered || end.Detail != "" {
		t.Errorf("the call ended as %+v, want answered", end)
	}
}
