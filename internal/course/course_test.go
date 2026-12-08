package course

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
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

	course, err := s.Create("  Конкурентность в Go к собеседованию  \n")
	if err != nil {
		t.Fatal(err)
	}
	if course.ID != "2026-12-08-153012-k7f2" || course.Name != "Конкурентность в Go к собеседованию" || course.Created.IsZero() {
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
