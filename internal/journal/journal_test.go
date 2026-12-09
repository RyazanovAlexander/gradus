package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func newJournal(t *testing.T) (*Journal, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	j, err := Create(path)
	if err != nil {
		t.Fatal(err)
	}
	return j, path
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestAnEntryIsOneLineOfTheEnvelope(t *testing.T) {
	j, path := newJournal(t)
	j.now = func() time.Time {
		return time.Date(2026, 12, 8, 15, 30, 12, 345_678_901, time.FixedZone("MSK", 3*60*60))
	}
	entry, err := j.Append(Learner, "course.created", map[string]string{"request": "Go"})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"seq":1,"at":"2026-12-08T15:30:12.345+03:00","by":"learner","type":"course.created","data":{"request":"Go"}}` + "\n"
	if got := string(read(t, path)); got != want {
		t.Fatalf("the journal is\n%s\nwant\n%s", got, want)
	}
	if entry.Seq != 1 || entry.By != Learner || entry.Type != "course.created" || string(entry.Data) != `{"request":"Go"}` {
		t.Errorf("Append returned %+v", entry)
	}
}

func TestEntriesAreNumberedInOrderAndReadBack(t *testing.T) {
	j, path := newJournal(t)
	authors := []Author{Learner, Gradus, Model, Gradus}
	for i, by := range authors {
		entry, err := j.Append(by, "event", map[string]int{"n": i})
		if err != nil {
			t.Fatal(err)
		}
		if entry.Seq != int64(i+1) {
			t.Errorf("entry %d has the number %d", i+1, entry.Seq)
		}
	}
	entries, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(authors) {
		t.Fatalf("read %d entries, want %d", len(entries), len(authors))
	}
	for i, entry := range entries {
		var data struct{ N int }
		if err := json.Unmarshal(entry.Data, &data); err != nil {
			t.Fatal(err)
		}
		if entry.Seq != int64(i+1) || entry.By != authors[i] || entry.Type != "event" || data.N != i || entry.At.IsZero() {
			t.Errorf("entry %d is %+v", i+1, entry)
		}
	}
}

func TestAppendNeverRewritesWhatIsWritten(t *testing.T) {
	j, path := newJournal(t)
	var before []byte
	for i := range 5 {
		if _, err := j.Append(Learner, "message", map[string]int{"n": i}); err != nil {
			t.Fatal(err)
		}
		after := read(t, path)
		if !bytes.HasPrefix(after, before) || len(after) <= len(before) {
			t.Fatalf("after entry %d the journal does not begin with what it held before", i+1)
		}
		before = after
	}
}

func TestCreateDoesNotTouchAJournalThatIsThere(t *testing.T) {
	j, path := newJournal(t)
	if _, err := j.Append(Learner, "course.created", map[string]string{"request": "Go"}); err != nil {
		t.Fatal(err)
	}
	before := read(t, path)
	if _, err := Create(path); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("Create over a journal returned %v, want that it exists", err)
	}
	if after := read(t, path); !bytes.Equal(after, before) {
		t.Fatalf("Create changed the journal:\n%s", after)
	}
}

func TestOpenGoesOnAfterTheLastEntry(t *testing.T) {
	j, path := newJournal(t)
	for range 3 {
		if _, err := j.Append(Gradus, "event", struct{}{}); err != nil {
			t.Fatal(err)
		}
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := reopened.Append(Model, "event", struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Seq != 4 {
		t.Fatalf("the entry after three has the number %d", entry.Seq)
	}
	if _, err := Read(path); err != nil {
		t.Fatal(err)
	}
}

func TestOpenAnEmptyJournalStartsAtOne(t *testing.T) {
	_, path := newJournal(t)
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if entry, err := j.Append(Learner, "event", struct{}{}); err != nil || entry.Seq != 1 {
		t.Fatalf("the first entry is %+v, %v", entry, err)
	}
}

func TestTheJournalIsTheLearnersAlone(t *testing.T) {
	_, path := newJournal(t)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&^FileMode != 0 {
		t.Fatalf("the journal's mode is %v, want no more than %v", mode, FileMode)
	}
}

func TestAppendsAtOnceGetNumbersOfTheirOwn(t *testing.T) {
	j, path := newJournal(t)
	const n = 20
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			if _, err := j.Append(Learner, "message", map[string]int{"n": i}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	entries, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != n {
		t.Fatalf("read %d entries, want %d", len(entries), n)
	}
}

func TestAppendRefusesAWrongEntry(t *testing.T) {
	j, path := newJournal(t)
	cases := []struct {
		name string
		by   Author
		typ  string
		data any
	}{
		{"no author", "teacher", "event", struct{}{}},
		{"no type", Learner, "", struct{}{}},
		{"data not an object", Learner, "event", "text"},
		{"data null", Learner, "event", nil},
		{"data that does not marshal", Learner, "event", map[string]any{"f": func() {}}},
		{"a line set aside, which Open alone sets aside", Gradus, TypeSetAside, SetAside{Offset: 0, Bytes: 1}},
	}
	for _, c := range cases {
		if _, err := j.Append(c.by, c.typ, c.data); err == nil {
			t.Errorf("%s: Append took it", c.name)
		}
	}
	if content := read(t, path); len(content) != 0 {
		t.Fatalf("a refused entry was written:\n%s", content)
	}
	if entry, err := j.Append(Learner, "event", struct{}{}); err != nil || entry.Seq != 1 {
		t.Fatalf("after the refusals the first entry is %+v, %v", entry, err)
	}
}

func TestAppendFailsWhereTheJournalIsGone(t *testing.T) {
	j, path := newJournal(t)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := j.Append(Learner, "event", struct{}{}); err == nil {
		t.Fatal("Append wrote to a journal that is gone")
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("Append made a journal anew")
	}
}

func TestCreateFailsWhereThereIsNoFolder(t *testing.T) {
	if _, err := Create(filepath.Join(t.TempDir(), "state", "journal.jsonl")); err == nil {
		t.Fatal("Create made a journal in a folder that is not there")
	}
}

func TestReadIsStrict(t *testing.T) {
	const first = `{"seq":1,"at":"2026-12-08T15:30:12.345+03:00","by":"learner","type":"course.created","data":{"request":"Go"}}`
	second := strings.Replace(first, `"seq":1`, `"seq":2`, 1)
	// A line cut off, five bytes, after the first entry.
	const torn = `{"seq`
	tornAt := int64(len(first)) + 1
	cases := map[string]struct {
		content string
		says    string
	}{
		"not JSON":                        {first + "\n{\n", "line 2"},
		"cut off with no entry before it": {first[:40], "line 1 is not ended by a newline"},
		"a number skipped":                {strings.Replace(first, `"seq":1`, `"seq":2`, 1) + "\n", "its number is 2, want 1"},
		"no author":                       {strings.Replace(first, `"learner"`, `"teacher"`, 1) + "\n", `"teacher" is no author`},
		"no type":                         {strings.Replace(first, `"course.created"`, `""`, 1) + "\n", "no type"},
		"no time":                         {strings.Replace(first, `"at":"2026-12-08T15:30:12.345+03:00",`, "", 1) + "\n", "no time"},
		"data not an object":              {strings.Replace(first, `{"request":"Go"}`, `[1]`, 1) + "\n", "not an object"},
		"no data":                         {strings.Replace(first, `,"data":{"request":"Go"}`, "", 1) + "\n", "not an object"},
		"an unknown field":                {strings.Replace(first, `"seq":1`, `"seq":1,"id":"x"`, 1) + "\n", "unknown field"},
		"two entries per line":            {first + first + "\n", "more than one entry"},
		"a brace after it":                {first + "}\n", "more than one entry"},
		"a bracket after it":              {first + " ]\n", "more than one entry"},
		"an empty line":                   {first + "\n\n", "line 2"},
		// A line that is no entry stays a fault anywhere but at the end, unless gradus's entry right
		// after it sets it aside: one that names its place and its length, numbered next.
		"a line in the middle that is no entry":                       {first + "\n" + torn + "\n" + second + "\n", "line 2"},
		"set aside at another place":                                  {first + "\n" + torn + "\n" + mark(2, "gradus", tornAt-1, 5) + "\n", "line 2"},
		"set aside shorter":                                           {first + "\n" + torn + "\n" + mark(2, "gradus", tornAt, 4) + "\n", "line 2"},
		"set aside under another number":                              {first + "\n" + torn + "\n" + mark(3, "gradus", tornAt, 5) + "\n", "line 2"},
		"set aside by the learner":                                    {first + "\n" + torn + "\n" + mark(2, "learner", tornAt, 5) + "\n", "line 2"},
		"set aside with more data":                                    {first + "\n" + torn + "\n" + strings.Replace(mark(2, "gradus", tornAt, 5), `"bytes":5`, `"bytes":5,"line":2`, 1) + "\n", "line 2"},
		"set aside with no line before it":                            {first + "\n" + mark(2, "gradus", 0, int64(len(first))) + "\n", "line 2 sets aside a line that is not the one before it"},
		"set aside, an empty line":                                    {first + "\n\n" + mark(2, "gradus", tornAt, 0) + "\n", "line 2"},
		"a line that ends cut off after a whole one that is no entry": {first + "\n" + torn + "\n" + mark(2, "gradus", tornAt, 5)[:30], "line 2"},
		"a whole last line that is no entry":                          {first + "\n" + torn + "\n", "line 2"},
	}
	for name, c := range cases {
		path := filepath.Join(t.TempDir(), "journal.jsonl")
		if err := os.WriteFile(path, []byte(c.content), FileMode); err != nil {
			t.Fatal(err)
		}
		_, err := Read(path)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: Read returned %v, want it to say %q", name, err, c.says)
		}
		if _, err := Open(path); err == nil {
			t.Errorf("%s: Open took the journal", name)
		}
	}
}

func TestReadFailsWhereThereIsNoJournal(t *testing.T) {
	if _, err := Read(filepath.Join(t.TempDir(), "journal.jsonl")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Read returned %v, want that there is no journal", err)
	}
}

func TestAnAppendThatFailedWhileWritingStopsTheJournalUntilItIsOpenedAgain(t *testing.T) {
	j, path := newJournal(t)
	if _, err := j.Append(Learner, "course.created", map[string]string{"request": "Go"}); err != nil {
		t.Fatal(err)
	}
	// The line is written, and the disk fails to take it: the line is in the file all the same.
	syncFile = func(*os.File) error { return errors.New("input/output error") }
	t.Cleanup(func() { syncFile = (*os.File).Sync })
	if _, err := j.Append(Learner, "message", map[string]string{"text": "first"}); err == nil {
		t.Fatal("Append returned no failure of the disk")
	}
	syncFile = (*os.File).Sync

	if _, err := j.Append(Learner, "message", map[string]string{"text": "second"}); !errors.Is(err, ErrBroken) {
		t.Fatalf("an append after the failure returned %v, want ErrBroken", err)
	}
	if entries, err := Read(path); err != nil || len(entries) != 2 {
		t.Fatalf("the journal holds %d entries, %v: want the two written, whole", len(entries), err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if entry, err := reopened.Append(Learner, "message", map[string]string{"text": "second"}); err != nil || entry.Seq != 3 {
		t.Fatalf("after the journal is opened again the next entry is %+v, %v", entry, err)
	}
	if _, err := Read(path); err != nil {
		t.Fatal(err)
	}
}

func TestReadThroughReadsUpToTheEntryAndNoFurther(t *testing.T) {
	j, path := newJournal(t)
	for _, request := range []string{"a", "b", "c"} {
		if _, err := j.Append(Learner, "course.created", map[string]string{"request": request}); err != nil {
			t.Fatal(err)
		}
	}
	// A line half written by gradus while another process reads.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(`{"seq":4,"at":`); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if entries, err := Read(path); err != nil || len(entries) != 3 {
		t.Fatalf("Read = %d entries, %v: want the three whole ones", len(entries), err)
	}
	for _, seq := range []int64{1, 3} {
		entries, err := ReadThrough(path, seq)
		if err != nil {
			t.Fatalf("ReadThrough(%d): %v", seq, err)
		}
		if int64(len(entries)) != seq || entries[seq-1].Seq != seq {
			t.Errorf("ReadThrough(%d) = %+v", seq, entries)
		}
	}
	for _, seq := range []int64{0, 4, 5} {
		if _, err := ReadThrough(path, seq); err == nil || !strings.Contains(err.Error(), "there is no entry") {
			t.Errorf("ReadThrough(%d) = %v, want that there is no such entry", seq, err)
		}
	}
	if _, err := ReadThrough(filepath.Join(t.TempDir(), "journal.jsonl"), 1); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadThrough of no journal = %v", err)
	}
}

func TestReadThroughIsStrict(t *testing.T) {
	const first = `{"seq":1,"at":"2026-12-08T15:30:12.345+03:00","by":"learner","type":"course.created","data":{"request":"Go"}}`
	path := filepath.Join(t.TempDir(), "journal.jsonl")
	if err := os.WriteFile(path, []byte(first+"\n"+strings.Replace(first, `"seq":1`, `"seq":3`, 1)+"\n"), FileMode); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadThrough(path, 2); err == nil || !strings.Contains(err.Error(), "its number is 3, want 2") {
		t.Errorf("ReadThrough = %v, want the number refused", err)
	}
}

// mark is the line of an entry that sets aside a line: numbered seq, of the author, naming the
// line's place and length.
func mark(seq int, by string, offset, n int64) string {
	return fmt.Sprintf(`{"seq":%d,"at":"2026-12-08T15:31:00.000+03:00","by":%q,"type":"line.set_aside","data":{"offset":%d,"bytes":%d}}`, seq, by, offset, n)
}

// cutOff is a journal of two entries whose third was cut off while it was written, as tail.
func cutOff(t *testing.T, tail string) (string, []byte) {
	t.Helper()
	j, path := newJournal(t)
	for _, text := range []string{"a", "b"} {
		if _, err := j.Append(Learner, "message", map[string]string{"text": text}); err != nil {
			t.Fatal(err)
		}
	}
	appendRaw(t, path, tail)
	return path, read(t, path)
}

// appendRaw writes the text at the end of the journal as it is.
func appendRaw(t *testing.T, path, text string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString(text); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAJournalCutOffOnItsLastLineIsReadAndGoesOn(t *testing.T) {
	const tail = `{"seq":3,"at":`
	path, before := cutOff(t, tail)
	entries, err := Read(path)
	if err != nil || len(entries) != 2 {
		t.Fatalf("Read = %d entries, %v: want the two whole ones", len(entries), err)
	}
	if after := read(t, path); !bytes.Equal(after, before) {
		t.Fatalf("Read wrote into the journal:\n%s", after)
	}

	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	aside, ok := j.Aside()
	if !ok || aside.Line != 3 || aside.Entry.Seq != 3 || aside.Entry.By != Gradus || aside.Entry.Type != TypeSetAside {
		t.Fatalf("Open set aside %+v, %v: want line 3, by gradus's entry 3", aside, ok)
	}
	var data SetAside
	if err := json.Unmarshal(aside.Entry.Data, &data); err != nil || data.Offset != int64(len(before)-len(tail)) || data.Bytes != int64(len(tail)) {
		t.Fatalf("the entry sets aside %+v, %v: want the %d bytes at %d", data, err, len(tail), len(before)-len(tail))
	}
	line, err := json.Marshal(aside.Entry)
	if err != nil {
		t.Fatal(err)
	}
	// What was there stays, and a newline ends the line cut off before gradus's entry.
	if after := read(t, path); string(after) != string(before)+"\n"+string(line)+"\n" {
		t.Fatalf("after Open the journal is\n%s", after)
	}

	entry, err := j.Append(Learner, "message", map[string]string{"text": "c"})
	if err != nil {
		t.Fatal(err)
	}
	entries, err = Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 || entry.Seq != 4 || entries[2].Type != TypeSetAside || entries[3].Seq != 4 || string(entries[3].Data) != `{"text":"c"}` {
		t.Fatalf("after the line cut off the journal reads %+v, and the entry is %+v", entries, entry)
	}
	if after := read(t, path); !bytes.HasPrefix(after, before) {
		t.Fatalf("the journal does not begin with what it held:\n%s", after)
	}

	// Set aside once: the journal opened again is whole, and nothing is written.
	written := read(t, path)
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if aside, ok := reopened.Aside(); ok {
		t.Errorf("a whole journal opened set aside %+v", aside)
	}
	if after := read(t, path); !bytes.Equal(after, written) {
		t.Errorf("Open of a whole journal wrote into it:\n%s", after)
	}
}

func TestALineCutOffBeforeItsNewlineIsSetAsideAllTheSame(t *testing.T) {
	// Only the newline is missing: the append that wrote it failed, and its entry was never given.
	whole := `{"seq":3,"at":"2026-12-08T15:30:12.345+03:00","by":"learner","type":"message","data":{"text":"c"}}`
	path, _ := cutOff(t, whole)
	if entries, err := Read(path); err != nil || len(entries) != 2 {
		t.Fatalf("Read = %d entries, %v: want the two before the line cut off", len(entries), err)
	}
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := j.Aside(); !ok {
		t.Fatal("Open did not set the line aside")
	}
	entries, err := Read(path)
	if err != nil || len(entries) != 3 || entries[2].Type != TypeSetAside {
		t.Fatalf("Read = %+v, %v: want the line set aside by entry 3", entries, err)
	}
}

func TestEachLineCutOffIsSetAsideByItsOwnEntry(t *testing.T) {
	path, _ := cutOff(t, `{"seq":3`)
	for _, tail := range []string{"", `{"seq":5,"at":"2026`} {
		appendRaw(t, path, tail)
		j, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := j.Append(Model, "message", map[string]string{"text": "on"}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, entry := range entries {
		types = append(types, entry.Type)
	}
	if got := strings.Join(types, " "); got != "message message line.set_aside message line.set_aside message" {
		t.Fatalf("the journal reads %s", got)
	}
}

func TestReadThroughPassesOverALineSetAside(t *testing.T) {
	path, _ := cutOff(t, `{"seq":3,"at":`)
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"c", "d"} {
		if _, err := j.Append(Learner, "message", map[string]string{"text": text}); err != nil {
			t.Fatal(err)
		}
	}
	appendRaw(t, path, `{"seq":6,"at":`)
	for _, seq := range []int64{2, 3, 5} {
		entries, err := ReadThrough(path, seq)
		if err != nil || int64(len(entries)) != seq || entries[seq-1].Seq != seq {
			t.Errorf("ReadThrough(%d) = %+v, %v", seq, entries, err)
		}
	}
	if _, err := ReadThrough(path, 6); err == nil || !strings.Contains(err.Error(), "there is no entry 6") {
		t.Errorf("ReadThrough(6) = %v, want that there is no such entry", err)
	}
}

func TestOpenThatCannotWriteTheJournalDoesNotOpen(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into a file whatever its mode")
	}
	path, before := cutOff(t, `{"seq":3,"at":`)
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "set aside line 3") {
		t.Fatalf("Open of a journal it cannot write = %v, want that line 3 is not set aside", err)
	}
	if after := read(t, path); !bytes.Equal(after, before) {
		t.Fatalf("a failed Open changed the journal:\n%s", after)
	}
}

func TestOpenThatCannotSetTheLineAsideDoesNotOpen(t *testing.T) {
	path, _ := cutOff(t, `{"seq":3,"at":`)
	// The entry is written, and the disk fails to take it: it is in the file all the same, so the
	// next Open finds the line set aside and sets nothing aside again.
	syncFile = func(*os.File) error { return errors.New("input/output error") }
	t.Cleanup(func() { syncFile = (*os.File).Sync })
	if _, err := Open(path); err == nil {
		t.Fatal("Open returned no failure of the disk")
	}
	syncFile = (*os.File).Sync
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if aside, ok := j.Aside(); ok {
		t.Fatalf("the line was set aside again: %+v", aside)
	}
	if entries, err := Read(path); err != nil || len(entries) != 3 || entries[2].Type != TypeSetAside {
		t.Fatalf("Read = %+v, %v", entries, err)
	}
}

func TestAnEntryThatSetsALineAsideCutOffBeforeItsNewlineIsSetAsideInTurn(t *testing.T) {
	const torn = `{"seq":3,"at":`
	path, before := cutOff(t, torn)
	// The write that set the line aside lost its last byte, the newline.
	markA := mark(3, "gradus", int64(len(before)-len(torn)), int64(len(torn)))
	appendRaw(t, path, "\n"+markA)
	before = read(t, path)
	if entries, err := Read(path); err != nil || len(entries) != 2 {
		t.Fatalf("Read = %d entries, %v: want the two before the line cut off", len(entries), err)
	}
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	aside, ok := j.Aside()
	if !ok || aside.Line != 4 || aside.Entry.Seq != 3 {
		t.Fatalf("Open set aside %+v, %v: want line 4, the entry cut off, by entry 3", aside, ok)
	}
	if _, err := j.Append(Learner, "message", map[string]string{"text": "c"}); err != nil {
		t.Fatal(err)
	}
	entries, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, entry := range entries {
		types = append(types, entry.Type)
	}
	if got := strings.Join(types, " "); got != "message message line.set_aside message" || entries[3].Seq != 4 {
		t.Fatalf("the journal reads %+v", entries)
	}
	if after := read(t, path); !bytes.HasPrefix(after, before) {
		t.Fatalf("the journal does not begin with what it held:\n%s", after)
	}
	// An entry cut off that sets aside another line than the one before it sets aside nothing.
	path, before = cutOff(t, torn)
	appendRaw(t, path, "\n"+mark(3, "gradus", int64(len(before)-len(torn)), int64(len(torn))-1))
	if _, err := Read(path); err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("Read = %v, want line 3 refused", err)
	}
}
