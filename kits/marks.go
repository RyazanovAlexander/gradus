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
//	  "hash": "9f86…", "confirmedAt": "2026-12-22T10:00:00Z", "files": {"kit.yaml": "2c26…", …}}}}
type marks struct {
	Kits map[string]mark `json:"kits"`
}

// mark is a confirmation: the hash of the files the learner confirmed, when, and the sha256 of each of
// them by its path, by which the next confirmation says what changed since.
type mark struct {
	Hash        string            `json:"hash"`
	ConfirmedAt time.Time         `json:"confirmedAt"`
	Files       map[string]string `json:"files"`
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
		if !kitID.MatchString(id) || !strings.HasPrefix(id, ownPrefix) || !hexHash.MatchString(mark.Hash) {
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
	if r.folder == "" || !strings.HasPrefix(id, ownPrefix) {
		return Kit{}, ErrNoOwn
	}
	r.confirming.Lock()
	defer r.confirming.Unlock()
	defer lockFolder(filepath.Dir(r.folder))()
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
	kit := own.Kit
	kit.Confirmed = own.Hash
	if m.Kits[id].Hash == own.Hash {
		return kit, nil
	}
	if m.Kits == nil {
		m.Kits = map[string]mark{}
	}
	m.Kits[id] = mark{Hash: own.Hash, ConfirmedAt: r.clock().UTC(), Files: hashes(own.Files)}
	content, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Kit{}, err
	}
	if err := disk.Replace(r.marksPath(), append(content, '\n')); err != nil {
		return Kit{}, fmt.Errorf("the confirmation could not be written: %w", err)
	}
	return kit, nil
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
