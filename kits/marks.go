package kits

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/disk"
)

// MarksFile is the file of the marks of the kits of the learner's own that they confirmed
// (DECISIONS.md, entry 45), in the folder of courses, beside the kits' folder and outside every kit's,
// so that no kit confirms itself. gradus alone writes it, on the learner's action (Registry.Confirm).
const MarksFile = "kits.json"

// marks are what MarksFile holds, by the ids of the kits inside gradus:
//
//	{"kits": {"own-haskell": {
//	  "hash": "9f86…", "confirmedAt": "2026-12-22T10:00:00Z", "files": {"kit.yaml": "2c26…", …},
//	  "example": {"outcome": "failed", "code": 1, "at": "2026-12-22T10:06:00Z"},
//	  "previous": {"hash": …}}}}
type marks struct {
	Kits map[string]mark `json:"kits"`
}

// set puts the mark in the place of the kit's, nil for none.
func (m *marks) set(id string, to *mark) {
	if to == nil {
		delete(m.Kits, id)
		return
	}
	if m.Kits == nil {
		m.Kits = map[string]mark{}
	}
	m.Kits[id] = *to
}

// has says whether there is a mark of the kit with the id.
func (m marks) has(id string) bool {
	_, found := m.Kits[id]
	return found
}

// mark is a confirmation: the hash of the files the learner confirmed, when, and the sha256 of each of
// them by its path, by which the next confirmation says what changed since; how the example of these
// very files ended, once it has run (Registry.Checked); and the mark of the
// version kept to be put back, if the learner had confirmed that one. The mark confirms nothing of it
// where it lies, and may outlive it.
type mark struct {
	Hash        string            `json:"hash"`
	ConfirmedAt time.Time         `json:"confirmedAt"`
	Files       map[string]string `json:"files"`
	Example     *Checked          `json:"example,omitempty"`
	Previous    *mark             `json:"previous,omitempty"`
}

// of is the confirmation of the files with the hash, that of the kit or of its earlier version, alone;
// nil if the mark holds none.
func (m mark) of(hash string) *mark {
	switch {
	case hash == "":
		return nil
	case m.Hash == hash:
		m.Previous = nil
		return &m
	case m.Previous != nil && m.Previous.Hash == hash:
		return m.Previous
	}
	return nil
}

var hexHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

// loadMarks reads the marks at the path, strictly, since what it misreads would confirm a kit: none,
// and no error, where there is no such file.
func loadMarks(path string) (marks, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return marks{}, nil
	}
	if err != nil {
		return marks{}, err
	}
	if !info.Mode().IsRegular() {
		return marks{}, errors.New("it is not a file")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return marks{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	var m marks
	if err := decoder.Decode(&m); err != nil {
		return marks{}, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return marks{}, errors.New("something follows the marks")
	}
	for id, mark := range m.Kits {
		earlier := mark.Previous
		if !kitID.MatchString(id) || !strings.HasPrefix(id, ownPrefix) || !hexHash.MatchString(mark.Hash) || !mark.Example.valid() ||
			earlier != nil && (!hexHash.MatchString(earlier.Hash) || earlier.Previous != nil || !earlier.Example.valid()) {
			return marks{}, fmt.Errorf("the mark of %q is not one of gradus's", id)
		}
	}
	return m, nil
}

// The refusals of a confirmation.
var (
	// ErrNoOwn is a confirmation of a kit the learner's folder does not hold.
	ErrNoOwn = errors.New("there is no such kit of the learner's own")
	// ErrUnreadable is a confirmation of a kit gradus cannot read, which there is nothing to confirm of.
	ErrUnreadable = errors.New("the kit cannot be read")
	// ErrAnotherHash is a confirmation of files the folder holds no more.
	ErrAnotherHash = errors.New("the files of the kit are not the ones shown: they changed since")
)

// Confirm writes the mark that the learner confirmed the kit of their own with the id, whose files,
// as they were shown, have the hash, and gives the kit made of those files, which may be built and run
// from then on. A kit whose files have another hash by now is refused with ErrAnotherHash, one that
// cannot be read with ErrUnreadable, and one that is not there, a kit of the binary among them, with
// ErrNoOwn. A mark that could not be written is an error, and confirms nothing. Marks gradus could not
// read are written anew, with this one alone.
func (r *Registry) Confirm(id, hash string) (Kit, error) {
	name, ok := ownName(id)
	if r.folder == "" || !ok {
		return Kit{}, ErrNoOwn
	}
	s, release := r.hold(name)
	defer release()
	now, m := r.now()
	own, found := now.OwnKit(id)
	switch {
	case now.Fault != nil:
		return Kit{}, fmt.Errorf("%w: %w", ErrUnreadable, now.Fault)
	case !found:
		return Kit{}, ErrNoOwn
	case own.Err != nil:
		return Kit{}, fmt.Errorf("%w: %w", ErrUnreadable, own.Err)
	case own.Hash != hash:
		return Kit{}, ErrAnotherHash
	}
	return r.confirm(s, name, own, m)
}

// confirm writes the mark of the kit as it lies in the folder name, unless it is there already, m being
// the marks, and gives the kit confirmed.
func (r *Registry) confirm(s shelf, name string, own Own, m marks) (Kit, error) {
	undo, err := r.anew(s, name, &m)
	if err != nil {
		return Kit{}, err
	}
	was := m.Kits[own.ID]
	if was.Hash != own.Hash {
		earlier, _ := s.hash(path.Join(previousFolder, name))
		m.set(own.ID, r.markOf(own, was, earlier))
		if err := r.save(m); err != nil {
			undo()
			return Kit{}, err
		}
	}
	return r.usable(own), nil
}

// markOf is the mark of the version confirmed now, was being the kit's mark before, and earlier the
// hash of the version kept to be put back, "" for none.
func (r *Registry) markOf(own Own, was mark, earlier string) *mark {
	now := &mark{Hash: own.Hash, ConfirmedAt: r.clock().UTC(), Files: hashes(own.Files)}
	if earlier != own.Hash {
		now.Previous = was.of(earlier)
	}
	return now
}

// save writes the marks, a confirmation among them.
func (r *Registry) save(m marks) error {
	if err := r.write(m); err != nil {
		return fmt.Errorf("the confirmation could not be written: %w", err)
	}
	return nil
}

func (r *Registry) write(m marks) error {
	content, err := json.MarshalIndent(m, "", "  ")
	if err == nil && r.step != nil {
		err = r.step("mark")
	}
	if err == nil {
		err = disk.Replace(r.marksPath(), append(content, '\n'))
	}
	return err
}

// marksPath is the path of MarksFile, beside the folder of the kits.
func (r *Registry) marksPath() string {
	return filepath.Join(filepath.Dir(r.folder), MarksFile)
}

// hashes are the sha256 of each of the files, in hex, by its path.
func hashes(files []File) map[string]string {
	sums := make(map[string]string, len(files))
	for _, file := range files {
		sums[file.Path] = fileHash(file)
	}
	return sums
}

func fileHash(file File) string {
	sum := sha256.Sum256(file.Content)
	return hex.EncodeToString(sum[:])
}
