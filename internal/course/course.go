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
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/disk"
	"github.com/RyazanovAlexander/gradus/internal/finish"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/route"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// The types of the learner's entries that this package writes and reads.
const (
	// TypeCreated is the first entry of every journal, the learner's: the course created, with its
	// request.
	TypeCreated = "course.created"
	// TypeMessage is a message the learner sent the tutor in the course's chat.
	TypeMessage = "message.sent"
)

// Created is the data of TypeCreated.
type Created struct {
	Request string `json:"request"`
}

// Message is the data of TypeMessage.
type Message struct {
	Text string `json:"text"`
}

// MaxRequest is the longest request, in bytes, a course is created with: a request says what and
// why, and a text longer than this is no request. MaxMessage is the same bound for a message of
// the chat.
const (
	MaxRequest = 16 << 10
	MaxMessage = MaxRequest
)

// The errors of the store and of CheckMessage.
var (
	ErrNoRequest   = errors.New("a course is created with a request, and it is empty")
	ErrLongRequest = fmt.Errorf("the request is longer than %d bytes", MaxRequest)
	ErrNoMessage   = errors.New("the message is empty")
	ErrLongMessage = fmt.Errorf("the message is longer than %d bytes", MaxMessage)
	ErrNotFound    = errors.New("there is no such course")
	// ErrElsewhere is a course another gradus has taken (Store.Take).
	ErrElsewhere = errors.New("another gradus running on this computer is using this course: go on there, or stop it and try again")
)

// CheckMessage trims a message of the learner of spaces, and refuses an empty one or one longer
// than MaxMessage.
func CheckMessage(text string) (string, error) {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return "", ErrNoMessage
	case len(text) > MaxMessage:
		return "", ErrLongMessage
	}
	return text, nil
}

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
//
// It keeps one journal.Journal for each course it has appended to: a Journal knows the number of
// its last entry, and two of them over one file would give two entries the same number. So that
// another gradus over the same folder of courses gives none either, the store takes a course before
// it first writes into it, and keeps it until Close or the end of the process (Take). A course's
// journal is read and appended to under a lock of the course, so that a read never sees a line
// half written by this gradus; one half written by another is a last line cut off, which is passed
// over.
type Store struct {
	dir  string
	now  func() time.Time
	tail func() string
	logf func(format string, args ...any)

	mu      sync.Mutex
	courses map[string]*held
	closed  bool
}

// held is what the store keeps of a course: its lock, what lets the course go to another gradus once
// this one has taken it, nil before, and its journal once it is open.
type held struct {
	mu      sync.RWMutex
	release func()
	journal *journal.Journal
}

// NewStore is the store of the courses in dir.
func NewStore(dir string) *Store {
	return &Store{dir: dir, now: time.Now, tail: randomTail, logf: log.Printf, courses: map[string]*held{}}
}

// Dir is the folder of courses.
func (s *Store) Dir() string {
	return s.dir
}

func randomTail() string {
	return strings.ToLower(rand.Text()[:4])
}

// held is what the store keeps of the course with the id, or false for no course. It keeps
// nothing for an id that names no course, so that ids asked for in vain take no memory.
func (s *Store) held(id string) (*held, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if h, ok := s.courses[id]; ok {
		return h, true
	}
	if !idPattern.MatchString(id) {
		return nil, false
	}
	// Only a journal that is not there makes no course: one that cannot be looked at, for its
	// folder's mode say, is a course whose journal cannot be read, and reading it says why.
	if _, err := os.Stat(s.journalPath(id)); errors.Is(err, fs.ErrNotExist) {
		return nil, false
	}
	h := &held{}
	s.courses[id] = h
	return h, true
}

// errClosed is a course asked for once the store was closed.
var errClosed = errors.New("gradus is stopping: nothing more is written into the courses")

// Take takes the course with the id for this gradus, and says whether it took it now rather than
// before: from then on, until Close or the end of the process, however it ends, no other gradus over
// the same folder of courses writes into it (DECISIONS.md, entry 30). A course another gradus has is
// ErrElsewhere, and one that is not there ErrNotFound. Reading a course takes nothing: whoever read it
// before it was taken reads it again, since another gradus may have written since.
//
// The lock is of the course's folder, by disk.LockFolder, and is none where the system has none.
func (s *Store) Take(id string) (bool, error) {
	h, ok := s.held(id)
	if !ok {
		return false, ErrNotFound
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return s.take(id, h)
}

// take is Take of the course the store keeps as h, whose lock is held.
func (s *Store) take(id string, h *held) (bool, error) {
	if h.release != nil {
		return false, nil
	}
	if err := s.lock(id, h); err != nil {
		return false, err
	}
	// Another gradus may have deleted the course: a folder that is not there is locked by nobody.
	if _, err := os.Stat(s.journalPath(id)); errors.Is(err, fs.ErrNotExist) {
		h.letGo()
		return false, ErrNotFound
	}
	return true, nil
}

// lock locks the course's folder for h, whose lock is held, whether or not its journal is there.
func (s *Store) lock(id string, h *held) error {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return errClosed
	}
	release, free := disk.LockFolder(s.Folder(id), false)
	if !free {
		return ErrElsewhere
	}
	h.release = release
	return nil
}

// letGo lets the course go, and forgets its journal, which another gradus may append to from then on;
// h's lock is held.
func (h *held) letGo() {
	if h.release != nil {
		h.release()
	}
	h.release, h.journal = nil, nil
}

// Close lets every course go to another gradus, once those who write into them have ended: nothing is
// written into a course after it. The end of the process does the same.
func (s *Store) Close() {
	s.mu.Lock()
	s.closed = true
	all := make([]*held, 0, len(s.courses))
	for _, h := range s.courses {
		all = append(all, h)
	}
	s.mu.Unlock()
	for _, h := range all {
		h.mu.Lock()
		h.letGo()
		h.mu.Unlock()
	}
}

// Has says whether there is a course with the id.
func (s *Store) Has(id string) bool {
	_, ok := s.held(id)
	return ok
}

func (s *Store) journalPath(id string) string {
	return JournalPath(s.Folder(id))
}

// Folder is the folder of the course with the id, whether or not there is one.
func (s *Store) Folder(id string) string {
	return filepath.Join(s.dir, id)
}

// JournalPath is the journal in the course's folder, state/journal.jsonl.
func JournalPath(folder string) string {
	return filepath.Join(folder, stateDir, journalFile)
}

// WorkspacePath is the course's workspace/, in its folder: the files of its lessons, which the
// learner opens in their editor and the model's tools of execution reach (DECISIONS.md, entry 31).
// It is made by the first lesson.
func WorkspacePath(folder string) string {
	return filepath.Join(folder, "workspace")
}

// Create makes a course with the request: its folder, its state/ and its journal, whose first
// entry is the request, the learner's. The request is trimmed of spaces; an empty one, or one
// longer than MaxRequest, is refused. The course is this gradus's from the start (Take).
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
	// Nobody has the folder just made, whose journal is not there yet.
	made := &held{}
	if err := s.lock(id, made); err != nil {
		_ = os.Remove(folder)
		return Course{}, err
	}
	j, entry, err := start(folder, request)
	if err != nil {
		defer made.letGo()
		// The folder is the one just made. It goes while its journal holds nothing; a journal the
		// failed append left a line in stays, since no entry of a journal is ever deleted.
		if empty(s.journalPath(id)) {
			_ = os.RemoveAll(folder)
		}
		return Course{}, err
	}
	// Its journal is kept for the appends to come. The course is new, but its id may be guessed before
	// Create returns: an append by it was ErrElsewhere, since the folder is locked already.
	if h, ok := s.held(id); ok {
		h.mu.Lock()
		h.release, h.journal = made.release, j
		h.mu.Unlock()
	} else {
		made.letGo()
	}
	return Course{ID: id, Name: request, Created: entry.At}, nil
}

// Delete erases the course with the id from the disk: its folder, whole, with its journal and its
// workspace/ (DECISIONS.md, entry 37). The id is checked by its shape, so no folder outside the
// folder of courses is touched. workspace/ goes first and the journal last, so that an erasure that
// fails half-way most likely leaves the course listed, to be deleted again; a folder left with no
// journal is erased all the same. With no folder, the course is ErrNotFound; one another gradus has
// taken is ErrElsewhere, and nothing of it is erased. The course's lock is
// held over the erasure, and the store forgets the course only after it, so that no append or read
// runs meanwhile: one that waited for it finds no journal.
func (s *Store) Delete(id string) error {
	if !idPattern.MatchString(id) {
		return ErrNotFound
	}
	h, ok := s.held(id)
	if !ok {
		// What an erasure left with no journal, if anything.
		h = &held{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	defer func() {
		if _, err := os.Stat(s.journalPath(id)); !errors.Is(err, fs.ErrNotExist) {
			return
		}
		h.letGo()
		s.mu.Lock()
		if s.courses[id] == h {
			delete(s.courses, id)
		}
		s.mu.Unlock()
	}()
	folder := s.Folder(id)
	if _, err := os.Lstat(folder); errors.Is(err, fs.ErrNotExist) {
		return ErrNotFound
	}
	if h.release == nil {
		if err := s.lock(id, h); err != nil {
			return err
		}
	}
	for _, path := range []string{WorkspacePath(folder), folder} {
		if err := os.RemoveAll(path); err != nil {
			return fmt.Errorf("erase the course's folder: %w", err)
		}
	}
	return nil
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
func start(folder, request string) (*journal.Journal, journal.Entry, error) {
	state := filepath.Join(folder, stateDir)
	if err := os.Mkdir(state, journal.DirMode); err != nil {
		return nil, journal.Entry{}, fmt.Errorf("create the state of a course: %w", err)
	}
	j, err := journal.Create(filepath.Join(state, journalFile))
	if err != nil {
		return nil, journal.Entry{}, err
	}
	entry, err := j.Append(journal.Learner, TypeCreated, Created{Request: request})
	return j, entry, err
}

// Get reads the course with the id from its journal. A course that is not there, or an id that
// names none, is ErrNotFound; a journal that cannot be read is its own error.
func (s *Store) Get(id string) (Course, error) {
	entries, err := s.Entries(id)
	if err != nil {
		return Course{}, err
	}
	return courseOf(id, entries)
}

// courseOf is the course with the id as its journal's entries tell it.
func courseOf(id string, entries []journal.Entry) (Course, error) {
	if len(entries) == 0 || entries[0].Type != TypeCreated {
		return Course{}, fmt.Errorf("the journal of the course %s does not begin with %s", id, TypeCreated)
	}
	var created Created
	if err := json.Unmarshal(entries[0].Data, &created); err != nil {
		return Course{}, fmt.Errorf("the journal of the course %s: %w", id, err)
	}
	// The course's name is the subject of its goal, of the draft confirmed last or else of the
	// latest one; until the model drafts a goal, it is the request (entry 28).
	widgets, err := widget.Read(entries)
	if err != nil {
		return Course{}, fmt.Errorf("the journal of the course %s: %w", id, err)
	}
	name, ok := widgets.Name()
	if !ok {
		name = created.Request
	}
	return Course{ID: id, Name: name, Created: entries[0].At}, nil
}

// Listed is what the list of courses shows of a course: the course, when its journal was last
// appended to, whether its route has a node, so that it opens its page and not its chat
// (DECISIONS.md, entry 32), the title of the current node — that of the open lesson —, empty with
// none open, whether a lesson was ever opened, and when the learner confirmed the finish of the goal
// confirmed last, omitted while it has none (entry 34). A course whose journal cannot be read is
// listed all the same, Broken, by its id and with the time of its creation the id says: it is not
// hidden, and opened, it shows what is wrong.
type Listed struct {
	Course
	Changed  time.Time  `json:"changed"`
	Routed   bool       `json:"routed"`
	Current  string     `json:"current,omitempty"`
	Begun    bool       `json:"begun"`
	Finished *time.Time `json:"finished,omitempty"`
	Broken   bool       `json:"broken,omitempty"`
}

// List is every course in the folder of courses: those changed last first, then those created last,
// and those whose journal cannot be read after the rest. A folder of another name, or with no
// journal, is no course; nor is one whose journal has no entry yet, a course Create is still making.
// With no folder of courses yet there are none, and the folder is not made.
//
// Each course is read from its journal whole, as Get reads it: a learner's courses are a few, and
// the list is read when a page asks for it, not on a timer. Should their journals grow large, what
// the list shows can be kept by the store as it appends.
func (s *Store) List() ([]Listed, error) {
	dirs, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []Listed{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the folder of courses: %w", err)
	}
	out := []Listed{}
	for _, dir := range dirs {
		id := dir.Name()
		if !dir.IsDir() || !idPattern.MatchString(id) {
			continue
		}
		entries, err := s.Entries(id)
		if errors.Is(err, ErrNotFound) || (err == nil && len(entries) == 0) {
			continue
		}
		out = append(out, listed(id, entries, err))
	}
	slices.SortFunc(out, func(a, b Listed) int {
		switch {
		case a.Broken && !b.Broken:
			return 1
		case b.Broken && !a.Broken:
			return -1
		case !a.Changed.Equal(b.Changed):
			return b.Changed.Compare(a.Changed)
		case !a.Created.Equal(b.Created):
			return b.Created.Compare(a.Created)
		}
		return strings.Compare(b.ID, a.ID)
	})
	return out, nil
}

// listedOf is the course as the list shows it, from its journal's entries, its route, its lessons
// and its finish, which the same entries give.
func listedOf(got Course, entries []journal.Entry, graph *route.Graph, lessons *lesson.Lessons, finishes *finish.Finishes) Listed {
	nodes := graph.Nodes()
	out := Listed{Course: got, Changed: entries[len(entries)-1].At, Routed: len(nodes) > 0, Begun: lessons.Begun()}
	if open, ok := lessons.Open(); ok {
		// The open lesson's node is in the route: a lesson whose node is removed is closed.
		i := slices.IndexFunc(nodes, func(n route.Node) bool { return n.Key == open.Node })
		out.Current = nodes[i].Title
	}
	if done, ok := finishes.Reached(); ok {
		out.Finished = &done.At
	}
	return out
}

// listed is the course with the id as the list shows it, from its journal's entries, or from the
// error of reading them.
func listed(id string, entries []journal.Entry, err error) Listed {
	if err == nil {
		var got Course
		if got, err = courseOf(id, entries); err == nil {
			var graph *route.Graph
			if graph, err = route.Read(entries); err == nil {
				var lessons *lesson.Lessons
				if lessons, err = lesson.Read(entries, graph); err == nil {
					var finishes *finish.Finishes
					if finishes, err = finish.Read(entries); err == nil {
						return listedOf(got, entries, graph, lessons, finishes)
					}
				}
			}
		}
	}
	// The id matched idPattern, so it begins with the time it was created at.
	created, _ := time.ParseInLocation(idLayout, id[:len(idLayout)], time.Local)
	return Listed{Course: Course{ID: id, Name: id, Created: created}, Changed: created, Broken: true}
}

// Entries are the entries of the journal of the course with the id, in order, read strictly
// (journal.Read). A course that is not there, or an id that names none, is ErrNotFound.
func (s *Store) Entries(id string) ([]journal.Entry, error) {
	h, ok := s.held(id)
	if !ok {
		return nil, ErrNotFound
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	entries, err := journal.Read(s.journalPath(id))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	return entries, err
}

// Append writes an entry at the end of the journal of the course with the id, as journal.Append
// does, and returns it; a course that is not there is ErrNotFound, and one another gradus has taken
// ErrElsewhere: the first append takes it (Take). The journal is opened, and so
// read, by the first append of the process. An append that fails lets it go: the next one opens it
// again and goes on after what is in the file, whatever the failure left there, or fails to read
// it and says so. A last line cut off, which the journal sets aside as it is opened, is said in
// gradus's log, once.
func (s *Store) Append(id string, by journal.Author, typ string, data any) (journal.Entry, error) {
	h, ok := s.held(id)
	if !ok {
		return journal.Entry{}, ErrNotFound
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, err := s.take(id, h); err != nil {
		return journal.Entry{}, err
	}
	if h.journal == nil {
		j, err := journal.Open(s.journalPath(id))
		if errors.Is(err, fs.ErrNotExist) {
			return journal.Entry{}, ErrNotFound
		}
		if err != nil {
			return journal.Entry{}, err
		}
		if aside, ok := j.Aside(); ok {
			s.logf("gradus: the journal of the course %s: line %d was cut off; entry %d sets it aside, and it stays in the file",
				id, aside.Line, aside.Entry.Seq)
		}
		h.journal = j
	}
	entry, err := h.journal.Append(by, typ, data)
	if err != nil {
		h.journal = nil
	}
	return entry, err
}
