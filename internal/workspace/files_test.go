package workspace

import (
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
