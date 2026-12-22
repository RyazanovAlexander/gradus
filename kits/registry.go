package kits

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// OwnFolder is the folder of the learner's own kits in the folder of courses (DECISIONS.md, entry 45):
// a folder for each. A course's folder is named by its time, so none is taken for it.
func OwnFolder(courses string) string {
	return filepath.Join(courses, "kits")
}

// Registry is the kits gradus knows: those of the binary, and those of the learner's own, which it
// reads from their folder each time it is asked, so that one added, changed or removed is seen
// without a restart.
type Registry struct {
	builtin []Kit
	folder  string
	// home is what Kit.Home says of the kits of the folder.
	home  string
	logf  func(format string, args ...any)
	clock func() time.Time

	// confirming holds one action at a time that changes the marks or the learner's folder, from the
	// reading of them to their writing.
	confirming sync.Mutex
	// placing is held for writing while a version of a kit takes the place of another, and for reading
	// while the kits are read for anybody but that action, so that none finds the place empty. It is
	// taken after confirming, and nothing but the disk is waited for under either.
	placing sync.RWMutex
	// step is called before each thing that changes the learner's folder or the marks: a test's, which
	// stops gradus there or refuses it.
	step func(what string) error

	mu sync.Mutex
	// known are the learner's own kits as they were read last, by the names of their folders; the map
	// is never changed once it is here. A kit whose files have the same hash is not made anew.
	known map[string]Own
	// fault is why the folder could not be read last, and marksFault why the marks could not, as the log
	// was told.
	fault, marksFault string
}

// NewRegistry is the registry of the kits of the binary, builtin, and of those in the folder of the
// learner's own, OwnFolder; "" for none. The folder need not be there.
func NewRegistry(builtin []Kit, folder string) *Registry {
	return &Registry{builtin: builtin, folder: folder, home: homeOf(folder), logf: log.Printf, clock: time.Now}
}

// homeOf is eight digits of the hash of the real path of the folder, its links followed as they are now —
// what of it is not there yet has none —, so that two ways to write one folder give one home; "" for no
// folder.
func homeOf(folder string) string {
	if folder == "" {
		return ""
	}
	real, err := filepath.Abs(folder)
	if err != nil {
		real = filepath.Clean(folder)
	}
	for there, rest := real, ""; ; there, rest = filepath.Dir(there), filepath.Join(filepath.Base(there), rest) {
		if followed, err := filepath.EvalSymlinks(there); err == nil {
			real = filepath.Join(followed, rest)
			break
		}
		if there == filepath.Dir(there) {
			break
		}
	}
	sum := sha256.Sum256([]byte(real))
	return hex.EncodeToString(sum[:4])
}

// Snapshot is the kits as they were when the registry was asked. Whoever works with a kit — a call of
// the model, a build, a container — holds the one it began with: nothing changes in a snapshot, on
// the disk or in memory, and nobody changes anything in it.
type Snapshot struct {
	// Kits are the kits a course may take, in the order of their ids: those of the binary, and those of
	// the learner's own whose files, as they were read, are the very ones the learner confirmed. No
	// other is among them: nothing of it is built, run or told to the model (DECISIONS.md, entry 45).
	Kits []Kit
	// Own are the kits of the learner's own, whatever their state, in the order of their ids: for the
	// interface, which shows them to be confirmed. The Kit of none of them is Usable, one confirmed too.
	Own []Own
	// Fault is why the folder of the learner's own kits could not be read, nil if it was or is not
	// there. The kits of the binary are here all the same.
	Fault error
	// MarksFault is why the marks of the confirmations could not be read: then no kit of the learner's
	// own is confirmed. nil if they were or there are none.
	MarksFault error
	// files are the names in that folder of what is no folder, each passed over as a kit: a draft cannot
	// take the place of one.
	files []string
}

// Own is a kit of the learner's own as its folder was found.
type Own struct {
	// ID is the id of the kit inside gradus: own- and the name of its folder. The name of a folder that
	// is no kit's may be no id at all, and then Err says so; its bytes that are no UTF-8 are escaped.
	ID string
	// Files are the files of the folder, in the order of their paths, and Hash their hash, which any
	// change of them changes; nil and "" if they could not all be read.
	Files []File
	Hash  string
	// Kit is the kit, the zero Kit if Err is not nil: why gradus cannot read it, in words for the
	// learner, which name no path of the disk but in the kit's folder. Its Example is nil: the files of
	// its example/ are among Files.
	Kit Kit
	Err error
	// Faults are every fault of the files, of each part of the kit its first, Err the first of them: for
	// the tutor that writes the kit. nil where the files could not all be read.
	Faults []error
	// mark is the learner's confirmation of the kit, of these files or of earlier ones; the zero mark
	// for none.
	mark mark
	// stale says that the deletion of a kit of this id is not over (Remove): a mark of the id, and the
	// version kept beside it, are of that kit.
	stale bool
}

// usable is the kit to be built and run: its files are the ones the learner confirmed.
func (r *Registry) usable(o Own) Kit {
	kit := o.Kit
	kit.Confirmed = o.Hash
	kit.Home = r.home
	if o.mark.Hash == o.Hash {
		kit.Checked = o.mark.Example
	}
	return kit
}

// Confirmed says whether the learner confirmed the kit as it is here.
func (o Own) Confirmed() bool {
	return o.Err == nil && o.Hash != "" && o.mark.Hash == o.Hash
}

// EverConfirmed says whether the learner confirmed the kit, as it is here or as it was: something may have
// been built of it.
func (o Own) EverConfirmed() bool {
	return o.mark.Hash != ""
}

// Now reads the folder of the learner's own kits and gives the kits as they are. A folder in it is a
// kit, but one whose name begins with a dot; so is a link, which fails the kit. A kit that cannot be
// read stands with its reason, and hides no other.
func (r *Registry) Now() Snapshot {
	r.placing.RLock()
	defer r.placing.RUnlock()
	now, _ := r.now()
	return now
}

// now is Now, and the marks it was made with.
func (r *Registry) now() (Snapshot, marks) {
	var now Snapshot
	var m marks
	if r.folder != "" {
		now.Own, now.files, now.Fault = r.own()
		m, now.MarksFault = loadMarks(r.marksPath())
	}
	r.say(&r.fault, "the learner's own kits in "+r.folder+" cannot be read", now.Fault)
	r.say(&r.marksFault, "the learner's confirmations of their kits in "+r.marksPath()+" cannot be read, and none of the kits is confirmed", now.MarksFault)
	for i := range now.Own {
		if own := &now.Own[i]; !own.stale {
			own.mark = m.Kits[own.ID]
		}
	}
	nameCategories(r.builtin, now.Own)
	now.Kits = slices.Clone(r.builtin)
	for _, own := range now.Own {
		if own.Confirmed() {
			now.Kits = append(now.Kits, r.usable(own))
		}
	}
	slices.SortFunc(now.Kits, func(a, b Kit) int { return strings.Compare(a.ID, b.ID) })
	return now, m
}

// own are the kits of the learner's own folder, in the order of their ids, and the names there of what
// is no folder.
func (r *Registry) own() ([]Own, []string, error) {
	if r.folder == "" {
		return nil, nil, nil
	}
	root, err := os.OpenRoot(r.folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = root.Close() }()
	names, files, err := kitFolders(root)
	if err != nil {
		return nil, nil, err
	}
	r.mu.Lock()
	before := r.known
	r.mu.Unlock()
	known := make(map[string]Own, len(names))
	own := make([]Own, 0, len(names))
	for _, name := range names {
		read, err := readOwn(root, name)
		if errors.Is(err, errChanged) {
			// A kit removed meanwhile is none.
			if _, gone := root.Lstat(name); errors.Is(gone, fs.ErrNotExist) {
				continue
			}
		}
		kit := Own{ID: idOf(name), Err: err}
		if err == nil {
			if was, found := before[name]; found && was.Hash == Hash(read.files) {
				kit = was
			} else {
				kit.make(name, read)
			}
			known[name] = kit
		}
		_, whole := root.Lstat(filepath.Join(removedFolder, name))
		kit.stale = whole == nil
		own = append(own, kit)
	}
	r.mu.Lock()
	r.known = known
	r.mu.Unlock()
	return own, files, nil
}

// textOf is the name of a folder as text: each byte of it that is no UTF-8 as \xe9, since JSON would hold
// every such byte as the same character, and the id would find no kit; and a backslash as two, so that no
// two folders have one id.
func textOf(name string) string {
	var b strings.Builder
	for i, c := range name {
		if _, size := utf8.DecodeRuneInString(name[i:]); c == utf8.RuneError && size == 1 {
			fmt.Fprintf(&b, `\x%02x`, name[i])
			continue
		}
		if c == '\\' {
			b.WriteRune(c)
		}
		b.WriteRune(c)
	}
	return b.String()
}

// kitFolders are the names in root that are of kits, sorted: its folders and links, but those that
// begin with a dot; and the names of the rest, files.
func kitFolders(root *os.Root) (names, files []string, err error) {
	f, err := root.Open(".")
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()
	entries, err := f.ReadDir(-1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, nil, err
	}
	for _, entry := range entries {
		switch {
		case strings.HasPrefix(entry.Name(), "."):
		case entry.IsDir() || entry.Type()&fs.ModeSymlink != 0:
			names = append(names, entry.Name())
		default:
			files = append(files, entry.Name())
		}
	}
	slices.Sort(names)
	return names, files, nil
}

// say says in gradus's log what cannot be read and why, once until the reason, kept in was, is another.
func (r *Registry) say(was *string, what string, err error) {
	fault := ""
	if err != nil {
		fault = err.Error()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if fault != "" && fault != *was {
		r.logf("gradus: %s: %s", what, fault)
	}
	*was = fault
}

// nameCategories gives each category of the learner's own kits one name for its key (DECISIONS.md,
// entry 45): that of the kits of the binary, or, where only own kits name the key, that of the first
// of them, own being in the order of their ids with their marks, and those confirmed before the others:
// the tutor reads the names of a kit confirmed, and no word of one that is not may be among them. So no
// own kit fails by another's words, as CheckCategories would have it.
func nameCategories(builtin []Kit, own []Own) {
	names := map[string]language.Words{}
	for _, kit := range builtin {
		for _, category := range kit.Categories {
			names[category.ID] = category.Name
		}
	}
	for _, confirmed := range []bool{true, false} {
		for i := range own {
			if own[i].Confirmed() != confirmed {
				continue
			}
			// The registry keeps the kit as its files have it: the names are given to a copy.
			categories := slices.Clone(own[i].Kit.Categories)
			for j, category := range categories {
				if name, found := names[category.ID]; found {
					categories[j].Name = name
				} else {
					names[category.ID] = category.Name
				}
			}
			own[i].Kit.Categories = categories
		}
	}
}
