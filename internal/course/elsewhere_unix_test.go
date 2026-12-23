//go:build unix

// Two graduses over one folder of courses: only one of them writes into a course. On Windows gradus has
// no lock of a folder (package disk).

package course

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/journal"
)

func said(text string) Message { return Message{Text: text} }

// wantSeqs fails unless the journal of the course reads, and holds n entries.
func wantSeqs(t *testing.T, s *Store, id string, n int) {
	t.Helper()
	entries, err := s.Entries(id)
	if err != nil {
		t.Errorf("the journal of the course no longer reads: %v", err)
	} else if len(entries) != n {
		t.Errorf("the journal holds %d entries, want %d", len(entries), n)
	}
}

func TestTwoStoresGiveNoNumberTwice(t *testing.T) {
	first := newStore(t)
	created, err := first.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	second := NewStore(first.Dir())
	_, elsewhere := second.Append(created.ID, journal.Learner, TypeMessage, said("второй"))
	if _, err := first.Append(created.ID, journal.Learner, TypeMessage, said("первый")); err != nil {
		t.Fatal(err)
	}
	wantSeqs(t, second, created.ID, 2)
	if !errors.Is(elsewhere, ErrElsewhere) {
		t.Errorf("the second store's append is %v, want ErrElsewhere", elsewhere)
	}
}

// writerDir names the folder of courses, and writerCourse the course, that this test's program, started
// again as another gradus, writes into.
const (
	writerDir    = "GRADUS_TEST_WRITER_DIR"
	writerCourse = "GRADUS_TEST_WRITER_COURSE"
)

// TestWriter is the other process of TestTwoProcessesGiveNoNumberTwice: it writes an entry, says so,
// writes one more once asked, and waits to be killed.
func TestWriter(t *testing.T) {
	dir := os.Getenv(writerDir)
	if dir == "" {
		t.Skip("another test starts it")
	}
	s := NewStore(dir)
	asked := bufio.NewScanner(os.Stdin)
	for {
		if _, err := s.Append(os.Getenv(writerCourse), journal.Learner, TypeMessage, said("другой процесс")); err != nil {
			t.Fatal(err)
		}
		fmt.Println("written")
		if !asked.Scan() {
			return
		}
	}
}

func TestTwoProcessesGiveNoNumberTwice(t *testing.T) {
	made := newStore(t)
	created, err := made.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	made.Close()

	other := exec.Command(os.Args[0], "-test.run=^TestWriter$")
	other.Env = append(os.Environ(), writerDir+"="+made.Dir(), writerCourse+"="+created.ID)
	other.Stderr = os.Stderr
	in, err := other.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := other.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = other.Process.Kill(); _ = other.Wait() })
	lines := bufio.NewScanner(out)
	written := func() {
		t.Helper()
		if !lines.Scan() || !strings.HasPrefix(lines.Text(), "written") {
			t.Fatalf("the other process said %q", lines.Text())
		}
	}
	written()

	s := NewStore(made.Dir())
	_, elsewhere := s.Append(created.ID, journal.Learner, TypeMessage, said("этот процесс"))
	if _, err := fmt.Fprintln(in, "more"); err != nil {
		t.Fatal(err)
	}
	written()
	wantSeqs(t, s, created.ID, 3)
	if !errors.Is(elsewhere, ErrElsewhere) {
		t.Errorf("the append beside another process is %v, want ErrElsewhere", elsewhere)
	}

	// Killed, it lets the course go by itself.
	if err := other.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = other.Wait()
	entry, err := s.Append(created.ID, journal.Learner, TypeMessage, said("после"))
	if err != nil || entry.Seq != 4 {
		t.Errorf("the append after the other process was killed is %d, %v; want the entry 4", entry.Seq, err)
	}
	s.Close()
}

func TestACourseAnotherGradusHasIsReadAndNotErased(t *testing.T) {
	first := newStore(t)
	created, err := first.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	second := NewStore(first.Dir())
	if got, err := second.Get(created.ID); err != nil || got.Name != "Go" {
		t.Errorf("Get = %+v, %v: want the course", got, err)
	}
	if listed, err := second.List(); err != nil || len(listed) != 1 || listed[0].Broken {
		t.Errorf("List = %+v, %v: want the course", listed, err)
	}
	if err := second.Delete(created.ID); !errors.Is(err, ErrElsewhere) {
		t.Errorf("Delete = %v, want ErrElsewhere", err)
	}
	wantSeqs(t, first, created.ID, 1)

	// Reading took nothing: the first store goes on, and is the one that may erase the course.
	if err := first.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := second.Append(created.ID, journal.Learner, TypeMessage, said("в стёртый")); !errors.Is(err, ErrNotFound) {
		t.Errorf("the append to a course erased by another gradus is %v, want ErrNotFound", err)
	}
	if _, err := os.Stat(second.Folder(created.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the folder of the course erased is there: %v", err)
	}
}

func TestWhatAnErasureLeftIsErasedByOneGradus(t *testing.T) {
	first := newStore(t)
	created, err := first.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	// The journal is gone, and the folder is not.
	if err := os.Remove(first.journalPath(created.ID)); err != nil {
		t.Fatal(err)
	}
	second := NewStore(first.Dir())
	if err := second.Delete(created.ID); !errors.Is(err, ErrElsewhere) {
		t.Errorf("Delete = %v, want ErrElsewhere", err)
	}
	first.Close()
	if err := second.Delete(created.ID); err != nil {
		t.Errorf("Delete = %v once the other let the course go", err)
	}
}

func TestAStoreClosedWritesNothingMore(t *testing.T) {
	s := newStore(t)
	created, err := s.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if taken, err := s.Take(created.ID); taken || err != nil {
		t.Errorf("Take of a course this gradus made = %v, %v", taken, err)
	}
	s.Close()
	if _, err := s.Append(created.ID, journal.Learner, TypeMessage, said("поздно")); !errors.Is(err, errClosed) {
		t.Errorf("Append = %v, want errClosed", err)
	}
	if _, err := s.Create("Rust"); !errors.Is(err, errClosed) {
		t.Errorf("Create = %v, want errClosed", err)
	}
	if listed, err := s.List(); err != nil || len(listed) != 1 {
		t.Errorf("List = %+v, %v: want the one course", listed, err)
	}
	if taken, err := NewStore(s.Dir()).Take(created.ID); !taken || err != nil {
		t.Errorf("Take of a course let go = %v, %v", taken, err)
	}
}
