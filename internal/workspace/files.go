package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// FilesLimit is how many files of a lesson's folder Files names at most: more are counted, not
// named, so that a folder the learner filled with a build or a repository stays drawable.
const FilesLimit = 200

// File is a file of a lesson's folder: its path from the folder, with slashes, and its size in
// bytes.
type File struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// Listing is what a lesson's folder holds: its files, in the order of a walk of the folder — each
// folder's names in order, a subfolder's files at its name —, as many as the limit; how many more
// there are; and whether the folder is not there, the learner having deleted it.
type Listing struct {
	Files   []File `json:"files"`
	More    int    `json:"more"`
	Missing bool   `json:"missing"`
}

// Files lists the files of the lesson's folder dir, counted from the workspace, absolute, as
// read_file reads (DECISIONS.md, entry 32): it leaves nothing of the workspace and follows no link,
// so a link is not listed, nor what a link to a folder holds, and a link on the way to dir fails
// it. Only regular files are named, limit at most. A subfolder that cannot be read, or is gone
// since its folder was read — a build's, a folder of another user's —, is passed over, so that one
// such folder does not hide the rest.
func Files(workspace, dir string, limit int) (Listing, error) {
	out := Listing{Files: []File{}}
	path, err := local(dir)
	if err != nil {
		return out, err
	}
	root, err := os.OpenRoot(workspace)
	if errors.Is(err, fs.ErrNotExist) {
		out.Missing = true
		return out, nil
	}
	if err != nil {
		return out, err
	}
	defer func() { _ = root.Close() }()
	if err := unlinked(root, path); err != nil {
		return out, err
	}
	info, err := root.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		out.Missing = true
		return out, nil
	case err != nil:
		return out, err
	case !info.IsDir():
		return out, fmt.Errorf("%q is not a folder", dir)
	}
	folder, err := root.OpenRoot(path)
	if err != nil {
		return out, err
	}
	defer func() { _ = folder.Close() }()
	err = fs.WalkDir(folder.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			if name != "." && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission)) {
				if entry != nil && entry.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			return err
		}
		// A link is passed over: WalkDir does not go into one, and its target is not read.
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
		out.Files = append(out.Files, File{Path: filepath.ToSlash(name), Size: info.Size()})
		return nil
	})
	return out, err
}
