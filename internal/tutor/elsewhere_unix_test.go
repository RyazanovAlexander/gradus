//go:build unix

// A course another gradus over the same folder has taken. On Windows gradus has no lock of a folder.

package tutor

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// beside is another gradus over the folder of courses of tu, and a course made there by tu's.
func beside(t *testing.T, tu *Tutor) (*Tutor, string) {
	t.Helper()
	created, err := tu.Store().Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	other := New(t.Context(), course.NewStore(tu.Store().Dir()), &fake.Provider{Events: answer}, kittest.Registry(t))
	t.Cleanup(func() {
		if err := other.Wait(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return other, created.ID
}

func TestACourseAnotherGradusHasIsOnlyRead(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{})
	other, id := beside(t, tu)
	w, err := other.Watch(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	_, sent := other.Send(id, "Привет")
	_, asked := other.Ask(id)
	for what, err := range map[string]error{"Send": sent, "Ask": asked, "Take": other.Take(id)} {
		if !errors.Is(err, course.ErrElsewhere) {
			t.Errorf("%s = %v, want ErrElsewhere", what, err)
		}
	}
	// Its container is the other gradus's, which this one does not know of.
	err = other.Delete(id, func() error { t.Error("the container was removed"); return nil })
	if !errors.Is(err, course.ErrElsewhere) {
		t.Errorf("Delete = %v, want ErrElsewhere", err)
	}
	if got, err := tu.Store().Entries(id); err != nil || len(got) != 1 {
		t.Errorf("the journal holds %d entries, %v; want the one", len(got), err)
	}

	// Refused, it deletes the course once that gradus has stopped.
	tu.Store().Close()
	if err := other.Delete(id, func() error { return nil }); err != nil {
		t.Error(err)
	}
}

func TestAWatcherIsGivenWhatAnotherGradusWrote(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{})
	other, id := beside(t, tu)
	w, err := other.Watch(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	w.Backlog = nil

	// The other gradus wrote a message, and was killed during the call on it.
	for _, e := range []struct {
		by   journal.Author
		typ  string
		data any
	}{
		{journal.Learner, course.TypeMessage, course.Message{Text: "Там"}},
		{journal.Gradus, TypeCallStarted, CallStarted{Cause: 2, Provider: "fake"}},
	} {
		if _, err := tu.Store().Append(id, e.by, e.typ, e.data); err != nil {
			t.Fatal(err)
		}
	}
	tu.Store().Close()

	if _, err := other.Send(id, "Здесь"); err != nil {
		t.Fatal(err)
	}
	var seqs []int64
	calls := 0
	for _, event := range untilEnded(t, w, 5) {
		switch e := event.(type) {
		case Entry:
			seqs = append(seqs, e.Seq)
		case Call:
			calls++
			if e.Call != 0 || len(seqs) != 2 {
				t.Errorf("the call %d is said after %v", e.Call, seqs)
			}
		}
	}
	for i, seq := range seqs {
		if seq != int64(i)+2 {
			t.Fatalf("the watcher was given the entries %v, want each from 2 on, once", seqs)
		}
	}
	if len(seqs) < 5 || calls != 1 {
		t.Errorf("the watcher was given the entries %v, and %d times that no call runs", seqs, calls)
	}
}

// With no gradus beside, the first action after a start tells the pages nothing twice.
func TestACourseTakenWithNothingNewSaysNothing(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{})
	other, id := beside(t, tu)
	tu.Store().Close()
	w, err := other.Watch(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := other.Take(id); err != nil {
		t.Fatal(err)
	}
	select {
	case event := <-w.Events:
		t.Errorf("the watcher was given %+v", event)
	default:
	}
}

// told keeps the kits the containers are told.
type told struct {
	courseContainers
	kits []string
}

func (c *told) Rekit(id, kit string) { c.kits = append(c.kits, id+" "+kit) }

// The learner may have confirmed a goal in the other gradus: the containers are told the kit it names.
func TestTheContainersAreToldTheKitOfACourseTaken(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{})
	other, id := beside(t, tu)
	containers := &told{}
	other.Execute(containers, "")
	goal := json.RawMessage(`{"subject":"S","why":"W","term":"T","finish":["F"],"kit":"` + kittest.ID + `"}`)
	for _, e := range []struct {
		by   journal.Author
		typ  string
		data any
	}{
		{journal.Gradus, TypeCallStarted, CallStarted{Cause: 1, Provider: "fake"}},
		{journal.Model, widget.TypeTool, widget.ToolCall{Call: 2, Name: widget.Goal, Input: goal}},
		{journal.Gradus, widget.TypeResult, widget.Result{Call: 2, Tool: 3, Text: "shown"}},
		{journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: 3}},
	} {
		if _, err := tu.Store().Append(id, e.by, e.typ, e.data); err != nil {
			t.Fatal(err)
		}
	}
	tu.Store().Close()
	for range 2 {
		if err := other.Take(id); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{id + " " + kittest.ID}; !slices.Equal(containers.kits, want) {
		t.Errorf("the containers were told %q, want %q, once", containers.kits, want)
	}
}

func TestAWatcherOfAJournalThatNoLongerReadsIsLetGo(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{})
	other, id := beside(t, tu)
	tu.Store().Close()
	w, err := other.Watch(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := os.WriteFile(course.JournalPath(other.Store().Folder(id)), []byte("no entry\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := other.Take(id); err != nil {
		t.Errorf("Take = %v: what reads the journal next says why", err)
	}
	if event, ok := <-w.Events; ok {
		t.Errorf("the watcher was given %+v", event)
	}
}

func TestACourseThatIsNotThereIsNotTaken(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: []provider.Event{}})
	if err := tu.Take("2026-12-08-153012-k7f2"); !errors.Is(err, course.ErrNotFound) {
		t.Errorf("Take = %v, want ErrNotFound", err)
	}
}
