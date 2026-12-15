package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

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
