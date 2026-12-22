// Package disk writes the small files gradus keeps beside the courses — the settings and the marks
// of the learner's own kits —, so that one is whole whenever it is read.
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
