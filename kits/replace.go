package kits

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/RyazanovAlexander/gradus/internal/disk"
)

// What follows puts another version of a kit of the learner's own in the place of the one in their
// folder (DECISIONS.md, entry 45): a draft they confirmed in the chat of a course, or the version that
// was there before it, put back. The new version is written aside, the old one is moved aside, the new
// one is moved into its place and the mark is written last, so that whatever stops gradus between two
// steps, no kit is confirmed whose files the learner did not confirm, and the files that were there are
// there still: settle finishes what was begun, or takes it back.

// The folders gradus keeps beside the kits. A kit's name begins with no dot, so none is taken for one.
const (
	// scrapFolder holds the files of a version while they are written, and of one while it is erased.
	scrapFolder = ".scrap"
	// replacedFolder holds the version replaced, by the kit's name, until its place is decided.
	replacedFolder = ".replaced"
	// previousFolder holds the version replaced, by the kit's name, until the new one is built.
	previousFolder = ".previous"
	// keptFolder holds, by the kit's name, the versions the learner had never confirmed that gradus
	// would else erase: it removes none and reads none back.
	keptFolder = ".kept"
)

// draftsFolder is the folder of the drafts of kits in the folder of the course that writes them.
const draftsFolder = "kits"

// The refusals of a replacement, beside those of a confirmation.
var (
	// ErrNoDraft is a draft the course does not hold.
	ErrNoDraft = errors.New("the course has no such draft of a kit")
	// ErrNoPrevious is a kit with no earlier version to put back.
	ErrNoPrevious = errors.New("there is no earlier version of the kit")
)

// Previous is the version of a kit that was in its place before the draft of a course was: the hash of
// its files, and what the kit is once it is put back — Ready, if the learner had confirmed those very
// files, else Unconfirmed.
type Previous struct {
	Hash     string   `json:"hash"`
	Standing Standing `json:"standing"`
}

// ReadDraft reads the draft of the kit with the id, as gradus has it, own-…, in the folder of the course
// that writes it, as strictly as a kit of the learner's folder: why it cannot be read is its Err. A
// course with no such draft is ErrNoDraft.
func (r *Registry) ReadDraft(course, id string) (Own, error) {
	return readDraft(course, id)
}

func readDraft(course, id string) (Own, error) {
	name, ok := ownName(id)
	if !ok {
		return Own{}, ErrNoDraft
	}
	drafts, err := openDrafts(course)
	if err == nil {
		defer func() { _ = drafts.Close() }()
		_, err = drafts.Lstat(name)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return Own{}, ErrNoDraft
	}
	draft := Own{ID: id, Err: err}
	if err != nil {
		return draft, nil
	}
	read, err := readOwn(drafts, name)
	if draft.Err = err; err != nil {
		return draft, nil
	}
	draft.make(name, read)
	return draft, nil
}

// openDrafts opens the folder of the drafts of the course in the folder at the path.
func openDrafts(course string) (*os.Root, error) {
	root, err := os.OpenRoot(course)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	if _, err := root.Lstat(draftsFolder); err != nil {
		return nil, err
	}
	folder, _, err := openFolder(root, draftsFolder)
	return folder, err
}

// ConfirmDraft is the learner's confirmation of the draft of the kit with the id in the folder of a
// course, whose files, as they were shown, have the hash: it puts them in the place of the kit there,
// whose files, as the learner was told, have the hash replaces, "" for none, and gives the kit, which
// may be built and run from then on. The draft leaves the course. The version replaced is kept, to be
// put back, until the new one is Built; of two replaced before that, the first is.
//
// Files of the draft or of the kit replaced that changed since are ErrAnotherHash; a draft that cannot
// be read, or a folder in the kit's place whose files cannot be, ErrUnreadable; no draft, ErrNoDraft.
// Then, and where the files or the mark cannot be written, everything is as it was. Asked for again,
// once the draft is the kit, it is done, whatever it replaced. Marks gradus could not read are written
// anew, as Confirm writes them.
func (r *Registry) ConfirmDraft(course, id, hash, replaces string) (Kit, error) {
	name, ok := ownName(id)
	if r.folder == "" || !ok {
		return Kit{}, ErrNoDraft
	}
	draft, refused := r.draftShown(course, id, hash)
	if refused == nil {
		if err := r.makeFolder(); err != nil {
			return Kit{}, err
		}
	}
	s, release := r.hold(name)
	defer release()
	now, m := r.now()
	if now.Fault != nil {
		return Kit{}, fmt.Errorf("%w: %w", ErrUnreadable, now.Fault)
	}
	own, found := now.OwnKit(id)
	if found && own.Err == nil && own.Hash == hash {
		kit, err := r.confirm(s, name, own, m)
		if err == nil {
			r.removeDraft(course, name, hash)
		}
		return kit, err
	}
	if refused != nil {
		return Kit{}, refused
	}
	if s.root == nil {
		// A link that leads nowhere, or a folder removed since it was made.
		return Kit{}, fmt.Errorf("the folder of the kits, %s, cannot be opened", r.folder)
	}
	if err := now.takes(own, found, name, replaces); err != nil {
		return Kit{}, err
	}
	undo, err := r.anew(s, name, &m)
	if err != nil {
		return Kit{}, err
	}
	was := m.Kits[id]
	// What stands before the new version is what stood before the one replaced, if that was not built.
	earlier, kept := s.hash(path.Join(previousFolder, name))
	if !kept {
		earlier = replaces
	}
	m.set(id, r.markOf(draft, was, earlier))
	if err := r.replace(s, name, draft, replaces, was, m); err != nil {
		undo()
		return Kit{}, err
	}
	r.removeDraft(course, name, hash)
	return r.usable(draft), nil
}

// Shown are the files the learner was shown on the card of a draft, while ConfirmDraft would still take
// them: the draft of the course, or, confirmed already, the kit in the learner's folder. Else it is the
// refusal ConfirmDraft gives. It changes nothing.
func (r *Registry) Shown(course, id, hash, replaces string) (Own, error) {
	name, ok := ownName(id)
	if r.folder == "" || !ok {
		return Own{}, ErrNoDraft
	}
	// The draft first, as ConfirmDraft reads it: one confirmed meanwhile is found in its place.
	draft, refused := r.draftShown(course, id, hash)
	now := r.Now()
	if now.Fault != nil {
		return Own{}, fmt.Errorf("%w: %w", ErrUnreadable, now.Fault)
	}
	own, found := now.OwnKit(id)
	if found && own.Err == nil && own.Hash == hash {
		return own, nil
	}
	if refused != nil {
		return Own{}, refused
	}
	if err := now.takes(own, found, name, replaces); err != nil {
		return Own{}, err
	}
	return draft, nil
}

// takes says whether a draft may take the place of the kit in the folder name, own if one was found, as
// the learner was told: nil, or why not.
func (s Snapshot) takes(own Own, found bool, name, replaces string) error {
	if err := shownAs(own, found, replaces); err != nil {
		return err
	}
	if slices.Contains(s.files, name) {
		return fmt.Errorf("%w: %w", ErrUnreadable, ErrPlace)
	}
	return nil
}

// draftShown is the draft of the kit with the id in the course, if it is the one shown, whose files have
// the hash.
func (r *Registry) draftShown(course, id, hash string) (Own, error) {
	draft, err := r.ReadDraft(course, id)
	switch {
	case err != nil:
		return Own{}, err
	case draft.Err != nil:
		return Own{}, fmt.Errorf("%w: %w", ErrUnreadable, draft.Err)
	case draft.Hash != hash:
		return Own{}, ErrAnotherHash
	}
	return draft, nil
}

// shownAs says whether the kit in the learner's folder, if one was found, is still the one the learner
// was told is replaced, by its hash, "" for none.
func shownAs(own Own, found bool, replaces string) error {
	switch {
	case found && own.Hash == "":
		return fmt.Errorf("%w: %w", ErrUnreadable, own.Err)
	case own.Hash != replaces:
		return ErrAnotherHash
	}
	return nil
}

// Previous is the version of the kit that the learner may put back, and whether there is one.
func (r *Registry) Previous(own Own) (Previous, bool) {
	name, ok := ownName(own.ID)
	root, err := os.OpenRoot(r.folder)
	if !ok || err != nil {
		return Previous{}, false
	}
	defer func() { _ = root.Close() }()
	// One that is the kit itself is what a replacement cut short left.
	hash, _ := shelf{root: root}.hash(path.Join(previousFolder, name))
	if hash == "" || hash == own.Hash || own.stale {
		return Previous{}, false
	}
	previous := Previous{Hash: hash, Standing: Unconfirmed}
	if own.mark.of(hash) != nil {
		previous.Standing = Ready
	}
	return previous, true
}

// PreviousKit is the kit Previous tells of, as it would be put back, and whether there is one to be used
// at once: gradus reads it, and the learner had confirmed those very files.
func (r *Registry) PreviousKit(own Own) (Kit, bool) {
	name, ok := ownName(own.ID)
	root, err := os.OpenRoot(r.folder)
	if !ok || err != nil {
		return Kit{}, false
	}
	defer func() { _ = root.Close() }()
	read, err := readOwn(root, path.Join(previousFolder, name))
	if err != nil {
		return Kit{}, false
	}
	previous := Own{ID: own.ID}
	previous.make(name, read)
	confirmed := own.mark.of(previous.Hash)
	if previous.Err != nil || confirmed == nil || previous.Hash == own.Hash {
		return Kit{}, false
	}
	previous.mark = *confirmed
	return r.usable(previous), true
}

// PutBack puts the version of the kit with the id that a draft replaced, whose files have the hash, back
// in the place of the one there, whose files have the hash replaces, "" for none, and gives the kit as
// it is then: Ready, if the learner had confirmed those very files, else waiting for it. The version it
// replaces is erased, unless the learner never confirmed it. There being none is ErrNoPrevious; other
// refusals and faults are as ConfirmDraft's. It confirms nothing, so marks gradus could not read refuse
// it: they are not written over.
func (r *Registry) PutBack(id, hash, replaces string) (Named, error) {
	name, ok := ownName(id)
	if r.folder == "" || !ok {
		return Named{}, ErrNoOwn
	}
	s, release := r.hold(name)
	defer release()
	now, m := r.now()
	if now.Fault != nil {
		return Named{}, fmt.Errorf("%w: %w", ErrUnreadable, now.Fault)
	}
	if s.root == nil {
		return Named{}, ErrNoOwn
	}
	if now.MarksFault != nil {
		return Named{}, fmt.Errorf("the learner's confirmations of their kits cannot be read, and the kit stays as it is: %w", now.MarksFault)
	}
	read, err := readOwn(s.root, path.Join(previousFolder, name))
	if _, deleted := s.removed(id); err != nil || deleted {
		return Named{}, ErrNoPrevious
	}
	back := Own{ID: id, Files: read.files, Hash: Hash(read.files)}
	if back.Hash != hash {
		return Named{}, ErrAnotherHash
	}
	own, found := now.OwnKit(id)
	if err := shownAs(own, found, replaces); err != nil {
		return Named{}, err
	}
	was := m.Kits[id]
	m.set(id, was.of(back.Hash))
	if err := r.replace(s, name, back, replaces, was, m); err != nil {
		return Named{}, err
	}
	now, _ = r.now()
	return now.Named(id), nil
}

// Built says that the image of the kit is there, its build ended well or not needed, and answers
// whether the images of its other versions may go. They may once the version the learner confirmed last
// is of that image: the earlier one, kept until then, has gone before the answer, and cannot be put
// back to an image removed. A kit of the binary has no version kept.
func (r *Registry) Built(kit Kit) bool {
	name, ok := ownName(kit.ID)
	if !ok {
		return true
	}
	s, release := r.hold(name)
	defer release()
	now, m := r.now()
	// Versions that differ in their commands alone have one image, and one build.
	named := now.Named(kit.ID)
	if named.Standing != Ready || Hash(named.Kit.Image.Files) != Hash(kit.Image.Files) {
		return false
	}
	earlier := path.Join(previousFolder, name)
	hash, found := s.hash(earlier)
	if !found {
		return true
	}
	if err := s.drop(name, earlier, hash, m.Kits[kit.ID]); err != nil {
		r.logf("gradus: the earlier version of the kit %s stays, and its image: %s", kit.ID, err)
		return false
	}
	return true
}

// Recover finishes or takes back what a gradus stopped in the middle left in the learner's folder. It
// is asked for once, as gradus starts, fails nothing — what it could not do is in the log —, and waits
// for no other gradus, whose work under way is not to be recovered.
func (r *Registry) Recover() {
	if r.folder == "" {
		return
	}
	s, release, ok := r.open(false)
	if !ok {
		return
	}
	defer release()
	if s.root == nil {
		return
	}
	names := append(namesIn(s.root, replacedFolder), namesIn(s.root, removedFolder)...)
	slices.Sort(names)
	r.settle(s, slices.Compact(names)...)
}

// replace puts the files of the version in the place of the kit in the folder name, which holds what
// has the hash replaces, "" for nothing, and writes the marks m; was is the kit's mark before.
func (r *Registry) replace(s shelf, name string, version Own, replaces string, was mark, m marks) error {
	written := path.Join(scrapFolder, rand.Text())
	defer func() { _ = s.root.RemoveAll(written) }()
	if err := s.write(written, version); err != nil {
		return fmt.Errorf("the files of the kit could not be written: %w", err)
	}
	if err := r.swap(s, name, written, replaces, m); err != nil {
		return err
	}
	// The kit is in its place and marked: what is left is settled now, or by the next that holds the
	// folder.
	if err := s.settle(name, was); err != nil {
		r.logf("gradus: the version of the kit %s that was replaced stays in %s: %s", name, filepath.Join(r.folder, replacedFolder), err)
	}
	return nil
}

// swap moves the version written into the place of the kit and writes the marks, or leaves everything
// as it was. Nobody of this gradus reads the kits meanwhile, and finds none, or one not confirmed.
func (r *Registry) swap(s shelf, name, written, replaces string, m marks) error {
	r.placing.Lock()
	defer r.placing.Unlock()
	aside := path.Join(replacedFolder, name)
	back := func(from, to string) {
		if err := s.move(from, to); err != nil {
			r.logf("gradus: the kit %s could not be put back: %s", name, err)
		}
	}
	if replaces != "" {
		if err := s.move(name, aside); err != nil {
			return fmt.Errorf("the version there could not be moved: %w", err)
		}
		// A file saved since the folder was read is seen here: nobody finds the folder by its name now.
		if hash, _ := s.hash(aside); hash != replaces {
			back(aside, name)
			return ErrAnotherHash
		}
	}
	err := s.move(written, name)
	if err != nil {
		err = fmt.Errorf("the kit could not be put into its place: %w", err)
	} else if err = r.save(m); err != nil {
		back(name, written)
	}
	if err != nil && replaces != "" {
		back(aside, name)
	}
	return err
}

// shelf is the folder of the learner's own kits as an action that changes it holds it; its root is nil
// where there is no folder, or none that opens.
type shelf struct {
	root *os.Root
	path string
	logf func(format string, args ...any)
	// step is called before each thing that changes the disk, which it may refuse: a test's.
	step func(what string) error
}

// open takes the folder for one action at a time, of this gradus and of any other; with no wait, only
// if no other gradus has it. The marks beside it and the kits are locked each by its own folder, since
// kits/ may be a link that two folders of courses share.
func (r *Registry) open(wait bool) (s shelf, release func(), ok bool) {
	r.confirming.Lock()
	s = shelf{path: r.folder, logf: r.logf, step: r.step}
	courses := filepath.Dir(r.folder)
	locks := []func(){r.confirming.Unlock}
	release = func() {
		if s.root != nil {
			for _, folder := range []string{scrapFolder, replacedFolder, previousFolder, removedFolder} {
				_ = s.root.Remove(folder) // If it is empty.
			}
			_ = s.root.Close()
		}
		for i := len(locks) - 1; i >= 0; i-- {
			locks[i]()
		}
	}
	for _, folder := range []string{courses, r.folder} {
		if folder != courses && sameFolder(folder, courses) {
			continue
		}
		unlock, held := disk.LockFolder(folder, wait)
		if !held {
			release()
			return shelf{}, nil, false
		}
		locks = append(locks, unlock)
	}
	if root, err := os.OpenRoot(r.folder); err == nil {
		s.root = root
	}
	return s, release, true
}

func sameFolder(a, b string) bool {
	at, err := os.Stat(a)
	if err != nil {
		return false
	}
	other, err := os.Stat(b)
	return err == nil && os.SameFile(at, other)
}

// hold is open, for an action on the kit in the folder name, once what was begun with it is settled.
func (r *Registry) hold(name string) (shelf, func()) {
	s, release, _ := r.open(true)
	if s.root != nil {
		r.settle(s, name)
	}
	return s, release
}

// settle empties the scrap and settles the kits in the folders of the names. What is left of one being
// deleted is erased, but for its sign: nothing of it is put back.
func (r *Registry) settle(s shelf, names ...string) {
	_ = disk.RemoveAll(s.root, scrapFolder)
	m, _ := loadMarks(r.marksPath())
	for _, name := range names {
		if _, deleted := s.removed(idOf(name)); deleted {
			if err := r.finish(s, name); err != nil {
				r.logf("gradus: the deletion of the kit %s is not over: %s", name, err)
			}
			continue
		}
		if err := s.settle(name, m.Kits[ownPrefix+name]); err != nil {
			r.logf("gradus: what a replacement of the kit %s left in %s is not settled: %s", name, r.folder, err)
		}
	}
}

// settle decides the place of the version replaced that a replacement, ended or cut short, left aside;
// was is the kit's mark before it. A kit whose place is empty was not replaced yet, and has it back.
// Else the version is the earlier one, unless one is kept already; and an earlier version that is the
// kit itself is none.
func (s shelf) settle(name string, was mark) error {
	aside, earlier := path.Join(replacedFolder, name), path.Join(previousFolder, name)
	if hash, found := s.hash(aside); found {
		if _, inPlace := s.hash(name); !inPlace {
			return s.move(aside, name)
		}
		var err error
		if _, kept := s.hash(earlier); kept {
			err = s.drop(name, aside, hash, was)
		} else {
			err = s.move(aside, earlier)
		}
		if err != nil {
			return err
		}
	}
	if hash, _ := s.hash(earlier); hash != "" {
		if now, _ := s.hash(name); now == hash {
			return s.erase(earlier)
		}
	}
	return nil
}

// drop removes a version of the kit from its place at: erased, if the learner had confirmed its files,
// as was, the kit's mark, says, and else kept in keptFolder, with a line in the log.
func (s shelf) drop(name, at, hash string, was mark) error {
	if was.of(hash) != nil {
		return s.erase(at)
	}
	as := "unread"
	if hash != "" {
		as = hash[:12]
	}
	to := path.Join(keptFolder, name, as)
	if there, found := s.hash(to); found {
		if hash != "" && there == hash {
			return s.erase(at)
		}
		to += "-" + rand.Text()
	}
	if err := s.move(at, to); err != nil {
		return err
	}
	s.logf("gradus: files of the kit %s that were never confirmed are kept in %s", name, filepath.Join(s.path, filepath.FromSlash(to)))
	return nil
}

// erase removes the folder at, never leaving a part of it there.
func (s shelf) erase(at string) error {
	scrap := path.Join(scrapFolder, rand.Text())
	if err := s.move(at, scrap); err != nil {
		return err
	}
	_ = disk.RemoveAll(s.root, scrap)
	return nil
}

// move renames a folder, and makes the one it goes into. A folder that stands where it goes is an
// error.
func (s shelf) move(from, to string) error {
	if err := s.changes("move " + from + " to " + to); err != nil {
		return err
	}
	if err := s.root.MkdirAll(path.Dir(to), 0o700); err != nil {
		return err
	}
	if err := s.root.Rename(from, to); err != nil {
		return err
	}
	disk.SyncFolder(s.root, path.Dir(from))
	disk.SyncFolder(s.root, path.Dir(to))
	return nil
}

// write writes the files of the version into a new folder at, to the disk, and reads them back: a file
// system may hold a name otherwise than it was given.
func (s shelf) write(at string, version Own) error {
	folders := map[string]bool{at: true}
	for _, file := range version.Files {
		if err := s.changes("write " + file.Path); err != nil {
			return err
		}
		to := path.Join(at, file.Path)
		if err := s.root.MkdirAll(path.Dir(to), 0o700); err != nil {
			return err
		}
		if err := disk.Create(s.root, to, file.Content); err != nil {
			return err
		}
		for folder := path.Dir(to); folder != at; folder = path.Dir(folder) {
			folders[folder] = true
		}
	}
	for folder := range folders {
		disk.SyncFolder(s.root, folder)
	}
	if hash, _ := s.hash(at); hash != version.Hash {
		return errors.New("what is on the disk is not what was written")
	}
	return nil
}

// hash is the hash of the files of the folder at, "" for one that cannot be read, and whether there is
// anything there.
func (s shelf) hash(at string) (hash string, found bool) {
	if s.root == nil {
		return "", false
	}
	if _, err := s.root.Lstat(at); errors.Is(err, fs.ErrNotExist) {
		return "", false
	}
	read, err := readOwn(s.root, at)
	if err != nil {
		return "", true
	}
	return Hash(read.files), true
}

func (s shelf) changes(what string) error {
	if s.step == nil {
		return nil
	}
	return s.step(what)
}

// makeFolder makes the folder of the learner's own kits if there is none.
func (r *Registry) makeFolder() error {
	if _, err := os.Stat(r.folder); !errors.Is(err, fs.ErrNotExist) {
		return nil // What is there instead of a folder, reading it says.
	}
	courses, err := os.OpenRoot(filepath.Dir(r.folder))
	if err == nil {
		defer func() { _ = courses.Close() }()
		err = courses.Mkdir(filepath.Base(r.folder), 0o700)
	}
	if err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("the folder of the kits could not be made: %w", err)
	}
	if err == nil {
		disk.SyncFolder(courses, ".")
	}
	return nil
}

// removeDraft removes the draft of the kit in the folder name from the course, if its files still have
// the hash: they are the kit now. What of it stays is said in the log: the confirmation is done.
func (r *Registry) removeDraft(course, name, hash string) {
	drafts, err := openDrafts(course)
	if err != nil {
		return
	}
	defer func() { _ = drafts.Close() }()
	s := shelf{root: drafts, step: r.step}
	if now, _ := s.hash(name); now != hash {
		return
	}
	if err := s.erase(name); err != nil {
		r.logf("gradus: the draft of the kit %s, confirmed, stays in its course: %s", name, err)
	}
	_ = drafts.RemoveAll(scrapFolder)
}
