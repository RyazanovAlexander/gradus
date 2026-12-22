package kits

import (
	"errors"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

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
	logf    func(format string, args ...any)

	mu sync.Mutex
	// known are the learner's own kits as they were read last, by the names of their folders; the map
	// is never changed once it is here. A kit whose files have the same hash is not made anew.
	known map[string]Own
	// fault is why the folder could not be read last, as the log was told.
	fault string
}

// NewRegistry is the registry of the kits of the binary, builtin, and of those in the folder of the
// learner's own, OwnFolder; "" for none. The folder need not be there.
func NewRegistry(builtin []Kit, folder string) *Registry {
	return &Registry{builtin: builtin, folder: folder, logf: log.Printf}
}

// Snapshot is the kits as they were when the registry was asked. Whoever works with a kit — a call of
// the model, a build, a container — holds the one it began with: nothing changes in a snapshot, on
// the disk or in memory, and nobody changes anything in it.
type Snapshot struct {
	// Kits are the kits a course may take, in the order of their ids: those of the binary. One of the
	// learner's own is not among them: nothing of it is built, run or told to the model before the
	// learner confirms its very files (DECISIONS.md, entry 45), which they cannot yet.
	Kits []Kit
	// Own are the kits of the learner's own, whatever their state, in the order of their ids.
	Own []Own
	// Fault is why the folder of the learner's own kits could not be read, nil if it was or is not
	// there. The kits of the binary are here all the same.
	Fault error
}

// Own is a kit of the learner's own as its folder was found.
type Own struct {
	// ID is the id of the kit inside gradus: own- and the name of its folder. The name of a folder that
	// is no kit's may be no id at all, and then Err says so.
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
}

// Now reads the folder of the learner's own kits and gives the kits as they are. A folder in it is a
// kit, but one whose name begins with a dot; so is a link, which fails the kit. A kit that cannot be
// read stands with its reason, and hides no other.
func (r *Registry) Now() Snapshot {
	own, err := r.own()
	r.say(err)
	nameCategories(r.builtin, own)
	return Snapshot{Kits: r.builtin, Own: own, Fault: err}
}

// own are the kits of the learner's own folder, in the order of their ids.
func (r *Registry) own() ([]Own, error) {
	if r.folder == "" {
		return nil, nil
	}
	root, err := os.OpenRoot(r.folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	names, err := kitFolders(root)
	if err != nil {
		return nil, err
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
		kit := Own{ID: ownPrefix + name, Err: err}
		if err == nil {
			kit.Files, kit.Hash = read.files, Hash(read.files)
			if was, found := before[name]; found && was.Hash == kit.Hash {
				kit = was
			} else {
				kit.Kit, kit.Err = ownKit(name, read)
			}
			known[name] = kit
		}
		own = append(own, kit)
	}
	r.mu.Lock()
	r.known = known
	r.mu.Unlock()
	return own, nil
}

// kitFolders are the names in root that are of kits, sorted: its folders and links, but those that
// begin with a dot.
func kitFolders(root *os.Root) ([]string, error) {
	f, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	entries, err := f.ReadDir(-1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		kit := entry.IsDir() || entry.Type()&fs.ModeSymlink != 0
		if kit && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

// say says in gradus's log why the folder of the learner's own kits cannot be read, once until the
// reason is another.
func (r *Registry) say(err error) {
	fault := ""
	if err != nil {
		fault = err.Error()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if fault != "" && fault != r.fault {
		r.logf("gradus: the learner's own kits in %s cannot be read: %s", r.folder, fault)
	}
	r.fault = fault
}

// nameCategories gives each category of the learner's own kits one name for its key (DECISIONS.md,
// entry 45): that of the kits of the binary, or, where only own kits name the key, that of the first
// of them, own being in the order of their ids. So no own kit fails by another's words, as
// CheckCategories would have it.
func nameCategories(builtin []Kit, own []Own) {
	names := map[string]language.Words{}
	for _, kit := range builtin {
		for _, category := range kit.Categories {
			names[category.ID] = category.Name
		}
	}
	for i := range own {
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
