package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFiles(t *testing.T) {
	c := newCourse(t, "lesson-1")
	lesson := filepath.Join(c.workspace, "lesson-1")
	write(t, filepath.Join(lesson, "task.md"), "# task\n")
	write(t, filepath.Join(lesson, "counter.go"), "package counter\n")
	write(t, filepath.Join(lesson, "sub", "deep.go"), "")
	write(t, filepath.Join(c.outside, "secret"), "outside")
	write(t, filepath.Join(c.outside, "dir", "secret"), "outside")
	// Links, to a file and a folder outside the workspace and to a file inside it, are not listed.
	for name, target := range map[string]string{
		"to-file":   filepath.Join(c.outside, "secret"),
		"to-folder": filepath.Join(c.outside, "dir"),
		"to-task":   filepath.Join(lesson, "task.md"),
	} {
		if err := os.Symlink(target, filepath.Join(lesson, name)); err != nil {
			t.Fatal(err)
		}
	}

	got, err := Files(c.workspace, "lesson-1", FilesLimit)
	if err != nil {
		t.Fatal(err)
	}
	want := Listing{Files: []File{
		{Path: "counter.go", Size: 16},
		{Path: "sub/deep.go", Size: 0},
		{Path: "task.md", Size: 7},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %+v, want %+v", got, want)
	}
}

func TestFilesLimit(t *testing.T) {
	c := newCourse(t, "lesson-1")
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		write(t, filepath.Join(c.workspace, "lesson-1", name), name)
	}
	got, err := Files(c.workspace, "lesson-1", 2)
	if err != nil {
		t.Fatal(err)
	}
	want := Listing{Files: []File{{Path: "a", Size: 1}, {Path: "b", Size: 1}}, More: 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %+v, want %+v", got, want)
	}
}

func TestFilesEmpty(t *testing.T) {
	c := newCourse(t, "lesson-1")
	got, err := Files(c.workspace, "lesson-1", FilesLimit)
	if err != nil {
		t.Fatal(err)
	}
	if got.Files == nil || len(got.Files) != 0 || got.Missing {
		t.Errorf("Files = %+v, want no file, an empty list", got)
	}
}

func TestFilesMissing(t *testing.T) {
	c := newCourse(t, "")
	for _, workspace := range []string{c.workspace, filepath.Join(c.outside, "no-workspace")} {
		got, err := Files(workspace, "lesson-1", FilesLimit)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Missing || got.Files == nil {
			t.Errorf("Files(%s) = %+v, want the folder missing", workspace, got)
		}
	}
}

func TestFilesPassOverAFolderThatCannotBeRead(t *testing.T) {
	c := newCourse(t, "lesson-1")
	lesson := filepath.Join(c.workspace, "lesson-1")
	write(t, filepath.Join(lesson, "a.go"), "a")
	write(t, filepath.Join(lesson, "closed", "secret.go"), "s")
	write(t, filepath.Join(lesson, "z.go"), "z")
	closed := filepath.Join(lesson, "closed")
	if err := os.Chmod(closed, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0o700) })
	if _, err := os.ReadDir(closed); err == nil {
		t.Skip("the folder is read all the same: the tests run as root")
	}
	got, err := Files(c.workspace, "lesson-1", FilesLimit)
	if err != nil {
		t.Fatal(err)
	}
	want := Listing{Files: []File{{Path: "a.go", Size: 1}, {Path: "z.go", Size: 1}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %+v, want %+v", got, want)
	}
}

func TestFilesRefused(t *testing.T) {
	c := newCourse(t, "")
	write(t, filepath.Join(c.workspace, "file"), "x")
	write(t, filepath.Join(c.outside, "lesson", "secret"), "outside")
	if err := os.Symlink(filepath.Join(c.outside), filepath.Join(c.workspace, "link")); err != nil {
		t.Fatal(err)
	}
	for dir, says := range map[string]string{
		"../outside":   "no path inside the workspace",
		"/etc":         "no path inside the workspace",
		"link/lesson":  "is a link",
		"link":         "is a link",
		"file":         "is not a folder",
		"file/lesson":  "not a directory",
		"":             "no path inside the workspace",
		"lesson/../..": "no path inside the workspace",
	} {
		_, err := Files(c.workspace, dir, FilesLimit)
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("Files(%q) = %v, want an error that says %q", dir, err, says)
		}
	}
}

func TestSnap(t *testing.T) {
	c := newCourse(t, "lessons/one")
	lesson := filepath.Join(c.workspace, "lessons", "one")
	write(t, filepath.Join(lesson, "counter.go"), "package counter\n")
	write(t, filepath.Join(lesson, "binary"), "a\x00b")
	write(t, filepath.Join(lesson, "latin1"), "caf\xe9")
	write(t, filepath.Join(lesson, "large"), strings.Repeat("x", ReadLimit+1))
	write(t, filepath.Join(lesson, "sub", "task.md"), "# Задача\n")
	write(t, filepath.Join(lesson, "sub", "empty"), "")
	write(t, filepath.Join(c.outside, "secret"), "outside")
	// Links, to a file outside the workspace and to a file inside it, are named, not read.
	for name, target := range map[string]string{
		"to-secret":  filepath.Join(c.outside, "secret"),
		"to-counter": filepath.Join(lesson, "counter.go"),
	} {
		if err := os.Symlink(target, filepath.Join(lesson, name)); err != nil {
			t.Fatal(err)
		}
	}
	size := func(name string) int64 {
		info, err := os.Lstat(filepath.Join(lesson, name))
		if err != nil {
			t.Fatal(err)
		}
		return info.Size()
	}

	got, err := Snap(c.workspace, "lessons/one/")
	if err != nil {
		t.Fatal(err)
	}
	want := Snapshot{
		Files: []Text{
			{Path: "lessons/one/counter.go", Text: "package counter\n"},
			{Path: "lessons/one/sub/empty", Text: ""},
			{Path: "lessons/one/sub/task.md", Text: "# Задача\n"},
		},
		Omitted: []File{
			{Path: "lessons/one/binary", Size: 3},
			{Path: "lessons/one/large", Size: ReadLimit + 1},
			{Path: "lessons/one/latin1", Size: 4},
			{Path: "lessons/one/to-counter", Size: size("to-counter")},
			{Path: "lessons/one/to-secret", Size: size("to-secret")},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Snap = %+v, want %+v", got, want)
	}
}

func TestSnapBounds(t *testing.T) {
	c := newCourse(t, "lesson-1")
	lesson := filepath.Join(c.workspace, "lesson-1")
	// Five files of 60 KiB: four fit in the text of a snapshot, the fifth does not, and a small one
	// after it still does.
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		write(t, filepath.Join(lesson, name), strings.Repeat(name, 60<<10))
	}
	write(t, filepath.Join(lesson, "f"), "small")
	got, err := Snap(c.workspace, "lesson-1")
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, f := range got.Files {
		texts = append(texts, f.Path)
	}
	if want := []string{"lesson-1/a", "lesson-1/b", "lesson-1/c", "lesson-1/d", "lesson-1/f"}; !reflect.DeepEqual(texts, want) {
		t.Errorf("the files with their text: %v, want %v", texts, want)
	}
	if want := []File{{Path: "lesson-1/e", Size: 60 << 10}}; !reflect.DeepEqual(got.Omitted, want) || got.More != 0 {
		t.Errorf("omitted %+v and %d more, want %+v and none", got.Omitted, got.More, want)
	}

	for i := range FilesLimit {
		write(t, filepath.Join(lesson, "many", fmt.Sprintf("%03d", i)), "x")
	}
	got, err = Snap(c.workspace, "lesson-1")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(got.Files) + len(got.Omitted); n != FilesLimit || got.More != 6 {
		t.Errorf("%d files named and %d more, want %d and 6", n, got.More, FilesLimit)
	}
}

func TestSnapMissingAndRefused(t *testing.T) {
	c := newCourse(t, "")
	got, err := Snap(c.workspace, "lesson-1")
	if err != nil || got.Files == nil || got.Omitted == nil || len(got.Files)+len(got.Omitted)+got.More != 0 {
		t.Errorf("Snap of no folder = %+v, %v; want an empty snapshot", got, err)
	}
	if err := os.Symlink(c.outside, filepath.Join(c.workspace, "link")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(c.outside, "lesson", "secret"), "outside")
	for dir, says := range map[string]string{
		"../outside":  "no path inside the workspace",
		"link/lesson": "is a link",
	} {
		if _, err := Snap(c.workspace, dir); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("Snap(%q) = %v, want an error that says %q", dir, err, says)
		}
	}
}

func TestReadFileChangedSinceListed(t *testing.T) {
	c := newCourse(t, "lesson-1")
	lesson := filepath.Join(c.workspace, "lesson-1")
	write(t, filepath.Join(lesson, "large"), strings.Repeat("x", ReadLimit+1))
	if err := os.MkdirAll(filepath.Join(lesson, "folder"), 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(lesson)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	for name, want := range map[string]error{"large": errTooLarge, "folder": errNotRegular, "gone": fs.ErrNotExist} {
		if _, err := readFile(root, name); !errors.Is(err, want) {
			t.Errorf("readFile(%s) = %v, want %v", name, err, want)
		}
	}
}
