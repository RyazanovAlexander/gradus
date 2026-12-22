package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// course writes the entries of the calls of tools of a course's journal.
type course struct {
	t       *testing.T
	entries []journal.Entry
	at      time.Time
}

func (c *course) add(by journal.Author, typ string, data any) int64 {
	c.t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		c.t.Fatal(err)
	}
	seq := int64(len(c.entries) + 1)
	c.at = c.at.Add(time.Minute)
	c.entries = append(c.entries, journal.Entry{Seq: seq, At: c.at, By: by, Type: typ, Data: raw})
	return seq
}

// note writes a call of the tool named name with the input and its result.
func (c *course) note(name, input string, failed bool) {
	seq := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: name, Input: json.RawMessage(input)})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: seq, Text: "result", Failed: failed})
}

func TestTheMemoryIsAProjectionOfTheJournal(t *testing.T) {
	c := &course{t: t, at: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)}
	c.note(Name, `{"key":"ученик","text":"Пишет на Go третий год"}`, false)
	c.note(Name, `{"key":"ошибки","text":"Забывает wg.Add до go"}`, false)
	c.note(Name, `{"key":"обещано","text":"Разобрать errgroup"}`, false)
	// Refused, of another tool, or of an input this gradus refuses: passed over.
	c.note(Name, `{"key":"отказ","text":"нет"}`, true)
	c.note(widget.Text, `{"key":"другой","text":"инструмент"}`, false)
	c.note(Name, `{"key":"лишнее","text":"x","more":1}`, false)
	// Set again, it is last with its new text; an empty text removes a key.
	c.note(Name, `{"key":"ученик","text":"Пишет на Go третий год, любит тесты"}`, false)
	c.note(Name, `{"key":"обещано","text":""}`, false)
	// A call with no result yet sets nothing.
	c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: json.RawMessage(`{"key":"без","text":"результата"}`)})

	m, err := Read(c.entries)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range m.Notes() {
		got = append(got, n.Key+"="+n.Text+"@"+n.At.Format("15:04"))
	}
	want := []string{"ошибки=Забывает wg.Add до go@10:04", "ученик=Пишет на Go третий год, любит тесты@10:14"}
	if strings.Join(got, "; ") != strings.Join(want, "; ") {
		t.Errorf("the notes are %q, want %q", got, want)
	}

	bad := append(c.entries, journal.Entry{Seq: 99, Type: widget.TypeResult, Data: json.RawMessage(`{"tool":"x"}`)})
	if _, err := Read(bad); err == nil || !strings.Contains(err.Error(), "entry 99") {
		t.Errorf("a result that cannot be read fails the memory with %v", err)
	}
}

func TestRememberKeepsTheBoundAndSaysWhatTheMemoryHolds(t *testing.T) {
	at := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC)
	now = func() time.Time { return at }
	t.Cleanup(func() { now = time.Now })
	c := &course{t: t, at: time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)}
	c.note(Name, `{"key":"a","text":"`+strings.Repeat("я", 5000)+`"}`, false)
	m, err := Read(c.entries)
	if err != nil {
		t.Fatal(err)
	}
	run := m.Tool().Run
	call := func(key, text string) (string, bool) {
		raw, _ := json.Marshal(map[string]string{"key": key, "text": text})
		return run(context.Background(), raw)
	}

	// Within the bound: kept, and the result says what the memory holds and when it last changed.
	text, failed := call("b", strings.Repeat("б", 2998))
	if failed || text != `The note "b" is set. The memory holds 8000 of its 8000 characters, in 2 notes. Before this it was `+
		`changed at 2026-12-19 09:02 +00:00. From the next lesson's opening on, gradus gives it with this change after the `+
		`course's opening.` {
		t.Errorf("a note within the bound gives %q, %v", text, failed)
	}
	// Past it: refused, with the bound and the size of each note; nothing changes.
	text, failed = call("c", "в")
	if !failed || !strings.Contains(text, "would hold 8002 characters, more than its 8000") ||
		!strings.Contains(text, `It holds 8000 of its 8000 characters, in 2 notes, by key and size: "a" 5001, "b" 2999.`) {
		t.Errorf("a note past the bound gives %q, %v", text, failed)
	}
	// A key set again in its place counts once; its change is seen by the next call of the same call.
	text, failed = call("a", "короче")
	if failed || !strings.Contains(text, "holds 3006 of its 8000 characters, in 2 notes. Before this it was changed at 2026-12-20 12:30") {
		t.Errorf("a key set again gives %q, %v", text, failed)
	}
	if text, failed = call("b", ""); failed || !strings.HasPrefix(text, `The note "b" is removed. The memory holds 7 of`) {
		t.Errorf("a key removed gives %q, %v", text, failed)
	}
	if text, failed = call("нет", ""); !failed || !strings.Contains(text, `has no note "нет"`) {
		t.Errorf("a key that is not there, removed, gives %q, %v", text, failed)
	}
	for input, says := range map[string]string{
		`{"key":" ","text":"x"}`: "key is blank",
		`{"key":"k"}`:            `has no "text"`,
		`{"key":"` + strings.Repeat("k", 101) + `","text":"x"}`:  "longer than 100",
		`{"key":"k","text":"` + strings.Repeat("x", 8001) + `"}`: "longer than 8000",
	} {
		if text, failed := run(context.Background(), json.RawMessage(input)); !failed || !strings.Contains(text, says) {
			t.Errorf("%s gives %q, %v, want %q", input, text, failed, says)
		}
	}
	if got := len(m.Notes()); got != 1 {
		t.Errorf("the memory holds %d notes after its refusals, not 1", got)
	}
}

func TestTheMemoryIsSaidANoteALine(t *testing.T) {
	m, err := Read(nil)
	if err != nil {
		t.Fatal(err)
	}
	if said := m.Say(); !strings.Contains(said, "held no note") || !strings.Contains(said, "search_journal finds the learner's words") {
		t.Errorf("an empty memory is said as %q", said)
	}
	c := &course{t: t, at: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)}
	for i := range 2 {
		c.note(Name, fmt.Sprintf(`{"key":"k%d","text":"<-ch %d"}`, i, i), false)
	}
	if m, err = Read(c.entries); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(m.Say(), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], "16 of its 8000 characters") ||
		lines[1] != `{"key":"k0","text":"<-ch 0","at":"2026-12-20 10:02 +00:00"}` || lines[2] != `{"key":"k1","text":"<-ch 1","at":"2026-12-20 10:04 +00:00"}` {
		t.Errorf("the memory is said as %q", lines)
	}
}

// TestBeforeTakesTheCallsBeforeAnEntry: the memory before an entry is that of the calls before it,
// wherever their results lie — an engine may give the results of one message's calls after them all.
func TestBeforeTakesTheCallsBeforeAnEntry(t *testing.T) {
	c := &course{t: t, at: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)}
	c.note(Name, `{"key":"раньше","text":"до урока"}`, false)
	set := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: Name, Input: json.RawMessage(`{"key":"вместе","text":"в одном сообщении"}`)})
	opened := c.add(journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: "start_lesson", Input: json.RawMessage(`{}`)})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: set, Text: "set"})
	c.add(journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: opened, Text: "open"})
	c.note(Name, `{"key":"потом","text":"в уроке"}`, false)
	m, err := Before(c.entries, opened)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, n := range m.Notes() {
		keys = append(keys, n.Key)
	}
	if strings.Join(keys, ",") != "раньше,вместе" {
		t.Errorf("the memory before the lesson holds %q", keys)
	}
}
