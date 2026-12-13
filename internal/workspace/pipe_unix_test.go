//go:build unix

package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestReadFileRefusesAPipe: a file made a pipe since it was listed is refused, not waited on.
func TestReadFileRefusesAPipe(t *testing.T) {
	c := newCourse(t, "lesson-1")
	if err := syscall.Mkfifo(filepath.Join(c.workspace, "lesson-1", "pipe"), 0o600); err != nil {
		t.Skipf("no pipe here: %v", err)
	}
	root, err := os.OpenRoot(c.workspace)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	done := make(chan error, 1)
	go func() {
		_, err := readFile(root, filepath.Join("lesson-1", "pipe"))
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, errNotRegular) {
			t.Errorf("readFile of a pipe = %v, want errNotRegular", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("readFile of a pipe waits")
	}
	got, err := Snap(c.workspace, "lesson-1")
	if err != nil || len(got.Omitted) != 1 || got.Omitted[0].Path != "lesson-1/pipe" {
		t.Errorf("Snap of a pipe = %+v, %v", got, err)
	}
}
