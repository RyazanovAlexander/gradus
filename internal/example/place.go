package example

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/disk"
	"github.com/RyazanovAlexander/gradus/kits"
)

// examplesFolder holds the folder of each run, in the folder of courses: Docker reaches it as it reaches
// a course's workspace/, which it may not do in the system's folder of temporary files. No course has
// such a name, nor a kit.
const examplesFolder = ".examples"

// lessonFolder is the folder of the kit's files that is the lesson, in the kit and in the folder of a run.
const lessonFolder = "example"

// place is where the folders of the runs are. A gradus holds the lock of the folder of each of its runs,
// which ends with the process: so another gradus over the same folder of courses tells one left by a
// gradus killed from one in use, whatever has the pid now.
type place struct{ courses string }

// put writes the files of the example among the kit's into a new folder, each executable, since a kit's
// files are read without their modes and an example may run a script of its own, and gives the path of
// the folder and what removes it.
func (p place) put(files []kits.File) (folder string, remove func() error, err error) {
	courses, err := os.OpenRoot(p.courses)
	if err != nil {
		return "", nil, err
	}
	name := path.Join(examplesFolder, rand.Text())
	unlock, err := p.make(courses, name)
	if err != nil {
		_ = courses.Close()
		return "", nil, err
	}
	remove = func() error {
		defer func() { _ = courses.Close() }()
		defer unlock()
		return p.erase(courses, name)
	}
	if err := write(courses, name, files); err != nil {
		return "", nil, errors.Join(err, remove())
	}
	folder, err = filepath.Abs(filepath.Join(p.courses, filepath.FromSlash(name)))
	if err != nil {
		return "", nil, errors.Join(err, remove())
	}
	return folder, remove, nil
}

// make makes the folder of a run and locks it. The folder of them all is held meanwhile, so that no
// gradus sweeps it before it is locked, or removes the folder of them all under it.
func (p place) make(courses *os.Root, name string) (unlock func(), err error) {
	for range 3 {
		if err = courses.MkdirAll(examplesFolder, 0o700); err != nil {
			return nil, err
		}
		release, _ := disk.LockFolder(filepath.Join(p.courses, examplesFolder), true)
		if err = courses.Mkdir(name, 0o700); err == nil {
			unlock, _ = disk.LockFolder(filepath.Join(p.courses, filepath.FromSlash(name)), true)
		}
		release()
		if !errors.Is(err, fs.ErrNotExist) {
			return unlock, err
		}
	}
	return nil, err
}

// write writes the files of the example, by paths the reading of a kit let through, into the folder at
// name, past which nothing of them leads.
func write(courses *os.Root, name string, files []kits.File) error {
	root, err := courses.OpenRoot(name)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.Mkdir(lessonFolder, 0o755); err != nil {
		return err
	}
	for _, file := range files {
		if !strings.HasPrefix(file.Path, lessonFolder+"/") {
			continue
		}
		if err := root.MkdirAll(path.Dir(file.Path), 0o755); err != nil {
			return err
		}
		f, err := root.OpenFile(file.Path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
		if err != nil {
			return err
		}
		_, err = f.Write(file.Content)
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return nil
}

// erase removes the folder of a run, one its command made read-only too, and that of them all once it is
// empty.
func (p place) erase(courses *os.Root, name string) error {
	err := courses.RemoveAll(name)
	if err != nil {
		_ = fs.WalkDir(courses.FS(), name, func(at string, entry fs.DirEntry, _ error) error {
			if entry != nil && entry.IsDir() {
				_ = courses.Chmod(at, 0o700)
			}
			return nil
		})
		err = courses.RemoveAll(name)
	}
	release, _ := disk.LockFolder(filepath.Join(p.courses, examplesFolder), true)
	defer release()
	_ = courses.Remove(examplesFolder)
	return err
}

// sweep removes the folders of the runs no gradus holds, which one killed left.
func (p place) sweep() error {
	courses, err := os.OpenRoot(p.courses)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = courses.Close() }()
	left, err := fs.ReadDir(courses.FS(), examplesFolder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	errs := []error{err}
	for _, entry := range left {
		errs = append(errs, p.sweepOne(courses, path.Join(examplesFolder, entry.Name())))
	}
	return errors.Join(errs...)
}

func (p place) sweepOne(courses *os.Root, name string) error {
	// Held, the folder of them all has none made and not yet locked.
	release, _ := disk.LockFolder(filepath.Join(p.courses, examplesFolder), true)
	unlock, free := disk.LockFolder(filepath.Join(p.courses, filepath.FromSlash(name)), false)
	release()
	if !free {
		return nil
	}
	defer unlock()
	return p.erase(courses, name)
}
