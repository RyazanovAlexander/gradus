package kits

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/RyazanovAlexander/gradus/internal/disk"
)

// What follows deletes a kit of the learner's own (DECISIONS.md, entry 45). Remove takes it out of use by
// one rename of its folder, whole, into removedFolder: from then on it is in no list, and nothing of it
// starts or is built. What Docker holds of it is removed next, by the caller, and then Erase removes the
// mark of its confirmation and, last, the files. So whatever stops gradus between two steps, the kit does
// not come back, and what is left to do is known by what lies in removedFolder: a folder there, empty once
// the files are erased, is the sign that a deletion is not over.
//
// While the sign is there, a mark of the id in MarksFile is of the kit deleted, and confirms nothing of
// what is put in its place meanwhile. An action that makes a new kit of the id finishes the mark and the
// files of the one deleted first, and removes the sign: from then on what Docker holds is the new kit's.

// removedFolder holds the kits being deleted, by the names of their folders.
const removedFolder = ".removed"

// Removal is the deletion of a kit of the learner's own that Remove began.
type Removal struct {
	// Kit is the kit deleted by its ID and Home alone, by which Docker names what it holds of it. It is
	// not Usable.
	Kit Kit
	// InDocker says that Docker may hold something of the kit, as far as its mark tells: the learner had
	// confirmed it. Without a mark that is unlikely, and not impossible: the return of a version never
	// confirmed removes the mark, and so does a confirmation over marks gradus could not read.
	InDocker bool
}

// Remove takes the kit of the learner's own with the id, whatever its state, out of use. A kit whose
// deletion is not over is deleted on: that is no error. A kit that is not there, one of the binary among
// them, is ErrNoOwn. An error means that nothing was deleted.
func (r *Registry) Remove(id string) (Removal, error) {
	if r.folder == "" {
		return Removal{}, ErrNoOwn
	}
	s, release, _ := r.open(true)
	defer release()
	if s.root == nil {
		if _, err := os.Stat(r.folder); !errors.Is(err, fs.ErrNotExist) {
			return Removal{}, fmt.Errorf("the folder of the kits, %s, cannot be opened", r.folder)
		}
		return Removal{}, ErrNoOwn
	}
	_, begun := s.removed(id)
	names, _, err := kitFolders(s.root)
	if err != nil {
		return Removal{}, err
	}
	name, there := byID(names, id)
	removal := Removal{Kit: r.gone(id), InDocker: true}
	switch {
	case !there && !begun:
		return Removal{}, ErrNoOwn
	case !there:
		return removal, nil
	}
	r.settle(s, name)
	m, unread := loadMarks(r.marksPath())
	removal.InDocker = begun || m.has(id) || unread != nil
	if begun {
		// The folder was put in place since: what is left of the one before it goes first.
		if err := r.finish(s, name); err != nil {
			return Removal{}, err
		}
		if err := s.wipe(path.Join(removedFolder, name)); err != nil {
			return Removal{}, err
		}
	}
	if info, err := s.root.Lstat(name); err == nil && info.IsDir() && info.Mode().Perm()&0o700 != 0o700 {
		// The system moves no folder its owner may not write.
		_ = s.root.Chmod(name, info.Mode().Perm()|0o700)
	}
	r.placing.Lock()
	defer r.placing.Unlock()
	if err := s.move(name, path.Join(removedFolder, name)); err != nil {
		return Removal{}, fmt.Errorf("the folder of the kit could not be moved: %w", err)
	}
	return removal, nil
}

// gone is the kit with the id, deleted, as Removal gives it.
func (r *Registry) gone(id string) Kit {
	return Kit{ID: id, Home: r.home}
}

// Removing says whether the deletion of the kit with the id is not over, and no other kit has taken the
// id since: what Docker holds under it is of the kit deleted. It waits for an action under way, which may
// put another kit there, or fail.
func (r *Registry) Removing(id string) bool {
	if r.folder == "" {
		return false
	}
	s, release, _ := r.open(true)
	defer release()
	if s.root == nil {
		return false
	}
	_, begun := s.removed(id)
	return begun
}

// Lost says in English, as a clause, why the registry has no folder of the kit, one of the learner's own as
// Docker names what it holds of it, by its ID and Home alone. It is "" for one whose folder is there,
// whatever its state, or may be, the folder of the kits not to be read; and for one whose deletion is not
// over, which takes out of Docker what is there. A Home but the registry's is of another folder of courses,
// or of this one before it was moved: the hash does not tell which.
func (r *Registry) Lost(kit Kit) string {
	switch {
	case !kit.Own() || r.folder == "":
		return ""
	case kit.Home != r.home:
		return "it is of another folder of kits than " + r.folder + ", or of this one before it was moved"
	case r.Now().Named(kit.ID).Standing != Gone || r.Removing(kit.ID):
		return ""
	}
	return "its folder is no longer in " + r.folder
}

// Removals are the kits whose deletion is not over, as Removal gives each.
func (r *Registry) Removals() []Kit {
	root, err := os.OpenRoot(r.folder)
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()
	var deleted []Kit
	for _, name := range namesIn(root, removedFolder) {
		deleted = append(deleted, r.gone(idOf(name)))
	}
	return deleted
}

// Erase goes on with the deletion of the kit with the id: it removes the mark of its confirmation, then
// its files — the versions kept beside it among them — and, once Docker holds nothing of it any more,
// cleaned, the sign of the deletion. With no such deletion, or another kit in its place, it does nothing.
// An error is of what stays; Erase may be called again.
func (r *Registry) Erase(id string, cleaned bool) error {
	s, release, _ := r.open(true)
	defer release()
	if s.root == nil {
		return nil
	}
	name, begun := s.removed(id)
	if !begun {
		return nil
	}
	if err := r.finish(s, name); err != nil {
		return err
	}
	// While the marks cannot be read, nobody knows that the kit's is not among them.
	if _, unread := loadMarks(r.marksPath()); !cleaned || unread != nil {
		return nil
	}
	return s.wipe(path.Join(removedFolder, name))
}

// Kept says whether gradus keeps files of the kit that the learner had never confirmed (keptFolder), which
// go with the kit.
func (r *Registry) Kept(own Own) bool {
	name, ok := ownName(own.ID)
	root, err := os.OpenRoot(r.folder)
	if !ok || err != nil {
		return false
	}
	defer func() { _ = root.Close() }()
	return len(namesIn(root, path.Join(keptFolder, name))) > 0
}

// finish removes the mark of the kit deleted whose folder had the name, and then its files, its folder in
// removedFolder left empty.
func (r *Registry) finish(s shelf, name string) error {
	m, _ := loadMarks(r.marksPath())
	if id := idOf(name); m.has(id) {
		m.set(id, nil)
		if err := r.write(m); err != nil {
			return fmt.Errorf("the confirmation of the kit deleted could not be removed: %w", err)
		}
	}
	errs := []error{
		s.wipe(path.Join(replacedFolder, name)),
		s.wipe(path.Join(previousFolder, name)),
		s.wipe(path.Join(keptFolder, name)),
	}
	_ = s.root.Remove(keptFolder) // If it is empty.
	at := path.Join(removedFolder, name)
	if info, err := s.root.Lstat(at); err == nil && !info.IsDir() {
		// A link, whose target is no file of the kit's.
		errs = append(errs, s.wipe(at), s.root.Mkdir(at, 0o700))
	}
	for _, each := range namesIn(s.root, at) {
		errs = append(errs, s.wipe(path.Join(at, each)))
	}
	return errors.Join(errs...)
}

// anew ends the deletion of a kit whose folder had the name, if one is not over, for another that takes its
// id: m, the marks as they were read, holds no mark of the one deleted then. The sign of the deletion goes
// before the other kit has its mark, which would be taken for the old one beside it; undo puts it back
// where the other kit was not made, so that Docker is still cleaned of the one deleted.
func (r *Registry) anew(s shelf, name string, m *marks) (undo func(), err error) {
	at := path.Join(removedFolder, name)
	if _, err := s.root.Lstat(at); err != nil {
		return func() {}, nil
	}
	if err := r.finish(s, name); err != nil {
		return nil, err
	}
	m.set(idOf(name), nil)
	if err := s.wipe(at); err != nil {
		return nil, err
	}
	return func() {
		if err := s.root.MkdirAll(at, 0o700); err != nil {
			r.logf("gradus: the deletion of the kit %s is not over, and is forgotten: something of it may stay in Docker: %s", name, err)
		}
	}, nil
}

// removed is the name of the folder of the kit with the id in removedFolder, and whether there is one.
func (s shelf) removed(id string) (string, bool) {
	return byID(namesIn(s.root, removedFolder), id)
}

// wipe removes what is at the path, whole, one with folders its owner may not write too.
func (s shelf) wipe(at string) error {
	if _, err := s.root.Lstat(at); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := s.changes("erase " + at); err != nil {
		return err
	}
	if err := disk.RemoveAll(s.root, at); err != nil {
		return fmt.Errorf("%s is not erased: %w", filepath.Join(s.path, filepath.FromSlash(at)), err)
	}
	disk.SyncFolder(s.root, path.Dir(at))
	return nil
}

// idOf is the id inside gradus of the kit of the learner's own whose folder has the name.
func idOf(name string) string {
	return ownPrefix + textOf(name)
}

// byID is the one of the names whose kit has the id, and whether there is one.
func byID(names []string, id string) (string, bool) {
	for _, name := range names {
		if idOf(name) == id {
			return name, true
		}
	}
	return "", false
}

// namesIn are the names in the folder at the path in root, none where it cannot be read. A name may be no
// text, which package fs would not take.
func namesIn(root *os.Root, at string) []string {
	folder, err := root.Open(at)
	if err != nil {
		return nil
	}
	defer func() { _ = folder.Close() }()
	entries, _ := folder.ReadDir(-1)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
