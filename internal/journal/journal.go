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
// with its number, since what follows it could not be trusted to be what happened. One line is set
// aside instead (DECISIONS.md, entry 30): the last one, when no newline ends it — an append cut off
// by a crash of gradus or of the machine, or by a disk that failed during its write. Read passes it
// over; Open, before the journal goes on, appends in one write a newline that ends it and an entry
// of gradus's, TypeSetAside, that names where it begins and how long it is. The line stays in the
// file, and from then on it is read as set aside by the entry right after it; that entry, if its
// own newline was cut off, is set aside in turn the same way. A line that is no entry anywhere
// else, with no such entry after it, still fails the read.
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

// TypeSetAside is gradus's entry that sets aside the line before it, which was cut off: Open
// writes it when the journal's last line is not ended by a newline.
const TypeSetAside = "line.set_aside"

// SetAside is the data of TypeSetAside: where the line set aside begins, in bytes from the start of
// the file, and how many bytes it holds, the newline Open wrote after it not counted.
type SetAside struct {
	Offset int64 `json:"offset"`
	Bytes  int64 `json:"bytes"`
}

// Aside is the line cut off that Open set aside: its number in the file, from 1, and the entry
// that sets it aside.
type Aside struct {
	Line  int
	Entry Entry
}

// The modes of what the journal writes: the course is the learner's alone.
const (
	FileMode fs.FileMode = 0o600
	DirMode  fs.FileMode = 0o700
)

// Journal appends to the journal at its path. One Journal for one file: it keeps the
// number of the last entry, and its appends are taken one at a time. Who opens it sees that no other
// process does (course.Store.Take).
type Journal struct {
	path string
	now  func() time.Time

	mu   sync.Mutex
	last int64
	// broken is the failure of an append that may have left its line, whole or in part, in the
	// file: the number of the last entry is no longer known, so no entry follows until the journal
	// is opened again and read.
	broken error
	// aside is the line cut off that Open set aside, if it did.
	aside *Aside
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

// Open reads the journal at path, as strictly as Read reads it, and returns it ready to be appended
// to after its last entry. If its last line was cut off, Open sets it aside first: it appends a
// newline and an entry of gradus's, TypeSetAside, in one write, and Aside says so. A journal whose
// line it cannot set aside is not opened.
func Open(path string) (*Journal, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	entries, tail, err := readAll(path, content)
	if err != nil {
		return nil, err
	}
	j := &Journal{path: path, now: time.Now, last: int64(len(entries))}
	if tail == nil {
		return j, nil
	}
	data, err := json.Marshal(SetAside{Offset: tail.offset, Bytes: int64(len(tail.text))})
	if err != nil {
		return nil, err
	}
	entry, err := j.write(Gradus, TypeSetAside, data, true)
	if err != nil {
		return nil, fmt.Errorf("set aside line %d of the journal %s, which was cut off: %w", tail.number, path, err)
	}
	j.aside = &Aside{Line: tail.number, Entry: entry}
	return j, nil
}

// Aside is the line cut off that Open set aside, if it did.
func (j *Journal) Aside() (Aside, bool) {
	if j.aside == nil {
		return Aside{}, false
	}
	return *j.aside, true
}

// Append writes an entry of the author, of the type, with data, which must marshal to a JSON
// object, at the end of the journal, and returns it with its number and time. The entry is on the
// disk when Append returns. Once an append has failed after it began to write, every later one
// fails with ErrBroken: the journal is opened again to go on.
func (j *Journal) Append(by Author, typ string, data any) (Entry, error) {
	if !by.valid() {
		return Entry{}, fmt.Errorf("append to the journal: %q is no author", by)
	}
	switch typ {
	case "":
		return Entry{}, errors.New("append to the journal: an entry has a type")
	case TypeSetAside:
		return Entry{}, errors.New("append to the journal: only Open sets a line aside")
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
	entry, err := j.write(by, typ, raw, false)
	if err != nil {
		return Entry{}, fmt.Errorf("append to the journal: %w", err)
	}
	return entry, nil
}

// write writes the entry numbered next, with the data, at the end of the journal, after a newline
// that ends the line before it if end says so, and counts it. A failure after the write began
// breaks the journal.
func (j *Journal) write(by Author, typ string, data json.RawMessage, end bool) (Entry, error) {
	entry := Entry{Seq: j.last + 1, At: j.now().Truncate(time.Millisecond), By: by, Type: typ, Data: data}
	line, err := json.Marshal(entry)
	if err != nil {
		return Entry{}, err
	}
	if end {
		line = append([]byte("\n"), line...)
	}
	if began, err := appendLine(j.path, append(line, '\n')); err != nil {
		if began {
			j.broken = err
		}
		return Entry{}, err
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
// data — and says which. Two kinds of line are passed over: the last one when no newline ends it,
// which was cut off, if a whole entry comes before it; and one that the entry right after it, of
// gradus's, sets aside (TypeSetAside), even when that entry is the last line, cut off before its
// newline. An entry that sets aside no such line fails the read.
func Read(path string) ([]Entry, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	entries, _, err := readAll(path, content)
	return entries, err
}

// readAll reads every entry of the content, and gives the last line too if it was cut off.
func readAll(path string, content []byte) ([]Entry, *line, error) {
	whole, tail := split(content)
	entries, err := parse(path, whole, tail, 0)
	switch {
	case err != nil:
		return nil, nil, err
	case tail != nil && len(entries) == 0:
		// A journal begins with the course created: with no entry whole, there is no course to go on.
		return nil, nil, fmt.Errorf("read the journal %s: line %d is not ended by a newline: it was cut off, and no entry is whole before it", path, tail.number)
	}
	return entries, tail, nil
}

// ReadThrough returns the entries of the journal at path up to the one numbered seq, in order, read
// as strictly as Read reads them. What follows that entry is not read: a process that does not
// append to the journal reads it while gradus may, so its last line may be half written, while the
// lines up to an entry gradus wrote before are whole. It fails if the journal has no entry numbered
// seq.
func ReadThrough(path string, seq int64) ([]Entry, error) {
	if seq < 1 {
		return nil, fmt.Errorf("read the journal %s: there is no entry %d", path, seq)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	whole, _ := split(content)
	entries, err := parse(path, whole, nil, seq)
	if err != nil {
		return nil, err
	}
	if int64(len(entries)) < seq {
		return nil, fmt.Errorf("read the journal %s: there is no entry %d, the journal holds fewer whole lines", path, seq)
	}
	return entries, nil
}

// line is a line of the journal: its bytes, its newline not among them, where it begins in the
// file, and its number in the file, from 1.
type line struct {
	text   []byte
	offset int64
	number int
}

// split cuts the content into the lines that a newline ends, and the last one if none ends it.
func split(content []byte) (whole []line, tail *line) {
	offset := 0
	for number := 1; offset < len(content); number++ {
		end := bytes.IndexByte(content[offset:], '\n')
		if end < 0 {
			return whole, &line{text: content[offset:], offset: int64(offset), number: number}
		}
		whole = append(whole, line{text: content[offset : offset+end], offset: int64(offset), number: number})
		offset += end + 1
	}
	return whole, nil
}

// parse reads the whole lines as entries numbered from 1, but a line that the next one sets aside,
// up to the entry numbered through, or all of them with through 0. The tail, the last line if it
// was cut off, is read only as what may set aside the whole line before it.
func parse(path string, whole []line, tail *line, through int64) ([]Entry, error) {
	lines := whole
	if tail != nil {
		lines = append(whole[:len(whole):len(whole)], *tail)
	}
	var entries []Entry
	for i := 0; i < len(whole); i++ {
		seq := int64(len(entries)) + 1
		// An entry that sets a line aside is set aside in turn by the next one when its own newline
		// was cut off: each line passed over is set aside by the one right after it.
		aside := false
		for i+1 < len(lines) && setsAside(lines[i+1], lines[i], seq) {
			aside = true
			i++
		}
		if i == len(whole) {
			// The tail sets aside the line before it, and is cut off itself.
			break
		}
		entry, err := entryOf(lines[i], seq)
		if err != nil {
			return nil, fmt.Errorf("read the journal %s: line %d: %w", path, lines[i].number, err)
		}
		if entry.Type == TypeSetAside && !aside {
			return nil, fmt.Errorf("read the journal %s: line %d sets aside a line that is not the one before it", path, lines[i].number)
		}
		entries = append(entries, entry)
		if entry.Seq == through {
			break
		}
	}
	return entries, nil
}

// setsAside says whether the line is gradus's entry numbered seq that sets aside the line before it.
func setsAside(l, before line, seq int64) bool {
	if !bytes.Contains(l.text, []byte(TypeSetAside)) {
		return false
	}
	entry, err := entryOf(l, seq)
	if err != nil || entry.Type != TypeSetAside || entry.By != Gradus {
		return false
	}
	var data SetAside
	decoder := json.NewDecoder(bytes.NewReader(entry.Data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(&data) == nil && data.Bytes > 0 &&
		data.Offset == before.offset && data.Bytes == int64(len(before.text))
}

// entryOf reads the line as one whole entry numbered seq.
func entryOf(l line, seq int64) (Entry, error) {
	var entry Entry
	decoder := json.NewDecoder(bytes.NewReader(l.text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&entry); err != nil {
		return Entry{}, err
	}
	// More would take a closing brace or bracket for the end of the line: what follows the entry
	// is looked at itself.
	if len(bytes.TrimSpace(l.text[decoder.InputOffset():])) != 0 {
		return Entry{}, errors.New("it holds more than one entry")
	}
	if err := check(entry, seq); err != nil {
		return Entry{}, err
	}
	return entry, nil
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
