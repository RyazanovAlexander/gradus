package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// The paths of a course's workspace/ that the lesson's page may show in the course's environment
// (DECISIONS.md, entry 35, the paths of the lesson's files): inline code of the tutor's text whose
// text is one of them is a link there. gradus reads them from the workspace itself, so that what is
// a link is what is there, not what looks like a path; a link of the file system is never one, nor
// what lies past it, as the model's tools follow none.

// PathsLimit is how many paths of the workspace Paths gives at most: a folder the learner filled
// with a build or a repository stays within bounds, and what is past it is no link.
const PathsLimit = 5000

// Path is a path of the workspace, with slashes, counted from it, and whether it is a folder.
type Path struct {
	Path string
	Dir  bool
}

// Paths is what the workspace holds — its files and folders, not itself —, in the order of a walk,
// at most limit of them. A link is passed over, and so is what it leads to; a folder that cannot be
// read, or is gone since its folder was read, is passed over too. A workspace that is not there
// holds nothing.
func Paths(workspace string, limit int) ([]Path, error) {
	root, err := os.OpenRoot(workspace)
	if errors.Is(err, fs.ErrNotExist) {
		return []Path{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	out := []Path{}
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			if name != "." && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission)) {
				if entry != nil && entry.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			return err
		}
		if name == "." || (!entry.IsDir() && !entry.Type().IsRegular()) {
			return nil
		}
		if len(out) == limit {
			return fs.SkipAll
		}
		out = append(out, Path{Path: name, Dir: entry.IsDir()})
		return nil
	})
	return out, err
}

// CheckShow checks a path the lesson's page asks to show, counted from the workspace, with slashes:
// inside the workspace, through no link, and there, a file or a folder. It gives the path cleaned,
// with slashes, and whether it is a folder; a path that is not there is fs.ErrNotExist.
func CheckShow(workspace, path string) (string, bool, error) {
	if strings.Contains(path, `\`) {
		return "", false, fmt.Errorf("%q is no path of the workspace: its separator is the slash", path)
	}
	name, err := local(filepath.FromSlash(path))
	if err != nil {
		return "", false, err
	}
	if name == "." {
		return "", false, errors.New("the workspace itself is not shown")
	}
	root, err := openRoot(workspace)
	if err != nil {
		return "", false, fmt.Errorf("%w: %w", fs.ErrNotExist, err)
	}
	defer func() { _ = root.Close() }()
	if err := unlinked(root, name); err != nil {
		return "", false, err
	}
	info, err := root.Lstat(name)
	switch {
	case err != nil:
		return "", false, err
	case !info.IsDir() && !info.Mode().IsRegular():
		return "", false, fmt.Errorf("%q is neither a file nor a folder", path)
	}
	return filepath.ToSlash(name), info.IsDir(), nil
}
