// Package course keeps the courses of the learner: one folder for each, under one folder of
// courses (DECISIONS.md, entries 28 and 30). A course's folder is named by the time it was created
// and four random characters, 2026-12-08-153012-k7f2, which is also its id; it holds state/, with
// the course's journal, and later workspace/, once the course has a task.
package course

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/journal"
)

// The types of the entries this package writes and reads.
const (
	// TypeCreated is the first entry of every journal, the learner's: the course created, with its
	// request.
	TypeCreated = "course.created"
)

// Created is the data of TypeCreated.
type Created struct {
	Request string `json:"request"`
}

// MaxRequest is the longest request, in bytes, a course is created with: a request says what and
// why, and a text longer than this is no request.
const MaxRequest = 16 << 10

// The errors of Create and Get.
var (
	ErrNoRequest   = errors.New("a course is created with a request, and it is empty")
	ErrLongRequest = fmt.Errorf("the request is longer than %d bytes", MaxRequest)
	ErrNotFound    = errors.New("there is no such course")
)

// The id of a course, the name of its folder: the date and time of its creation and a tail of four
// characters of base32, in lower case. A name of another shape names no course, so no id leads out
// of the folder of courses.
var idPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-\d{6}-[a-z2-7]{4}$`)

const idLayout = "2006-01-02-150405"

// How many tails a creation tries before it gives up: two courses in one second with the same
// tail are one in a million, so a third is a fault of the disk, not chance.
const attempts = 3

// The paths in a course's folder.
const (
	stateDir    = "state"
	journalFile = "journal.jsonl"
)

// Course is what the interface shows of a course.
type Course struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
}

// Store is the folder of courses. It makes the folder with the first course, not before.
type Store struct {
	dir  string
	now  func() time.Time
	tail func() string
}

// NewStore is the store of the courses in dir.
func NewStore(dir string) *Store {
	return &Store{dir: dir, now: time.Now, tail: randomTail}
}

// Dir is the folder of courses.
func (s *Store) Dir() string {
	return s.dir
}

func randomTail() string {
	return strings.ToLower(rand.Text()[:4])
}

// Create makes a course with the request: its folder, its state/ and its journal, whose first
// entry is the request, the learner's. The request is trimmed of spaces; an empty one, or one
// longer than MaxRequest, is refused.
func (s *Store) Create(request string) (Course, error) {
	request = strings.TrimSpace(request)
	switch {
	case request == "":
		return Course{}, ErrNoRequest
	case len(request) > MaxRequest:
		return Course{}, ErrLongRequest
	}
	if err := os.MkdirAll(s.dir, journal.DirMode); err != nil {
		return Course{}, fmt.Errorf("create the folder of courses: %w", err)
	}
	now := s.now()
	id, err := s.makeFolder(now)
	if err != nil {
		return Course{}, err
	}
	folder := filepath.Join(s.dir, id)
	entry, err := start(folder, request)
	if err != nil {
		// The folder is the one just made. It goes while its journal holds nothing; a journal the
		// failed append left a line in stays, since no entry of a journal is ever deleted.
		if empty(filepath.Join(folder, stateDir, journalFile)) {
			_ = os.RemoveAll(folder)
		}
		return Course{}, err
	}
	return Course{ID: id, Name: request, Created: entry.At}, nil
}

// empty says whether there is no file at path, or one with nothing in it.
func empty(path string) bool {
	info, err := os.Stat(path)
	return errors.Is(err, fs.ErrNotExist) || (err == nil && info.Size() == 0)
}

// makeFolder makes the course's folder, named by the time and a tail, and returns its name. A
// folder of that name already there is never taken: another tail is tried.
func (s *Store) makeFolder(now time.Time) (string, error) {
	var err error
	for range attempts {
		id := now.Format(idLayout) + "-" + s.tail()
		if err = os.Mkdir(filepath.Join(s.dir, id), journal.DirMode); err == nil {
			return id, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	return "", fmt.Errorf("create the folder of a course: %w", err)
}

// start makes state/ and the journal in the course's folder, and writes the course created.
func start(folder, request string) (journal.Entry, error) {
	state := filepath.Join(folder, stateDir)
	if err := os.Mkdir(state, journal.DirMode); err != nil {
		return journal.Entry{}, fmt.Errorf("create the state of a course: %w", err)
	}
	j, err := journal.Create(filepath.Join(state, journalFile))
	if err != nil {
		return journal.Entry{}, err
	}
	return j.Append(journal.Learner, TypeCreated, Created{Request: request})
}

// Get reads the course with the id from its journal. A course that is not there, or an id that
// names none, is ErrNotFound; a journal that cannot be read is its own error.
func (s *Store) Get(id string) (Course, error) {
	if !idPattern.MatchString(id) {
		return Course{}, ErrNotFound
	}
	entries, err := journal.Read(filepath.Join(s.dir, id, stateDir, journalFile))
	if errors.Is(err, fs.ErrNotExist) {
		return Course{}, ErrNotFound
	}
	if err != nil {
		return Course{}, err
	}
	if len(entries) == 0 || entries[0].Type != TypeCreated {
		return Course{}, fmt.Errorf("the journal of the course %s does not begin with %s", id, TypeCreated)
	}
	var created Created
	if err := json.Unmarshal(entries[0].Data, &created); err != nil {
		return Course{}, fmt.Errorf("the journal of the course %s: %w", id, err)
	}
	// Until the model drafts a goal, the course's name is its request (entry 28).
	return Course{ID: id, Name: created.Request, Created: entries[0].At}, nil
}
