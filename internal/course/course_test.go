package course

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// newStore is a store in a folder of courses that does not exist yet, inside the test's own.
func newStore(t *testing.T) *Store {
	t.Helper()
	return NewStore(filepath.Join(t.TempDir(), "gradus", "courses"))
}

func TestARequestCreatesACourseWithItsJournal(t *testing.T) {
	s := newStore(t)
	s.now = func() time.Time { return time.Date(2026, 12, 8, 15, 30, 12, 0, time.Local) }
	s.tail = func() string { return "k7f2" }

	course, err := s.Create("  Конкурентность в Go с нуля  \n")
	if err != nil {
		t.Fatal(err)
	}
	if course.ID != "2026-12-08-153012-k7f2" || course.Name != "Конкурентность в Go с нуля" || course.Created.IsZero() {
		t.Fatalf("Create returned %+v", course)
	}

	folder := filepath.Join(s.Dir(), course.ID)
	if s.Folder(course.ID) != folder || JournalPath(folder) != filepath.Join(folder, "state", "journal.jsonl") {
		t.Errorf("Folder = %s, JournalPath = %s, want the course's folder and its journal", s.Folder(course.ID), JournalPath(folder))
	}
	entries, err := journal.Read(filepath.Join(folder, "state", "journal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("the journal has %d entries, want 1", len(entries))
	}
	entry := entries[0]
	var created Created
	if err := json.Unmarshal(entry.Data, &created); err != nil {
		t.Fatal(err)
	}
	if entry.Seq != 1 || entry.By != journal.Learner || entry.Type != TypeCreated || created.Request != course.Name {
		t.Errorf("the first entry is %+v", entry)
	}
	if _, err := os.Stat(filepath.Join(folder, "workspace")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("a course with no task has a workspace/")
	}
	for _, dir := range []string{s.Dir(), folder, filepath.Join(folder, "state")} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode&^journal.DirMode != 0 {
			t.Errorf("%s has the mode %v, want no more than %v", dir, mode, journal.DirMode)
		}
	}
}

func TestACourseIsReadBackFromItsJournal(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Go с нуля")
	if err != nil {
		t.Fatal(err)
	}
	course, err := NewStore(s.Dir()).Get(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if course.ID != created.ID || course.Name != "Go с нуля" || !course.Created.Equal(created.Created) {
		t.Fatalf("Get returned %+v, want %+v", course, created)
	}
}

func TestTheIDIsTheTimeAndARandomTail(t *testing.T) {
	s := newStore(t)
	course, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if !idPattern.MatchString(course.ID) {
		t.Fatalf("the id %q is not of the shape of an id", course.ID)
	}
	// The folder is made a moment before the journal's first entry, which is when the course was created.
	made, err := time.ParseInLocation(idLayout, course.ID[:len(idLayout)], time.Local)
	if err != nil {
		t.Fatal(err)
	}
	if lag := course.Created.Sub(made); lag < 0 || lag >= 2*time.Second {
		t.Errorf("the id %q is not the time of %v", course.ID, course.Created)
	}
}

func TestAFolderThatIsThereIsNeverTaken(t *testing.T) {
	s := newStore(t)
	s.now = func() time.Time { return time.Date(2026, 12, 8, 15, 30, 12, 0, time.Local) }
	tails := []string{"aaaa", "aaaa", "bbbb"}
	s.tail = func() string {
		tail := tails[0]
		tails = tails[1:]
		return tail
	}
	first, err := s.Create("first")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Create("second")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != "2026-12-08-153012-aaaa" || second.ID != "2026-12-08-153012-bbbb" {
		t.Fatalf("the ids are %q and %q", first.ID, second.ID)
	}
	if course, err := s.Get(first.ID); err != nil || course.Name != "first" {
		t.Fatalf("the first course is %+v, %v", course, err)
	}
}

func TestCreateGivesUpAfterAFewTails(t *testing.T) {
	s := newStore(t)
	s.now = func() time.Time { return time.Date(2026, 12, 8, 15, 30, 12, 0, time.Local) }
	s.tail = func() string { return "aaaa" }
	if _, err := s.Create("first"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create("second"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("Create returned %v, want that the folder exists", err)
	}
	if course, err := s.Get("2026-12-08-153012-aaaa"); err != nil || course.Name != "first" {
		t.Fatalf("the course that was there is %+v, %v", course, err)
	}
}

func TestARequestThatIsNoneIsRefused(t *testing.T) {
	s := newStore(t)
	for request, want := range map[string]error{
		"":                                  ErrNoRequest,
		" \n\t ":                            ErrNoRequest,
		strings.Repeat("я", MaxRequest/2+1): ErrLongRequest,
	} {
		if _, err := s.Create(request); !errors.Is(err, want) {
			t.Errorf("Create(%.20q…) returned %v, want %v", request, err, want)
		}
	}
	if _, err := os.Stat(s.Dir()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("a refused request made the folder of courses")
	}
	if _, err := s.Create(strings.Repeat("я", MaxRequest/2)); err != nil {
		t.Fatalf("a request of MaxRequest bytes was refused: %v", err)
	}
}

func TestAnIDThatNamesNoCourseIsNotFound(t *testing.T) {
	s := newStore(t)
	course, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	// A journal outside the folder of courses, which a path could reach.
	outside := filepath.Join(filepath.Dir(s.Dir()), "state")
	if err := os.MkdirAll(outside, journal.DirMode); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"",
		"..",
		"../courses/" + course.ID,
		course.ID + "/",
		strings.ToUpper(course.ID),
		"2026-12-08-153012-zzzz",
		"2026-12-08-153012-aaaa",
	} {
		if _, err := s.Get(id); !errors.Is(err, ErrNotFound) {
			t.Errorf("Get(%q) returned %v, want ErrNotFound", id, err)
		}
	}
}

func TestAFolderWithoutACourseCreatedIsNoCourse(t *testing.T) {
	s := newStore(t)
	cases := map[string]string{
		"2026-12-08-153012-aaaa": "",
		"2026-12-08-153012-bbbb": `{"seq":1,"at":"2026-12-08T15:30:12+03:00","by":"learner","type":"message","data":{}}` + "\n",
		"2026-12-08-153012-cccc": `{"seq":1,"at":"2026-12-08T15:30:12+03:00","by":"learner","type":"course.created","data":{"request":1}}` + "\n",
		"2026-12-08-153012-dddd": "{\n",
	}
	for id, content := range cases {
		state := filepath.Join(s.Dir(), id, "state")
		if err := os.MkdirAll(state, journal.DirMode); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(state, "journal.jsonl"), []byte(content), journal.FileMode); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Get(id); err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("Get(%q) returned %v, want that its journal is wrong", id, err)
		}
	}
}

func TestNoCourseIsMadeWhereTheFolderOfCoursesIsAFile(t *testing.T) {
	s := newStore(t)
	if err := os.MkdirAll(filepath.Dir(s.Dir()), journal.DirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Dir(), nil, journal.FileMode); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create("Go"); err == nil {
		t.Fatal("Create made a course in a file")
	}
}

func TestAFailedStartIsTakenAway(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "course")
	if err := os.Mkdir(folder, journal.DirMode); err != nil {
		t.Fatal(err)
	}
	// state/ is a file already: start fails before the journal.
	if err := os.WriteFile(filepath.Join(folder, "state"), nil, journal.FileMode); err != nil {
		t.Fatal(err)
	}
	if _, _, err := start(folder, "Go"); err == nil {
		t.Fatal("start made a journal where state/ is a file")
	}
	// The journal is there already: start does not write into it.
	folder = filepath.Join(t.TempDir(), "course")
	if err := os.MkdirAll(filepath.Join(folder, "state"), journal.DirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "state", "journal.jsonl"), nil, journal.FileMode); err != nil {
		t.Fatal(err)
	}
	if _, _, err := start(folder, "Go"); err == nil {
		t.Fatal("start went on over a state/ that was there")
	}
}

func TestOnlyAJournalWithNothingInItIsTakenAwayWithItsFolder(t *testing.T) {
	dir := t.TempDir()
	written := filepath.Join(dir, "written.jsonl")
	if err := os.WriteFile(written, []byte(`{"seq":1`), journal.FileMode); err != nil {
		t.Fatal(err)
	}
	nothing := filepath.Join(dir, "nothing.jsonl")
	if err := os.WriteFile(nothing, nil, journal.FileMode); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{
		filepath.Join(dir, "none.jsonl"): true,
		nothing:                          true,
		written:                          false,
		filepath.Join(written, "x"):      false,
	} {
		if got := empty(path); got != want {
			t.Errorf("empty(%s) is %v, want %v", filepath.Base(path), got, want)
		}
	}
}

func TestAMessageIsTrimmedAndBounded(t *testing.T) {
	if text, err := CheckMessage("  Что такое канал?\n"); err != nil || text != "Что такое канал?" {
		t.Errorf("CheckMessage returned %q, %v", text, err)
	}
	for text, want := range map[string]error{
		"":                                  ErrNoMessage,
		" \n\t ":                            ErrNoMessage,
		strings.Repeat("я", MaxMessage/2+1): ErrLongMessage,
	} {
		if _, err := CheckMessage(text); !errors.Is(err, want) {
			t.Errorf("CheckMessage(%.20q…) returned %v, want %v", text, err, want)
		}
	}
	if _, err := CheckMessage(strings.Repeat("я", MaxMessage/2)); err != nil {
		t.Errorf("a message of MaxMessage bytes was refused: %v", err)
	}
}

func TestEntriesAreAppendedAfterTheCourseCreated(t *testing.T) {
	s := newStore(t)
	course, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	entry, err := s.Append(course.ID, journal.Learner, TypeMessage, Message{Text: "Привет"})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Seq != 2 || entry.By != journal.Learner || entry.Type != TypeMessage {
		t.Errorf("Append returned %+v", entry)
	}
	entries, err := s.Entries(course.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[1].Seq != 2 || string(entries[1].Data) != `{"text":"Привет"}` {
		t.Errorf("the entries are %+v", entries)
	}
}

func TestAJournalIsOpenedByTheFirstAppendOfAProcess(t *testing.T) {
	s := newStore(t)
	course, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Append(course.ID, journal.Learner, TypeMessage, Message{Text: "раз"}); err != nil {
		t.Fatal(err)
	}
	// Another start of gradus over the same folder of courses.
	s.Close()
	again := NewStore(s.Dir())
	entry, err := again.Append(course.ID, journal.Learner, TypeMessage, Message{Text: "два"})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Seq != 3 {
		t.Errorf("the entry after two is numbered %d", entry.Seq)
	}
}

func TestAJournalIsOpenedAgainAfterAFailedAppend(t *testing.T) {
	s := newStore(t)
	course, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.Dir(), course.ID, "state", "journal.jsonl")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Append(course.ID, journal.Learner, TypeMessage, Message{Text: "в пустоту"}); err == nil {
		t.Fatal("Append wrote to a journal that is gone")
	}
	// What is in the file now is what the next append goes on after: three entries, not the one
	// the store knew of.
	j, err := journal.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"раз", "два", "три"} {
		if _, err := j.Append(journal.Learner, TypeMessage, Message{Text: text}); err != nil {
			t.Fatal(err)
		}
	}
	entry, err := s.Append(course.ID, journal.Learner, TypeMessage, Message{Text: "четыре"})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Seq != 4 {
		t.Errorf("the entry after three is numbered %d: the journal was not opened again", entry.Seq)
	}
}

func TestAppendAndEntriesFindNoCourseThatIsNotThere(t *testing.T) {
	s := newStore(t)
	for _, id := range []string{"..", "2026-12-08-153012-aaaa"} {
		if _, err := s.Append(id, journal.Learner, TypeMessage, Message{Text: "Go"}); !errors.Is(err, ErrNotFound) {
			t.Errorf("Append(%q) returned %v, want ErrNotFound", id, err)
		}
		if _, err := s.Entries(id); !errors.Is(err, ErrNotFound) {
			t.Errorf("Entries(%q) returned %v, want ErrNotFound", id, err)
		}
	}
	state := filepath.Join(s.Dir(), "2026-12-08-153012-bbbb", "state")
	if err := os.MkdirAll(state, journal.DirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, "journal.jsonl"), []byte("{\n"), journal.FileMode); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Append("2026-12-08-153012-bbbb", journal.Learner, TypeMessage, Message{Text: "Go"}); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("Append to a journal that cannot be read returned %v", err)
	}
}

func TestAReadNeverSeesAnEntryHalfWritten(t *testing.T) {
	s := newStore(t)
	course, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("я", MaxMessage/2)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 50 {
			if _, err := s.Append(course.ID, journal.Learner, TypeMessage, Message{Text: long}); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	for {
		select {
		case <-done:
			return
		default:
		}
		if _, err := s.Get(course.ID); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNothingIsKeptForAnIDThatNamesNoCourse(t *testing.T) {
	s := newStore(t)
	for _, id := range []string{"2026-12-08-153012-aaaa", "2026-12-08-153012-bbbb", "..", ""} {
		_, _ = s.Get(id)
		_, _ = s.Entries(id)
		_, _ = s.Append(id, journal.Learner, TypeMessage, Message{Text: "Go"})
		if s.Has(id) {
			t.Errorf("Has(%q) is true", id)
		}
	}
	if len(s.courses) != 0 {
		t.Errorf("the store keeps %d courses that are not there", len(s.courses))
	}
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Has(created.ID) {
		t.Error("the course created is not there")
	}
}

// call appends a call of the tool with its input and its result to the course's journal, as a call
// of the model does, and returns the call's seq.
func call(t *testing.T, s *Store, id, name, input string) int64 {
	t.Helper()
	entry, err := s.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: name, Input: json.RawMessage(input)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: entry.Seq, Text: "done"}); err != nil {
		t.Fatal(err)
	}
	return entry.Seq
}

func TestThereAreNoCoursesBeforeTheFirst(t *testing.T) {
	s := newStore(t)
	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("List = %#v, want an empty list", got)
	}
	if _, err := os.Stat(s.Dir()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("List made the folder of courses: %v", err)
	}
}

func TestAListedCourseIsAsItsJournalSays(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Профилирование")
	if err != nil {
		t.Fatal(err)
	}
	call(t, s, created.ID, widget.Goal, `{"subject":"Профилирование кода на Go","why":"w","term":"t","finish":["f"]}`)
	call(t, s, created.ID, route.Name, `{"reason":"r","add":[{"node":"a","title":"pprof"}]}`)
	entries, err := s.Entries(created.ID)
	if err != nil {
		t.Fatal(err)
	}

	got, err := NewStore(s.Dir()).List()
	if err != nil {
		t.Fatal(err)
	}
	want := Listed{
		Course:  Course{ID: created.ID, Name: "Профилирование кода на Go", Created: created.Created},
		Changed: entries[len(entries)-1].At,
		Routed:  true,
	}
	if len(got) != 1 || got[0].ID != want.ID || got[0].Name != want.Name || !got[0].Created.Equal(want.Created) ||
		!got[0].Changed.Equal(want.Changed) || !got[0].Routed || got[0].Broken || got[0].Begun || got[0].Current != "" {
		t.Errorf("List = %+v, want %+v", got, want)
	}
}

func TestAListedCourseSaysItsCurrentNode(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Профилирование")
	if err != nil {
		t.Fatal(err)
	}
	call(t, s, created.ID, route.Name, `{"reason":"r","add":[{"node":"a","title":"pprof"},{"node":"b","title":"trace"}]}`)
	call(t, s, created.ID, lesson.Name, `{"node":"a","title":"t","dir":"01","theory":"т","task":"з"}`)
	listedAs := func(current string, begun bool) {
		t.Helper()
		got, err := NewStore(s.Dir()).List()
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Current != current || got[0].Begun != begun {
			t.Errorf("List = %+v, want the current node %q, begun %v", got, current, begun)
		}
	}
	listedAs("pprof", true)
	// A change of the route that removes the open lesson's node closes the lesson.
	call(t, s, created.ID, route.Name, `{"reason":"r","remove":["a"]}`)
	listedAs("", true)
}

// write puts a journal with the lines into the course's folder of the id, as gradus writes one.
func write(t *testing.T, s *Store, id string, lines ...string) {
	t.Helper()
	state := filepath.Join(s.Dir(), id, "state")
	if err := os.MkdirAll(state, journal.DirMode); err != nil {
		t.Fatal(err)
	}
	content := strings.Join(lines, "\n")
	if content != "" {
		content += "\n"
	}
	if err := os.WriteFile(filepath.Join(state, "journal.jsonl"), []byte(content), journal.FileMode); err != nil {
		t.Fatal(err)
	}
}

// createdLine and sentLine are lines of a journal: the course created with the request, and a message.
func createdLine(at, request string) string {
	return `{"seq":1,"at":"` + at + `","by":"learner","type":"course.created","data":{"request":"` + request + `"}}`
}

func sentLine(at string) string {
	return `{"seq":2,"at":"` + at + `","by":"learner","type":"message.sent","data":{"text":"Ещё"}}`
}

func TestTheCoursesAreListedTheOneChangedLastFirst(t *testing.T) {
	s := newStore(t)
	write(t, s, "2026-12-08-100000-aaaa", createdLine("2026-12-08T10:00:00Z", "A"), sentLine("2026-12-08T12:00:00Z"))
	// Changed at the same time: the one created later first.
	write(t, s, "2026-12-08-110000-bbbb", createdLine("2026-12-08T11:00:00Z", "B"))
	write(t, s, "2026-12-08-090000-cccc", createdLine("2026-12-08T09:00:00Z", "C"), sentLine("2026-12-08T11:00:00Z"))
	// Created and changed at the same time: by their ids, the later first.
	write(t, s, "2026-12-08-080000-dddd", createdLine("2026-12-08T08:00:00Z", "D"))
	write(t, s, "2026-12-08-080000-eeee", createdLine("2026-12-08T08:00:00Z", "E"))
	// A course Create is still making: its journal has no entry yet.
	write(t, s, "2026-12-08-130000-ffff")

	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, each := range got {
		names = append(names, each.Name)
		if each.Broken || each.Routed {
			t.Errorf("listed %+v, want a course read whole, with no route", each)
		}
	}
	if strings.Join(names, " ") != "A B C E D" {
		t.Errorf("List = %v, want A B C E D", names)
	}
	if !got[0].Created.Equal(time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)) ||
		!got[0].Changed.Equal(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("the first listed is %+v, want created at 10:00 and changed at 12:00", got[0])
	}
}

func TestACourseThatCannotBeLookedAtIsListedBroken(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root looks into a folder whatever its mode")
	}
	s := newStore(t)
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(s.Dir(), created.ID, "state")
	if err := os.Chmod(state, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(state, journal.DirMode) })

	got, err := NewStore(s.Dir()).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != created.ID || !got[0].Broken {
		t.Errorf("List = %+v, want the course, broken", got)
	}
}

func TestOnlyTheFoldersOfCoursesAreListed(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"notes", "2026-12-08-153012-ab", filepath.Join("2026-12-08-153012-eeee", "state")} {
		if err := os.MkdirAll(filepath.Join(s.Dir(), dir), journal.DirMode); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.Dir(), "2026-12-08-153012-ffff"), nil, journal.FileMode); err != nil {
		t.Fatal(err)
	}
	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != created.ID {
		t.Errorf("List = %+v, want the one course", got)
	}
}

func TestACourseWhoseJournalCannotBeReadIsListedLast(t *testing.T) {
	s := newStore(t)
	s.now = func() time.Time { return time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local) }
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"2026-12-08-153012-bbbb": `{"seq":1,"at":"2026-12-08T15:30:12+03:00","by":"learner","type":"message","data":{}}` + "\n",
		"2026-12-08-153012-dddd": "{\n",
		"2026-12-08-153012-eeee": `{"seq":1,"at":"2026-12-08T15:30:12+03:00","by":"learner","type":"course.created","data":{"request":"Go"}}` + "\n" +
			`{"seq":2,"at":"2026-12-08T15:30:13+03:00","by":"model","type":"call.tool","data":1}` + "\n",
	}
	for id, content := range cases {
		state := filepath.Join(s.Dir(), id, "state")
		if err := os.MkdirAll(state, journal.DirMode); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(state, "journal.jsonl"), []byte(content), journal.FileMode); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got[0].ID != created.ID || got[0].Broken {
		t.Fatalf("List = %+v, want the course that can be read first, though it is older", got)
	}
	want := time.Date(2026, 12, 8, 15, 30, 12, 0, time.Local)
	for _, each := range got[1:] {
		if _, bad := cases[each.ID]; !bad || !each.Broken || each.Name != each.ID || each.Routed ||
			!each.Created.Equal(want) || !each.Changed.Equal(want) {
			t.Errorf("listed %+v, want a course by its id, broken, created and changed when its id says", each)
		}
	}
}

func TestTheCoursesCannotBeListedWhereTheirFolderIsAFile(t *testing.T) {
	s := newStore(t)
	if err := os.MkdirAll(filepath.Dir(s.Dir()), journal.DirMode); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Dir(), nil, journal.FileMode); err != nil {
		t.Fatal(err)
	}
	if got, err := s.List(); err == nil {
		t.Errorf("List = %+v, want an error", got)
	}
}

func TestACourseWhoseJournalWasCutOffOpensAndGoesOn(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	path := JournalPath(s.Folder(created.ID))
	// gradus stopped while it wrote the learner's message.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(`{"seq":2,"at":"2026-12-08T15:30:13`); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	// gradus started again.
	s.Close()
	s = NewStore(s.Dir())
	var logged []string
	s.logf = func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) }
	if got, err := s.Get(created.ID); err != nil || got.Name != "Go" {
		t.Fatalf("Get = %+v, %v: want the course", got, err)
	}
	listed, err := s.List()
	if err != nil || len(listed) != 1 || listed[0].Broken {
		t.Fatalf("List = %+v, %v: want the course, not broken", listed, err)
	}
	if len(logged) != 0 {
		t.Errorf("reading the course logged %q", logged)
	}

	for _, text := range []string{"Привет", "Ещё"} {
		if _, err := s.Append(created.ID, journal.Learner, TypeMessage, Message{Text: text}); err != nil {
			t.Fatal(err)
		}
	}
	want := "gradus: the journal of the course " + created.ID + ": line 2 was cut off; entry 2 sets it aside, and it stays in the file"
	if len(logged) != 1 || logged[0] != want {
		t.Errorf("gradus logged %q, want once %q", logged, want)
	}
	entries, err := s.Entries(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 || entries[1].Type != journal.TypeSetAside || entries[1].By != journal.Gradus ||
		entries[2].Type != TypeMessage || entries[3].Seq != 4 {
		t.Fatalf("the journal reads %+v", entries)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(after), string(before)) {
		t.Errorf("the line cut off is not in the journal as it was:\n%s", after)
	}
}

// A course says when its finish was confirmed, the finish of the goal confirmed last: a later goal
// confirmed has none until its own (DECISIONS.md, entry 34).
func TestAListedCourseSaysItsFinish(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	finished := func() *time.Time {
		t.Helper()
		got, err := NewStore(s.Dir()).List()
		if err != nil || len(got) != 1 {
			t.Fatalf("List = %+v, %v", got, err)
		}
		return got[0].Finished
	}
	draft := call(t, s, created.ID, widget.Goal, `{"subject":"Go","why":"w","term":"t","finish":["f"]}`)
	if _, err := s.Append(created.ID, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: draft}); err != nil {
		t.Fatal(err)
	}
	call(t, s, created.ID, route.Name, `{"reason":"r","add":[{"node":"a","title":"pprof"}]}`)
	proposal := call(t, s, created.ID, finish.Name, `{"summary":"Готово."}`)
	if got := finished(); got != nil {
		t.Errorf("a proposal not confirmed is listed as the finish at %v", got)
	}
	confirmed, err := s.Append(created.ID, journal.Learner, finish.TypeConfirmed, finish.Confirmed{Tool: proposal})
	if err != nil {
		t.Fatal(err)
	}
	if got := finished(); got == nil || !got.Equal(confirmed.At) {
		t.Errorf("the finish is listed at %v, want %v", got, confirmed.At)
	}
	again := call(t, s, created.ID, widget.Goal, `{"subject":"Go","why":"w2","term":"t","finish":["f"]}`)
	if _, err := s.Append(created.ID, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: again}); err != nil {
		t.Fatal(err)
	}
	if got := finished(); got != nil {
		t.Errorf("a new goal is listed with the earlier finish at %v", got)
	}
}

// A confirmation of the finish that names no proposal is a journal that cannot be read.
func TestACourseWhoseFinishCannotBeReadIsListedBroken(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Append(created.ID, journal.Learner, finish.TypeConfirmed, finish.Confirmed{Tool: 1}); err != nil {
		t.Fatal(err)
	}
	got, err := NewStore(s.Dir()).List()
	if err != nil || len(got) != 1 || !got[0].Broken {
		t.Errorf("List = %+v, %v, want the course broken", got, err)
	}
}

func TestADeletedCourseLeavesNothingOnTheDisk(t *testing.T) {
	s := newStore(t)
	kept, err := s.Create("Профилирование кода на Go")
	if err != nil {
		t.Fatal(err)
	}
	s.tail = func() string { return "zzzz" }
	gone, err := s.Create("Конкурентность в Go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Append(gone.ID, journal.Learner, TypeMessage, Message{Text: "Привет"}); err != nil {
		t.Fatal(err)
	}
	lesson := filepath.Join(WorkspacePath(s.Folder(gone.ID)), "lesson-01")
	if err := os.MkdirAll(lesson, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lesson, "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := s.Delete(gone.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(s.Folder(gone.ID)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the deleted course's folder is still there: %v", err)
	}
	if s.Has(gone.ID) {
		t.Error("the store still has the deleted course")
	}
	if _, err := s.Append(gone.ID, journal.Learner, TypeMessage, Message{Text: "Ещё"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("an append to the deleted course is %v, not ErrNotFound", err)
	}
	if _, err := s.Get(gone.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("the deleted course is read: %v", err)
	}
	listed, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != kept.ID {
		t.Errorf("the list is %+v, want the other course alone", listed)
	}
	if _, err := s.Entries(kept.ID); err != nil {
		t.Errorf("the other course cannot be read: %v", err)
	}
	if err := s.Delete(gone.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("a second deletion is %v, not ErrNotFound", err)
	}
}

func TestADeletionTouchesNothingOutsideTheFolderOfCourses(t *testing.T) {
	s := newStore(t)
	if _, err := s.Create("Конкурентность в Go"); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(filepath.Dir(s.Dir()), "outside")
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", ".", "..", "../outside", "/", "2026-12-08-153012-k7f2/..", "workspace"} {
		if err := s.Delete(id); !errors.Is(err, ErrNotFound) {
			t.Errorf("Delete(%q) is %v, not ErrNotFound", id, err)
		}
	}
	if _, err := os.Stat(outside); err != nil {
		t.Errorf("a folder outside the folder of courses is gone: %v", err)
	}
	if listed, err := s.List(); err != nil || len(listed) != 1 {
		t.Errorf("the list is %+v, %v; want the course", listed, err)
	}
}

func TestAFolderLeftByAFailedDeletionIsErasedAgain(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Конкурентность в Go")
	if err != nil {
		t.Fatal(err)
	}
	// What a deletion that failed half-way may leave: the journal gone, the workspace there.
	if err := os.Remove(JournalPath(s.Folder(created.ID))); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(WorkspacePath(s.Folder(created.ID)), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := s.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(s.Folder(created.ID)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the folder is still there: %v", err)
	}
}

func TestADeletionThatFailsSaysWhy(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root erases a folder whatever its mode")
	}
	s := newStore(t)
	created, err := s.Create("Конкурентность в Go")
	if err != nil {
		t.Fatal(err)
	}
	state := filepath.Dir(JournalPath(s.Folder(created.ID)))
	if err := os.Chmod(state, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(state, 0o700) })

	err = s.Delete(created.ID)
	if err == nil || errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), "erase the course's folder") {
		t.Fatalf("the deletion is %v, want the failure to erase", err)
	}
}

func TestAnErasureThatFailsInTheWorkspaceLeavesTheCourseListed(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root erases a folder whatever its mode")
	}
	s := newStore(t)
	created, err := s.Create("Конкурентность в Go")
	if err != nil {
		t.Fatal(err)
	}
	lesson := filepath.Join(WorkspacePath(s.Folder(created.ID)), "lesson-01")
	if err := os.MkdirAll(lesson, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lesson, "main.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(lesson, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(lesson, 0o700) })

	if err := s.Delete(created.ID); err == nil {
		t.Fatal("the erasure of a folder it cannot erase did not fail")
	}
	// The journal goes last: the course is still there, to be deleted again.
	if !s.Has(created.ID) {
		t.Error("the course is no longer there")
	}
	if listed, err := s.List(); err != nil || len(listed) != 1 {
		t.Errorf("the list is %+v, %v; want the course", listed, err)
	}
	if _, err := s.Append(created.ID, journal.Learner, TypeMessage, Message{Text: "Ещё"}); err != nil {
		t.Errorf("the course cannot be appended to after the failed erasure: %v", err)
	}
	if err := os.Chmod(lesson, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if s.Has(created.ID) {
		t.Error("the course is still there")
	}
}
