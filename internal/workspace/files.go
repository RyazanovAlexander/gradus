package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"unicode/utf8"
)

// FilesLimit is how many files of a lesson's folder Files names at most: more are counted, not
// named, so that a folder the learner filled with a build or a repository stays drawable. A
// snapshot names as many.
const FilesLimit = 200

// SnapshotLimit is how many bytes of text a snapshot of a lesson's folder holds in all: the files
// past it are named with their sizes, for the model to read with read_file.
const SnapshotLimit = 256 << 10

// File is a file of a lesson's folder: its path, with slashes, and its size in bytes.
type File struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// Listing is what a lesson's folder holds: its files, in the order of a walk of the folder — each
// folder's names in order, a subfolder's files at its name —, their paths from the folder, as many
// as the limit; how many more there are; and whether the folder is not there, the learner having
// deleted it.
type Listing struct {
	Files   []File `json:"files"`
	More    int    `json:"more"`
	Missing bool   `json:"missing"`
}

// Text is a file of a snapshot whose text it holds: its path from the workspace, with slashes, and
// its text.
type Text struct {
	Path string `json:"path"`
	Text string `json:"text"`
}

// Snapshot is a lesson's folder as the learner's check hands it in (DECISIONS.md, entry 32): the
// files whose text it holds; the files it names with their sizes alone — a file past ReadLimit or
// past SnapshotLimit in all, one that is not text, a link, anything but a regular file —; and how
// many files more it does not name, past FilesLimit. Paths are counted from the workspace, as
// read_file takes them, in the order of a walk of the folder.
type Snapshot struct {
	Files   []Text `json:"files"`
	Omitted []File `json:"omitted"`
	More    int    `json:"more"`
}

// Files lists the files of the lesson's folder dir, counted from the workspace, absolute, as
// read_file reads (DECISIONS.md, entry 32): it leaves nothing of the workspace and follows no link,
// so a link is not listed, nor what a link to a folder holds, and a link on the way to dir fails
// it. Only regular files are named, limit at most. A subfolder that cannot be read, or is gone
// since its folder was read — a build's, a folder of another user's —, is passed over, so that one
// such folder does not hide the rest.
func Files(workspace, dir string, limit int) (Listing, error) {
	out := Listing{Files: []File{}}
	missing, err := walk(workspace, dir, func(_ *os.Root, name string, entry fs.DirEntry) error {
		// A link is passed over: the walk does not go into one, and its target is not read.
		if !entry.Type().IsRegular() {
			return nil
		}
		if len(out.Files) >= limit {
			out.More++
			return nil
		}
		info, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			// Deleted since the folder was read: it is not there.
			return nil
		}
		if err != nil {
			return err
		}
		out.Files = append(out.Files, File{Path: name, Size: info.Size()})
		return nil
	})
	out.Missing = missing
	return out, err
}

// Snap is the snapshot of the lesson's folder dir, counted from the workspace, absolute: its folder
// read as Files reads it, and the text of its files read as read_file reads them, within the
// bounds. A link is named, not followed. A folder that is not there gives an empty snapshot.
func Snap(workspace, dir string) (Snapshot, error) {
	out := Snapshot{Files: []Text{}, Omitted: []File{}}
	folder, err := local(dir)
	if err != nil {
		return out, err
	}
	total := 0
	_, err = walk(workspace, dir, func(root *os.Root, name string, entry fs.DirEntry) error {
		if len(out.Files)+len(out.Omitted) >= FilesLimit {
			out.More++
			return nil
		}
		// The entry's own: a link's size is its own, not its target's.
		info, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		path := filepath.ToSlash(filepath.Join(folder, filepath.FromSlash(name)))
		omit := func() error {
			out.Omitted = append(out.Omitted, File{Path: path, Size: info.Size()})
			return nil
		}
		if !entry.Type().IsRegular() || info.Size() > ReadLimit || total+int(info.Size()) > SnapshotLimit {
			return omit()
		}
		data, err := readFile(root, filepath.FromSlash(name))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil
		case errors.Is(err, errNotRegular), errors.Is(err, errTooLarge):
			return omit()
		case err != nil:
			return err
		case !isText(data) || total+len(data) > SnapshotLimit:
			return omit()
		}
		total += len(data)
		out.Files = append(out.Files, Text{Path: path, Text: string(data)})
		return nil
	})
	return out, err
}

// The refusals of readFile, for a file that changed since it was listed.
var (
	errNotRegular = errors.New("not a regular file")
	errTooLarge   = errors.New("larger than read_file reads")
)

// readFile reads a regular file of root, ReadLimit bytes at most. It opens the file without
// blocking, so that one made a pipe since it was listed does not hold the reading up: a pipe is
// refused, not read.
func readFile(root *os.Root, name string) ([]byte, error) {
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errNotRegular
	}
	data, err := io.ReadAll(io.LimitReader(f, ReadLimit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > ReadLimit {
		return nil, errTooLarge
	}
	return data, nil
}

// isText says whether data is text: UTF-8 with no NUL.
func isText(data []byte) bool {
	return utf8.Valid(data) && bytes.IndexByte(data, 0) < 0
}

// walk visits what the lesson's folder dir, counted from the workspace, absolute, holds but its
// folders, as Files says it reads them: visit is given the folder opened as a root, each entry's
// path from the folder, with slashes, and the entry. It says whether the folder is not there.
func walk(workspace, dir string, visit func(root *os.Root, name string, entry fs.DirEntry) error) (bool, error) {
	path, err := local(dir)
	if err != nil {
		return false, err
	}
	root, err := os.OpenRoot(workspace)
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = root.Close() }()
	if err := unlinked(root, path); err != nil {
		return false, err
	}
	info, err := root.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return true, nil
	case err != nil:
		return false, err
	case !info.IsDir():
		return false, fmt.Errorf("%q is not a folder", dir)
	}
	folder, err := root.OpenRoot(path)
	if err != nil {
		return false, err
	}
	defer func() { _ = folder.Close() }()
	return false, fs.WalkDir(folder.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			if name != "." && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission)) {
				if entry != nil && entry.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			return err
		}
		if entry.IsDir() {
			return nil
		}
		return visit(folder, name, entry)
	})
}
