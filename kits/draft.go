package kits

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/disk"
)

// Drafts are the drafts of kits a course writes (DECISIONS.md, entry 45), each a folder of the contract
// in the course's own, kits/<id>/, which no container mounts; and the kits a draft may begin from,
// those of the snapshot that a course may take. They are the tutor's: nothing else writes a draft, and
// nothing here writes elsewhere. Of a kit of the learner's own that is not confirmed as it is, it gives
// nothing but which it is.
type Drafts struct {
	course string
	now    Snapshot
	// writing holds one change of a draft at a time.
	writing sync.Mutex
}

// NewDrafts are the drafts of the course in the folder, beside the kits now has.
func NewDrafts(course string, now Snapshot) *Drafts {
	return &Drafts{course: course, now: now}
}

// Change is a change of a draft, in this order: files removed, files written whole, and edits. From is
// the id of the kit a draft that is not there yet begins as a copy of, "" for none.
type Change struct {
	From   string
	Remove []string
	Files  []File
	Edits  []Edit
}

// Edit replaces a piece of a file, Old, which the file holds exactly once, by New.
type Edit struct {
	Path string
	Old  string
	New  string
}

// Outcome is what became of a file of a change: Refused is why it was not done, nil if it was.
type Outcome struct {
	Path    string
	Refused error
}

// Written is what a change did, each file by itself, in the order of the change, and the draft after it.
type Written struct {
	// Began is the id of the kit the draft began as a copy of in this change, "" if it was there before or
	// began empty; and Left are the files of that kit it did not take.
	Began string
	Left  []string
	// Passed is a From given for a draft that was there before.
	Passed  bool
	Removed []Outcome
	Wrote   []Outcome
	Edited  []Outcome
	Draft   Own
}

// ErrTooMuch is a change that would leave the draft past the bounds of a kit's folder: none of it is
// done.
var ErrTooMuch = errors.New("the draft would be past the bounds of a kit's folder")

// ErrCut is a change of a draft that could not be written to its end: some of its files may be changed.
var ErrCut = errors.New("the draft could not be written whole, and some of its files may be changed")

// ID is the id inside gradus of the kit of the learner's own that the tutor names, with own- or without,
// and whether the name may be that of one. A kit of the binary has no draft: its id alone names none.
func (d *Drafts) ID(name string) (string, bool) {
	if _, ok := ownName(name); ok {
		return name, true
	}
	if _, found := Find(d.now.Kits, name); found || !isOwnName(name) || strings.HasPrefix(name, ownPrefix) {
		return "", false
	}
	return ownPrefix + name, true
}

// Draft is the draft of the kit with the id; none, or a folder of no file, is ErrNoDraft. One that
// cannot be read says so in its Err.
func (d *Drafts) Draft(id string) (Own, error) {
	draft, err := readDraft(d.course, id)
	if err == nil && draft.Hash != "" && len(draft.Files) == 0 {
		return Own{}, ErrNoDraft
	}
	return draft, err
}

// All are the drafts of the course, in the order of their ids.
func (d *Drafts) All() []Own {
	folder, err := openDrafts(d.course)
	if err != nil {
		return nil
	}
	defer func() { _ = folder.Close() }()
	names, _, _ := kitFolders(folder)
	var all []Own
	for _, name := range names {
		if !isOwnName(name) {
			continue
		}
		if draft, err := d.Draft(ownPrefix + name); err == nil {
			all = append(all, draft)
		}
	}
	return all
}

// Kits are the kits a draft may begin from: those a course may take.
func (d *Drafts) Kits() []Kit {
	return d.now.Kits
}

// Named is the kit the id names, as the snapshot has it.
func (d *Drafts) Named(id string) Named {
	return d.now.Named(id)
}

// The refusals of the card of a draft, beside ErrUnreadable of a draft with a fault.
var (
	ErrSame  = errors.New("the draft holds the very files of the kit the learner confirmed")
	ErrPlace = errors.New("what lies in the kit's place in the learner's folder is no folder gradus can read, and a draft does not replace it")
)

// Card is what the learner is shown of the draft before they confirm it, with what it replaces: the kit
// with its id in the learner's folder, as the snapshot has it, whether they confirmed that one or not.
// There is none of a draft gradus cannot read as a kit, of one whose files are those of the kit
// confirmed, and of one ConfirmDraft would refuse for what lies in its place.
func (d *Drafts) Card(draft Own) (Card, error) {
	if draft.Err != nil {
		return Card{}, fmt.Errorf("%w: %w", ErrUnreadable, draft.Err)
	}
	card := draft.Card()
	own, found := d.now.OwnKit(draft.ID)
	switch {
	case d.now.Fault != nil:
		return Card{}, errors.New("the folder of the learner's own kits cannot be read now")
	case found && own.Hash == "", slices.Contains(d.now.files, FolderOf(draft.ID)):
		return Card{}, ErrPlace
	case !found:
	case own.Hash != draft.Hash:
		before := map[string]string{}
		for _, file := range own.Files {
			before[file.Path] = fileHash(file)
		}
		card.Replaces = since(before, card.Files)
		card.Replaces.Hash, card.Replaces.WasConfirmed = own.Hash, own.Confirmed()
	case own.Confirmed():
		return Card{}, ErrSame
	}
	return card, nil
}

// Same are the paths of the files of the draft that are, byte for byte, those of one of the kits a draft
// may begin from, at the same paths, and that kit's id: the kit itself as it is confirmed, or else the
// one that shares the most of them; "" where none shares any.
func (d *Drafts) Same(draft Own) (id string, paths []string) {
	files := map[string]string{}
	for _, file := range draft.Files {
		files[file.Path] = string(file.Content)
	}
	for _, kit := range d.now.Kits {
		var same []string
		for _, file := range kit.Files {
			if content, found := files[file.Path]; found && content == string(file.Content) {
				same = append(same, file.Path)
			}
		}
		if kit.ID == draft.ID {
			return kit.ID, same
		}
		if len(same) > len(paths) {
			id, paths = kit.ID, same
		}
	}
	return id, paths
}

// Write changes the draft of the kit with the id, and gives what was done and the draft as it is then,
// with every fault found in it. A draft that is not there begins as a copy of the kit From names, under
// its own id and without the description of the environment, which is that kit's; or, with no From, as
// the kit of the learner's own with the id; or, where there is none, empty. One with no file left is not
// there. A file the contract has no place for, an edit whose piece is not there once, and the like are
// refused each by itself; a change past the bounds, a kit to begin from that is not there or not
// confirmed as it is, and a draft that cannot be read are refused whole, with nothing written; a write
// of a draft that was there that failed on the way is ErrCut.
func (d *Drafts) Write(id string, change Change) (Written, error) {
	name, ok := ownName(id)
	if !ok {
		return Written{}, ErrNoDraft
	}
	d.writing.Lock()
	defer d.writing.Unlock()
	var done Written
	draft, err := d.Draft(id)
	begun := err == nil
	switch {
	case begun && draft.Hash == "":
		return Written{}, fmt.Errorf("the draft cannot be read: %w", draft.Err)
	case !begun && !errors.Is(err, ErrNoDraft):
		return Written{}, err
	}
	before := map[string][]byte{}
	for _, file := range draft.Files {
		before[file.Path] = file.Content
	}
	after := maps.Clone(before)
	if begun {
		done.Passed = change.From != ""
	} else if err := d.begin(id, name, change.From, after, &done); err != nil {
		return Written{}, err
	}
	change.apply(after, &done)
	if err := checkBounds(after); err != nil {
		return Written{}, err
	}
	if len(before)+len(after) > 0 {
		if err := d.put(name, before, after); err != nil && begun {
			return Written{}, fmt.Errorf("%w: %w", ErrCut, err)
		} else if err != nil {
			return Written{}, fmt.Errorf("the draft could not be written: %w", err)
		}
	}
	done.Draft, err = d.Draft(id)
	if errors.Is(err, ErrNoDraft) {
		done.Draft, err = Own{ID: id}, nil
	}
	return done, err
}

// idLine is the line of the id in a kit's description.
var idLine = regexp.MustCompile(`(?m)^id:[^\r\n]*`)

// begin puts into files those a draft of the id begins with.
func (d *Drafts) begin(id, name, from string, files map[string][]byte, done *Written) error {
	of := from
	if of == "" {
		of = id
	}
	named := d.now.Named(of)
	if named.Standing != Ready && from != "" {
		// The id may be given without own-, as that of the draft may.
		if other, ok := d.ID(from); ok {
			named = d.now.Named(other)
		}
	}
	if named.Standing != Ready {
		switch {
		case named.Standing != Gone:
			return fmt.Errorf("%s is the learner's own kit, not confirmed as it is now, and a draft begins from it once they confirm it", named.ID)
		case from != "":
			return fmt.Errorf("from names %q, and there is no such kit", from)
		}
		return nil
	}
	done.Began = named.ID
	for _, file := range named.Kit.Files {
		if named.ID != id && file.Describes() {
			done.Left = append(done.Left, file.Path)
			continue
		}
		content := file.Content
		if file.Path == descriptionFile {
			if at := idLine.FindIndex(content); at != nil {
				content = slices.Concat(content[:at[0]], []byte("id: "+name), content[at[1]:])
			}
		}
		files[file.Path] = content
	}
	return nil
}

// apply does the change on the files, by their paths, and notes what became of each.
func (c Change) apply(files map[string][]byte, done *Written) {
	for _, p := range c.Remove {
		var refused error
		// A file the copy left out is not in the draft, as the change asks.
		if _, found := files[p]; !found && !slices.Contains(done.Left, p) {
			refused = errors.New("the draft holds no such file")
		}
		delete(files, p)
		done.Removed = append(done.Removed, Outcome{p, refused})
	}
	for _, file := range c.Files {
		refused := place(files, file.Path, file.Content)
		if refused == nil {
			files[file.Path] = file.Content
		}
		done.Wrote = append(done.Wrote, Outcome{file.Path, refused})
	}
	for _, edit := range c.Edits {
		done.Edited = append(done.Edited, Outcome{edit.Path, edit.apply(files)})
	}
}

func (e Edit) apply(files map[string][]byte) error {
	content, found := files[e.Path]
	if !found {
		return errors.New("the draft holds no such file")
	}
	if n := strings.Count(string(content), e.Old); e.Old == "" || n != 1 {
		return fmt.Errorf("the file holds the old text %d times, and an edit is of a text it holds once", n)
	}
	edited := []byte(strings.Replace(string(content), e.Old, e.New, 1))
	if err := place(files, e.Path, edited); err != nil {
		return err
	}
	files[e.Path] = edited
	return nil
}

// place says why the draft of the files may not hold the content at the path p; nil if it may. What it
// takes, reading the folder back takes too.
func place(files map[string][]byte, p string, content []byte) error {
	if err := checkOwnPath(p); err != nil {
		return err
	}
	bound := maxFile
	if slices.Contains(contract, p) {
		bound = maxContract
	}
	if len(content) > bound {
		return fmt.Errorf("it is %d bytes, more than %d KB", len(content), bound>>10)
	}
	for folder := path.Dir(p); folder != "."; folder = path.Dir(folder) {
		if _, found := files[folder]; found {
			return fmt.Errorf("%s is a file of the draft, not a folder", folder)
		}
	}
	for other := range files {
		if strings.HasPrefix(other, p+"/") {
			return fmt.Errorf("it is a folder of the draft, which holds %s", other)
		}
	}
	return nil
}

// maxName is the longest name of a file or a folder that every system's disk holds, in bytes.
const maxName = 255

// checkOwnPath checks the path of a file of a kit's folder: with slashes, inside the folder, where the
// contract has a place for it, and of names that are kept, seen and read back.
func checkOwnPath(p string) error {
	if !utf8.ValidString(p) || strings.ContainsFunc(p, NotSeen) {
		return errors.New("the path is not UTF-8, or holds a character that is not seen")
	}
	if !fs.ValidPath(p) || p == "." || strings.ContainsAny(p, `\:`) {
		return errors.New("it is no path of a file in the kit's folder, with slashes, counted from it")
	}
	names := strings.Split(p, "/")
	for _, name := range names {
		if len(name) > maxName {
			return fmt.Errorf("a name in it is longer than %d bytes", maxName)
		}
	}
	if left(names[len(names)-1]) {
		return errors.New("it is the name of a file an editor or a system leaves behind it, which gradus passes over")
	}
	if len(names) == 1 && !slices.Contains(contract, p) {
		return fmt.Errorf("the top of a kit's folder holds %s, %s/ and %s/ alone", strings.Join(contract, ", "), imageFolder, exampleFolder)
	}
	if len(names) > 1 && names[0] != imageFolder && names[0] != exampleFolder {
		return errFolder(names[0])
	}
	return nil
}

// checkBounds checks the files of a draft against the bounds of a kit's folder.
func checkBounds(files map[string][]byte) error {
	size, folders := 0, map[string]bool{}
	for p, content := range files {
		size += len(content)
		for folder := path.Dir(p); folder != "."; folder = path.Dir(folder) {
			folders[folder] = true
		}
	}
	switch {
	case len(files) > maxFiles:
		return fmt.Errorf("%w: it would hold %d files, more than %d", ErrTooMuch, len(files), maxFiles)
	case len(folders) > maxFolders:
		return fmt.Errorf("%w: it would hold %d folders, more than %d", ErrTooMuch, len(folders), maxFolders)
	case size > maxAll:
		return fmt.Errorf("%w: it would be %d KB in all, more than %d KB", ErrTooMuch, (size+1023)>>10, maxAll>>10)
	}
	return nil
}

// put brings the draft in the folder name from the files before to the files after, each file whole:
// one cut short leaves some of them as they were. A draft that begins takes its place whole or not at
// all, so that a copy cut short is taken for no draft; one with no file left has no folder.
func (d *Drafts) put(name string, before, after map[string][]byte) error {
	folder, err := d.open()
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	if len(after) == 0 {
		return folder.RemoveAll(name)
	}
	defer func() { _ = folder.RemoveAll(scrapFolder) }()
	if err := folder.MkdirAll(scrapFolder, 0o700); err != nil {
		return err
	}
	if len(before) == 0 {
		scrap := path.Join(scrapFolder, rand.Text())
		for _, p := range slices.Sorted(maps.Keys(after)) {
			to := path.Join(scrap, p)
			if err := folder.MkdirAll(path.Dir(to), 0o700); err != nil {
				return err
			}
			if err := disk.Create(folder, to, after[p]); err != nil {
				return err
			}
		}
		// What is there holds no file of a kit: folders of none, or what an editor leaves.
		if err := folder.RemoveAll(name); err != nil {
			return err
		}
		return folder.Rename(scrap, name)
	}
	for _, p := range slices.Sorted(maps.Keys(before)) {
		if _, stays := after[p]; stays {
			continue
		}
		if err := folder.Remove(path.Join(name, p)); err != nil {
			return err
		}
		// The folders it leaves empty go with it, so that a file may take the name of one.
		for at := path.Dir(p); at != "."; at = path.Dir(at) {
			if folder.Remove(path.Join(name, at)) != nil {
				break
			}
		}
	}
	for _, p := range slices.Sorted(maps.Keys(after)) {
		if was, found := before[p]; found && string(was) == string(after[p]) {
			continue
		}
		to := path.Join(name, p)
		if err := folder.MkdirAll(path.Dir(to), 0o700); err != nil {
			return err
		}
		scrap := path.Join(scrapFolder, rand.Text())
		if err := disk.Create(folder, scrap, after[p]); err != nil {
			return err
		}
		if err := folder.Rename(scrap, to); err != nil {
			return err
		}
	}
	return nil
}

// open opens the folder of the drafts of the course, made if there is none.
func (d *Drafts) open() (*os.Root, error) {
	course, err := os.OpenRoot(d.course)
	if err != nil {
		return nil, err
	}
	defer func() { _ = course.Close() }()
	if err := course.Mkdir(draftsFolder, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	folder, _, err := openFolder(course, draftsFolder)
	return folder, err
}
