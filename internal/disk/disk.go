// Package disk writes the small files gradus keeps beside the courses — the settings, the marks of the
// learner's own kits and the files of those —, so that one is whole whenever it is read, and locks a folder
// for one gradus of several.
package disk

import (
	"os"
	"path/filepath"
)

// Replace writes the content in the place of the file at the path, whose folder is there: whole, into
// a file beside it first, then in its place, so that a gradus stopped while it writes leaves the old
// file or the new, never half of one.
func Replace(path string, content []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	written := file.Name()
	defer func() { _ = os.Remove(written) }()
	_, err = file.Write(content)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(written, path)
}

// Create writes the content into a new file at the path in root, whose folder is there, and brings it
// to the disk.
func Create(root *os.Root, path string, content []byte) error {
	file, err := root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	return err
}

// SyncFolder brings the names in the folder at the path in root to the disk, where the system can: some
// have no such call for a folder.
func SyncFolder(root *os.Root, path string) {
	if folder, err := root.Open(path); err == nil {
		_ = folder.Sync()
		_ = folder.Close()
	}
}

// RemoveAll removes what is at the path in root, whole: a folder whose owner may not write it, or one
// inside it, too. A link is removed, not what it leads to.
func RemoveAll(root *os.Root, path string) error {
	err := root.RemoveAll(path)
	if err != nil {
		permit(root, path)
		err = root.RemoveAll(path)
	}
	return err
}

// permit lets the owner of the folder at the path in root, and of those inside it, change them.
func permit(root *os.Root, at string) {
	if info, err := root.Lstat(at); err != nil || !info.IsDir() {
		return
	}
	_ = root.Chmod(at, 0o700)
	folder, err := root.Open(at)
	if err != nil {
		return
	}
	entries, _ := folder.ReadDir(-1)
	_ = folder.Close()
	for _, entry := range entries {
		permit(root, filepath.Join(at, entry.Name()))
	}
}
