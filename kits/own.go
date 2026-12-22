package kits

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// What follows reads a kit of the learner's own (DECISIONS.md, entry 45): a folder of the contract of
// a kit of this repository, its example among it, which the learner put in place or the model wrote,
// and which is not trusted. It is read into memory once, and the kit is made of what was read, never
// of the disk again.

// ownPrefix begins the id of every kit of the learner's own inside gradus, and of no kit of the
// binary, so that the two never meet: the folder kits/haskell/, whose kit.yaml says `id: haskell`, is
// own-haskell.
const ownPrefix = "own-"

// Own says whether the kit is of the learner's own, and not of the binary.
func (k Kit) Own() bool {
	return strings.HasPrefix(k.ID, ownPrefix)
}

// FolderOf is the name of the folder of the kit with the id: that of a kit of the learner's own, whatever
// the name, and the id itself of a kit of the binary.
func FolderOf(id string) string {
	return strings.TrimPrefix(id, ownPrefix)
}

// ownName is the name of the folder of the kit of the learner's own with the id, and whether it is the
// id of one.
func ownName(id string) (string, bool) {
	name, own := strings.CutPrefix(id, ownPrefix)
	return name, own && isOwnName(name)
}

// isOwnName says whether the name of a folder may be that of a kit of the learner's own.
func isOwnName(name string) bool {
	return kitID.MatchString(name) && len(name) <= maxOwnID
}

// The bounds of the folder of a kit of the learner's own.
const (
	maxFiles   = 200
	maxFolders = 200
	// maxFile bounds a file, but one the contract names at the top of the folder: maxContract.
	maxFile     = 256 << 10
	maxContract = 64 << 10
	maxAll      = 1 << 20
	// maxOwnID is the longest id its kit.yaml may give, which leaves room for ownPrefix in kitID.
	maxOwnID = 60
	// maxTutor is the longest its `tutor` may be, in characters: the prompt of every course before its
	// goal holds it.
	maxTutor = 2000
)

// left says whether the name is of a file a system or an editor leaves behind it in a folder, which is
// no file of the kit: it is neither read nor hashed.
func left(name string) bool {
	return name == ".DS_Store" || name == "Thumbs.db" || name == "desktop.ini" ||
		strings.HasPrefix(name, "._") || strings.HasSuffix(name, ".swp") || strings.HasSuffix(name, "~")
}

// errChanged is a file or a folder that is no longer the one that was looked at.
var errChanged = errors.New("the folder changed while it was read")

// readOwn reads the folder name of root, that of a kit of the learner's own: every file of it, in the
// order of their paths, but those left names. It follows no link and reads plain files alone, within
// the bounds. A folder changed while it is read is read once more.
func readOwn(root *os.Root, name string) (contents, error) {
	read, err := readOwnOnce(root, name)
	if errors.Is(err, errChanged) {
		read, err = readOwnOnce(root, name)
	}
	return read, err
}

func readOwnOnce(root *os.Root, name string) (contents, error) {
	folder, info, err := openFolder(root, name)
	if err != nil {
		return contents{}, err
	}
	defer func() { _ = folder.Close() }()
	r := ownReader{root: folder}
	if err := r.folder(".", info); err != nil {
		return contents{}, err
	}
	slices.SortFunc(r.read.files, byPath)
	return r.read, nil
}

// openFolder opens the folder name of root, which may be no link, and gives what was looked at there.
func openFolder(root *os.Root, name string) (*os.Root, fs.FileInfo, error) {
	info, err := root.Lstat(name)
	switch {
	case err != nil:
		return nil, nil, unread("the folder", err)
	case info.Mode()&fs.ModeSymlink != 0:
		return nil, nil, errors.New("the folder is a link, and gradus follows none")
	case !info.IsDir():
		return nil, nil, errChanged
	}
	folder, err := root.OpenRoot(name)
	if err != nil {
		return nil, nil, unread("the folder", err)
	}
	if opened, err := folder.Stat("."); err != nil || !os.SameFile(info, opened) {
		_ = folder.Close()
		return nil, nil, errChanged
	}
	return folder, info, nil
}

// ownReader reads the folder of a kit, root, into read, and counts what it read against the bounds.
type ownReader struct {
	root    *os.Root
	read    contents
	files   int
	folders int
	size    int
}

// batch is how many names of a folder are read at a time, so that a folder of any number of them is
// refused at the bound, not read whole first.
const batch = 256

// folder reads the folder at, by its path in the kit's, "." for the kit's own, info being what was
// looked at there. At the top a folder the contract does not name fails the kit before anything of it
// is read, so that its reason is named, not a bound; and one that holds no file is as none.
func (r *ownReader) folder(at string, info fs.FileInfo) error {
	f, err := r.root.Open(at)
	if err != nil {
		return unread(at, err)
	}
	defer func() { _ = f.Close() }()
	if opened, err := f.Stat(); err != nil || !os.SameFile(info, opened) {
		return errChanged
	}
	for {
		entries, err := f.ReadDir(batch)
		if err != nil && !errors.Is(err, io.EOF) {
			return unread(at, err)
		}
		for _, entry := range entries {
			if err := r.entry(at, entry.Name()); err != nil {
				return err
			}
		}
		if err != nil || len(entries) == 0 {
			return nil
		}
	}
}

// entry reads what the folder at holds by the name, a file or a folder.
func (r *ownReader) entry(at, name string) error {
	p := path.Join(at, name)
	info, err := r.root.Lstat(p)
	if err != nil {
		return unread(p, err)
	}
	if !info.IsDir() && left(name) {
		return nil
	}
	if !utf8.ValidString(name) || strings.ContainsFunc(name, notSeen) {
		return fmt.Errorf("the name %q is not UTF-8, or holds a character that is not seen", p)
	}
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		return fmt.Errorf("%s is a link, and gradus follows none", p)
	case info.IsDir():
		if at == "." && name != imageFolder && name != exampleFolder {
			return errFolder(name)
		}
		if r.folders++; r.folders > maxFolders {
			return fmt.Errorf("the kit holds more than %d folders", maxFolders)
		}
		before := r.files
		if err := r.folder(p, info); err != nil {
			return err
		}
		if at == "." && r.files > before {
			r.read.folders = append(r.read.folders, name)
		}
		return nil
	case !info.Mode().IsRegular():
		return fmt.Errorf("%s is not a file", p)
	}
	if r.files++; r.files > maxFiles {
		return fmt.Errorf("the kit holds more than %d files", maxFiles)
	}
	content, err := r.file(p, info)
	if err != nil {
		return err
	}
	if r.size += len(content); r.size > maxAll {
		return fmt.Errorf("the files of the kit are more than %d KB in all", maxAll>>10)
	}
	r.read.files = append(r.read.files, File{Path: p, Content: content})
	return nil
}

// file reads the file at the path p, info being what was looked at there. It is opened without
// blocking, so that one made a pipe meanwhile does not hold the reading up.
func (r *ownReader) file(p string, info fs.FileInfo) ([]byte, error) {
	f, err := r.root.OpenFile(p, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, unread(p, err)
	}
	defer func() { _ = f.Close() }()
	if opened, err := f.Stat(); err != nil || !os.SameFile(info, opened) {
		return nil, errChanged
	}
	bound := maxFile
	if slices.Contains(contract, p) {
		bound = maxContract
	}
	content, err := io.ReadAll(io.LimitReader(f, int64(bound)+1))
	if err != nil {
		return nil, unread(p, err)
	}
	if len(content) > bound {
		return nil, fmt.Errorf("%s is larger than %d KB", p, bound>>10)
	}
	return content, nil
}

// unread says that what, a path in the kit's folder or the folder, could not be read, and why, with no
// path of the learner's disk; what is no longer there has changed.
func unread(what string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return errChanged
	}
	if failed := new(fs.PathError); errors.As(err, &failed) {
		err = failed.Err
	}
	if what == "." {
		what = "the folder"
	}
	return fmt.Errorf("%s cannot be read: %w", what, err)
}

// make makes the kit of the learner's own of what was read of its folder, named dir, or says why it is
// none: every fault found, and the first of them as the kit's Err.
func (o *Own) make(dir string, read contents) {
	o.Files, o.Hash = read.files, Hash(read.files)
	if o.Kit, o.Faults = ownKit(dir, read); len(o.Faults) > 0 {
		o.Kit, o.Err = Kit{}, o.Faults[0]
	}
}

// ownKit is the kit of the learner's own whose folder, named dir, holds what was read, by its id
// inside gradus: strictly, as kitOf reads a kit of this repository, its example among it, and within
// the bounds of what gradus takes from it; and every fault found, with one of which it is no kit.
func ownKit(dir string, read contents) (Kit, []error) {
	if !isOwnName(dir) {
		return Kit{}, []error{fmt.Errorf("the name of the folder, the kit's id, is not lowercase Latin letters, digits and hyphens, a letter first, %d at most", maxOwnID)}
	}
	kit, faults := kitAndFaults(dir, read, true)
	if n := utf8.RuneCountInString(kit.Tutor); n > maxTutor {
		faults = append(faults, fmt.Errorf("%s: the field tutor is %d characters, more than %d", descriptionFile, n, maxTutor))
	}
	// The learner confirms what they can open: a file gradus reads itself is text, the card's word for it.
	for _, file := range read.files {
		if (file.Path == imageFolder+"/"+dockerfile || slices.Contains(contract, file.Path)) && !isText(file.Content) {
			faults = append(faults, fmt.Errorf("%s is not text in UTF-8, so it could not be shown before the kit is confirmed", file.Path))
		}
	}
	if text, found := hiding(kit); found {
		faults = append(faults, fmt.Errorf("%q, which gradus shows before the kit is confirmed, holds a character that is not seen", text))
	}
	kit.ID = ownPrefix + kit.ID
	return kit, faults
}

// notSeen says whether the character is not seen, and may hide what is there or show it in another
// order or on another line: one of control or of format, a break of a line or of a paragraph, or one
// Unicode has a program draw as nothing, a selector of a variation among them.
func notSeen(c rune) bool {
	return unicode.In(c, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

// hiding is the first of the texts of the kit's card and of its tile that holds a character that is not seen, and
// whether there is one. YAML may write it by an escape, "\u202e", so that the file holds none and the
// card would show another command than the one that runs. The facts of the build may be of several
// lines.
func hiding(kit Kit) (string, bool) {
	texts := []string{kit.Name, kit.Purpose.En, kit.Purpose.Ru}
	for _, category := range kit.Categories {
		texts = append(texts, category.Name.En, category.Name.Ru)
	}
	for _, command := range kit.Commands.Commands {
		texts = append(append(texts, command.Run...), command.Flags...)
	}
	for _, host := range kit.Hosts {
		texts = append(append(texts, host.What.En, host.What.Ru), host.Hosts...)
	}
	for _, fact := range []language.Words{kit.Build.Contents, kit.Build.Time, kit.Build.Download, kit.Build.Disk} {
		for _, text := range []string{fact.En, fact.Ru} {
			if unseen([]byte(text)) {
				return text, true
			}
		}
	}
	for _, text := range texts {
		if strings.ContainsFunc(text, notSeen) {
			return text, true
		}
	}
	return "", false
}
