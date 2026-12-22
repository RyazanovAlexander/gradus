// Package memory is the course's memory (DECISIONS.md, entry 43): the tutor's notes on the course,
// each a key of the model's and a text, set by the tool remember. A key set again takes the new
// text, and an empty text removes the key. The notes together, their keys and texts, hold Bound
// characters at most.
//
// The memory is a projection of the journal, as the route is: each note is a call of remember, and
// no entry of its own records it. What the notes hold, and how they are keyed, is the model's
// (entry 3): nothing here says what to keep.
package memory

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/schema"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// Name is the name of the tool that sets a note.
const Name = "remember"

// Bound is how many characters the notes hold at most, their keys and texts together.
const Bound = 8000

// description is what the tool is for, as the model is given it: what the memory is and where it is
// given, not what to keep in it.
var description = fmt.Sprintf("Set a note of the course's memory: text under key, both yours. A key set again "+
	"takes the new text, and an empty text removes the key. The notes hold %d characters at most, their keys and "+
	"texts together; a note that would pass it is refused. Once lessons begin, gradus gives the memory after the "+
	"course's opening in every call, as it stood when the current lesson opened; a note set since is seen as "+
	"this call among the current lesson's turns, and in the memory once the next lesson opens. The result says "+
	"how much the memory holds.", Bound)

//go:embed remember.json
var rawSchema []byte

// noteSchema is the schema of the tool, read once: one that cannot be read is a fault of gradus,
// found by its first test.
var noteSchema = func() *schema.Schema {
	s, err := schema.Parse(rawSchema)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", Name, err))
	}
	return s
}()

// compactSchema is the schema as the model is given it.
var compactSchema = func() json.RawMessage {
	var out bytes.Buffer
	if err := json.Compact(&out, rawSchema); err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", Name, err))
	}
	return out.Bytes()
}()

// input is the input of the tool.
type input struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// Note is a note of the memory: its key, its text and when it was set.
type Note struct {
	Key  string
	Text string
	At   time.Time
}

// size is how many characters the note counts toward the bound.
func (n Note) size() int {
	return utf8.RuneCountInString(n.Key) + utf8.RuneCountInString(n.Text)
}

// Memory is the notes of a course, in the order they were set, a key set again last. It is safe to
// use from several goroutines: the tools of one call may be run at once.
type Memory struct {
	mu    sync.Mutex
	notes []Note
	// changed is when a note was last set or removed; zero while none was.
	changed time.Time
}

// Read is the memory of a course's journal: each call of remember whose result did not fail and
// whose input meets this gradus's schema, applied at its result, in the order of the results. A call
// whose input it refuses, written by another gradus, is passed over; an entry of a call or a result
// whose data cannot be read fails it.
func Read(entries []journal.Entry) (*Memory, error) {
	return Before(entries, math.MaxInt64)
}

// Before is the memory the calls of remember numbered before seq left, as Read reads it, wherever in
// the entries their results lie: a call made before a lesson opened, in the same call of the model,
// may have its result written after the call that opened it (DECISIONS.md, entry 43).
func Before(entries []journal.Entry, seq int64) (*Memory, error) {
	m := &Memory{}
	calls := map[int64]json.RawMessage{}
	for _, entry := range entries {
		switch entry.Type {
		case widget.TypeTool:
			var data widget.ToolCall
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			if data.Name == Name && entry.Seq < seq {
				calls[entry.Seq] = data.Input
			}
		case widget.TypeResult:
			var data widget.Result
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			raw, ok := calls[data.Tool]
			delete(calls, data.Tool)
			if !ok || data.Failed {
				continue
			}
			if in, err := read(raw); err == nil {
				m.notes = apply(m.notes, in, entry.At)
				m.changed = entry.At
			}
		}
	}
	return m, nil
}

// read checks the input against the schema and reads it.
func read(raw json.RawMessage) (input, error) {
	var in input
	if err := noteSchema.Check(raw); err != nil {
		return in, err
	}
	err := json.Unmarshal(raw, &in)
	return in, err
}

// apply is the notes with the input set at: the key's note removed, then, for a text, set anew last.
func apply(notes []Note, in input, at time.Time) []Note {
	notes = slices.DeleteFunc(slices.Clone(notes), func(n Note) bool { return n.Key == in.Key })
	if in.Text != "" {
		notes = append(notes, Note{Key: in.Key, Text: in.Text, At: at})
	}
	return notes
}

// sizeOf is how many characters the notes count toward the bound.
func sizeOf(notes []Note) int {
	n := 0
	for _, note := range notes {
		n += note.size()
	}
	return n
}

// Notes are the notes, in the order they were set.
func (m *Memory) Notes() []Note {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.notes)
}

// now is the clock of a note set by the tool; a test sets its own.
var now = time.Now

// Tool is remember on the memory: its schema, and its Run, which sets the note in the memory, so that
// a later call of the same call of the model sees it. The note is kept by its call's entries in the
// journal, which gradus writes.
func (m *Memory) Tool() provider.Tool {
	return provider.Tool{
		Name:        Name,
		Description: description,
		Schema:      compactSchema,
		Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			in, err := read(raw)
			if err != nil {
				return "No note is set: " + err.Error() + ".", true
			}
			return m.set(in)
		},
	}
}

// set sets the note the input gives, and says what the memory holds then, or why it was refused.
func (m *Memory) set(in input) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if in.Text == "" && !slices.ContainsFunc(m.notes, func(n Note) bool { return n.Key == in.Key }) {
		return fmt.Sprintf("No note is removed: the memory has no note %s. %s", plain(in.Key), m.holds()), true
	}
	at := now()
	next := apply(m.notes, in, at)
	if size := sizeOf(next); size > Bound {
		return fmt.Sprintf("No note is set: with it the memory would hold %d characters, more than its %d. %s",
			size, Bound, m.holds()), true
	}
	before := "Before this it held no note set."
	if !m.changed.IsZero() {
		before = "Before this it was changed at " + m.changed.Format(provider.TimeLayout) + "."
	}
	done := "set"
	if in.Text == "" {
		done = "removed"
	}
	m.notes, m.changed = next, at
	return fmt.Sprintf("The note %s is %s. The memory holds %d of its %d characters, in %d notes. %s From the next "+
		"lesson's opening on, gradus gives it with this change after the course's opening.",
		plain(in.Key), done, sizeOf(m.notes), Bound, len(m.notes), before), false
}

// holds says how many characters the memory holds, of its bound, and the size of each note, by its
// key; m's lock is held.
func (m *Memory) holds() string {
	if len(m.notes) == 0 {
		return "It holds no note."
	}
	sizes := make([]string, len(m.notes))
	for i, n := range m.notes {
		sizes[i] = fmt.Sprintf("%s %d", plain(n.Key), n.size())
	}
	return fmt.Sprintf("It holds %d of its %d characters, in %d notes, by key and size: %s.",
		sizeOf(m.notes), Bound, len(m.notes), strings.Join(sizes, ", "))
}

// Say is the memory as gradus gives it after the course's opening, as the journal held it when
// the current lesson opened (entry 43): one note a line, as JSON, with its key, its text and when it
// was set; with none, that it holds none, and that the search finds the learner's words of the
// lessons the conversation does not give.
func (m *Memory) Say() string {
	notes := m.Notes()
	if len(notes) == 0 {
		return "The course's memory, your notes of remember, held no note when the current lesson opened. " +
			"search_journal finds the learner's words of the lessons the conversation does not give."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "The course's memory, your notes of remember, as it stood when the current lesson opened: %d of "+
		"its %d characters, one note a line, as JSON — its key, its text and when it was set. A note set since is "+
		"among the current lesson's turns.", sizeOf(notes), Bound)
	for _, n := range notes {
		b.WriteString("\n")
		b.WriteString(plain(struct {
			Key  string `json:"key"`
			Text string `json:"text"`
			At   string `json:"at"`
		}{n.Key, n.Text, n.At.Format(provider.TimeLayout)}))
	}
	return b.String()
}

// plain is v as JSON for the model to read: <, > and & as they are.
func plain(v any) string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(v)
	return strings.TrimSuffix(out.String(), "\n")
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}
