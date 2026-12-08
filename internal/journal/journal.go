// Package journal is the journal of a course, state/journal.jsonl in its folder: everything that
// happened in the course, the source of truth that the context of every call of the model is put
// together from and every projection is rebuilt from (DECISIONS.md, entries 28 and 30). It is only
// appended to: the package has no way to rewrite or delete an entry.
//
// The file is JSON Lines: one entry on each line, each line ended by a newline. An entry is an
// envelope that never changes, and data whose shape its type sets:
//
//	{"seq":1,"at":"2026-12-08T15:30:12.345+03:00","by":"learner","type":"course.created","data":{"request":"…"}}
//
// The fields of the envelope:
//   - seq is the entry's number in the journal: 1 for the first, one more for each next. It is the
//     id gradus gives the entry, and an entry refers to another by it: a call of a tool is known by
//     the seq of the entry that records it, and its result and the answer to its widget name that
//     seq.
//   - at is when the entry was written, in the learner's time zone, to the millisecond.
//   - by is whose it is: the learner's, the model's or gradus's.
//   - type is what happened, and data, an object, is what of it is kept. A new kind of event is a
//     new type with its own data; the envelope stays.
//
// A journal is read strictly: a line that is not a whole entry, numbered in order, fails the read
// with its number, since what follows it could not be trusted to be what happened.
package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"time"
)

// Author is whose an entry is.
type Author string

// The authors of an entry.
const (
	Learner Author = "learner"
	Model   Author = "model"
	Gradus  Author = "gradus"
)

func (a Author) valid() bool {
	return a == Learner || a == Model || a == Gradus
}

// Entry is one line of the journal.
type Entry struct {
	Seq  int64           `json:"seq"`
	At   time.Time       `json:"at"`
	By   Author          `json:"by"`
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// The modes of what the journal writes: the course is the learner's alone.
const (
	FileMode fs.FileMode = 0o600
	DirMode  fs.FileMode = 0o700
)

// Journal appends to the journal at its path. One Journal for one file in a process: it keeps the
// number of the last entry, and its appends are taken one at a time.
type Journal struct {
	path string
	now  func() time.Time

	mu   sync.Mutex
	last int64
	// broken is the failure of an append that may have left its line, whole or in part, in the
	// file: the number of the last entry is no longer known, so no entry follows until the journal
	// is opened again and read.
	broken error
}

// ErrBroken is the failure of an append after one that may have written part of its line.
var ErrBroken = errors.New("an earlier entry may be in the journal only in part: open it again")

// Create makes a new, empty journal at path, whose folder must exist. It fails if there is a file
// there already, so that no journal is ever cut short by a second Create.
func Create(path string) (*Journal, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, FileMode)
	if err != nil {
		return nil, fmt.Errorf("create the journal: %w", err)
	}
	if err := file.Close(); err != nil {
		return nil, fmt.Errorf("create the journal: %w", err)
	}
	return &Journal{path: path, now: time.Now}, nil
}

// Open reads the journal at path, which must be whole (Read), and returns it ready to be appended
// to after its last entry.
func Open(path string) (*Journal, error) {
	entries, err := Read(path)
	if err != nil {
		return nil, err
	}
	return &Journal{path: path, now: time.Now, last: int64(len(entries))}, nil
}

// Append writes an entry of the author, of the type, with data, which must marshal to a JSON
// object, at the end of the journal, and returns it with its number and time. The entry is on the
// disk when Append returns. Once an append has failed after it began to write, every later one
// fails with ErrBroken: the journal is opened again to go on.
func (j *Journal) Append(by Author, typ string, data any) (Entry, error) {
	if !by.valid() {
		return Entry{}, fmt.Errorf("append to the journal: %q is no author", by)
	}
	if typ == "" {
		return Entry{}, errors.New("append to the journal: an entry has a type")
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return Entry{}, fmt.Errorf("append to the journal: %w", err)
	}
	if !bytes.HasPrefix(raw, []byte("{")) {
		return Entry{}, fmt.Errorf("append to the journal: the data of %s is not an object: %s", typ, raw)
	}

	j.mu.Lock()
	defer j.mu.Unlock()
	if j.broken != nil {
		return Entry{}, fmt.Errorf("append to the journal: %w (%w)", ErrBroken, j.broken)
	}
	entry := Entry{Seq: j.last + 1, At: j.now().Truncate(time.Millisecond), By: by, Type: typ, Data: raw}
	line, err := json.Marshal(entry)
	if err != nil {
		return Entry{}, fmt.Errorf("append to the journal: %w", err)
	}
	if began, err := appendLine(j.path, append(line, '\n')); err != nil {
		if began {
			j.broken = err
		}
		return Entry{}, fmt.Errorf("append to the journal: %w", err)
	}
	j.last = entry.Seq
	return entry, nil
}

// syncFile waits for the disk; a variable, so that a test can make it fail.
var syncFile = (*os.File).Sync

// appendLine writes the line at the end of the file in one write and waits for the disk. The file
// is opened only to append: nothing before its end can be written over. began says whether the
// write was tried, so that a failure may have left the line, or part of it, in the file.
func appendLine(path string, line []byte) (began bool, err error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return false, err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()
	if _, err := file.Write(line); err != nil {
		return true, err
	}
	return true, syncFile(file)
}

// Read returns the entries of the journal at path, in order. It fails on a line that is not a
// whole entry — not JSON, not numbered next, of no known author, with no type, time or object of
// data, or not ended by a newline — and says which.
func Read(path string) ([]Entry, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	if len(content) == 0 {
		return nil, nil
	}
	lines := bytes.Split(content, []byte("\n"))
	if last := lines[len(lines)-1]; len(last) != 0 {
		return nil, fmt.Errorf("read the journal %s: line %d is not ended by a newline: it was cut off", path, len(lines))
	}
	return parse(path, lines[:len(lines)-1])
}

// ReadThrough returns the entries of the journal at path up to the one numbered seq, in order, read
// as strictly as Read reads them. What follows that entry is not read at all: a process that does
// not append to the journal reads it while gradus may, so its last line may be half written, while
// the lines up to an entry gradus wrote before are whole. It fails if the journal has no entry
// numbered seq.
func ReadThrough(path string, seq int64) ([]Entry, error) {
	if seq < 1 {
		return nil, fmt.Errorf("read the journal %s: there is no entry %d", path, seq)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	// The first seq lines are whole when a newline ends each: then there are seq+1 parts.
	lines := bytes.SplitN(content, []byte("\n"), int(seq)+1)
	if int64(len(lines)) <= seq {
		return nil, fmt.Errorf("read the journal %s: there is no entry %d, the journal holds fewer whole lines", path, seq)
	}
	return parse(path, lines[:seq])
}

// parse reads each line, numbered from 1, as an entry numbered so.
func parse(path string, lines [][]byte) ([]Entry, error) {
	entries := make([]Entry, 0, len(lines))
	for i, line := range lines {
		number := i + 1
		var entry Entry
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&entry); err != nil {
			return nil, fmt.Errorf("read the journal %s: line %d: %w", path, number, err)
		}
		// More would take a closing brace or bracket for the end of the line: what follows the entry
		// is looked at itself.
		if len(bytes.TrimSpace(line[decoder.InputOffset():])) != 0 {
			return nil, fmt.Errorf("read the journal %s: line %d holds more than one entry", path, number)
		}
		if err := check(entry, int64(number)); err != nil {
			return nil, fmt.Errorf("read the journal %s: line %d: %w", path, number, err)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func check(entry Entry, seq int64) error {
	switch {
	case entry.Seq != seq:
		return fmt.Errorf("its number is %d, want %d", entry.Seq, seq)
	case entry.At.IsZero():
		return errors.New("it has no time")
	case !entry.By.valid():
		return fmt.Errorf("%q is no author", entry.By)
	case entry.Type == "":
		return errors.New("it has no type")
	case !bytes.HasPrefix(entry.Data, []byte("{")):
		return errors.New("its data is not an object")
	}
	return nil
}
