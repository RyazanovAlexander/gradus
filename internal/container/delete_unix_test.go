//go:build unix

package container

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

const otherCourse, thirdCourse = "2026-12-10-120000-efgh", "2026-12-10-120000-ijkl"

// lives starts the container of the course from the kit, and waits until it runs.
func (m *managed) lives(t *testing.T, id string, kit kits.Kit) {
	t.Helper()
	if _, err := m.started(t.Context(), id, kit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

// The containers of a kit deleted go, whatever page of their courses is open, each asked to end by itself
// first, and are waited for; that of another kit stays; and nothing of the kit starts again.
func TestTheContainersOfAKitDeletedGo(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.confirmed.Store("1")
	m.lives(t, testCourse, ownKit("1"))
	m.lives(t, otherCourse, ownKit("1"))
	m.lives(t, thirdCourse, testKit)
	changed, unwatch := m.Watch(testCourse)
	defer unwatch()
	drain(changed)

	m.confirmed.Store(deleted)
	if err := m.RemoveKit(t.Context(), "own-beads"); err != nil {
		t.Fatal(err)
	}
	told(t, changed)
	names := []string{Name(1000, testCourse), Name(1000, otherCourse)}
	for _, file := range []string{"stopped", "removed"} {
		got := m.docker.lines(file)
		slices.Sort(got)
		if !slices.Equal(got, names) {
			t.Errorf("%s are %q, want %q", file, got, names)
		}
	}
	if !slices.Contains(m.docker.lines("calls"), "stop -t 5 "+names[0]) {
		t.Errorf("docker was asked %q", m.docker.lines("calls"))
	}
	if _, _, lives := m.Living(testCourse, "own-beads"); lives {
		t.Error("the container of the kit deleted lives")
	}
	if state := m.State(t.Context(), thirdCourse, testKit); state.State != Running {
		t.Errorf("the container of another kit is %+v", state)
	}
	if _, err := m.Start(t.Context(), testCourse, ownKit("1"), t.TempDir()); !errors.Is(err, ErrAnotherVersion) {
		t.Errorf("a start of the kit deleted gives %v", err)
	}
	runs := len(m.docker.runs())
	if err := m.RemoveKit(t.Context(), "own-beads"); err != nil || len(m.docker.runs()) != runs || len(m.docker.lines("removed")) != 2 {
		t.Errorf("with nothing of the kit there, the removal gives %v", err)
	}
}

// A command the deletion of the kit cuts short does not end with a code, as if it had failed by itself: its
// caller takes the kit anew, and finds it gone.
func TestACommandCutByTheDeletionOfTheKit(t *testing.T) {
	for name, cut := range map[string]string{
		"killed":         "exit 137",
		"ended at once":  "exit 0",
		"refused so":     "echo 'Error response from daemon: container is not running' >&2; exit 1",
		"asked for gone": "echo 'Error response from daemon: No such container' >&2; exit 125",
	} {
		t.Run(name, func(t *testing.T) {
			m := manager(t, time.Minute)
			m.confirmed.Store("1")
			m.docker.write("exec.sh", "touch \"$dir/runs\"\nwhile [ ! -f \"$dir/gone-"+Name(1000, testCourse)+"\" ]; do sleep 0.02; done\n"+cut+"\n")
			ended := make(chan error, 1)
			go func() {
				_, err := m.Exec(context.Background(), testCourse, ownKit("1"), t.TempDir(), ".", []string{"count"}, time.Minute)
				ended <- err
			}()
			for deadline := time.Now().Add(5 * time.Second); m.docker.lines("runs") == nil; time.Sleep(10 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatal("the command does not run")
				}
			}
			m.confirmed.Store(deleted)
			if err := m.RemoveKit(t.Context(), "own-beads"); err != nil {
				t.Fatal(err)
			}
			if err := <-ended; !errors.Is(err, ErrAnotherVersion) {
				t.Errorf("the command cut gives %v", err)
			}
		})
	}
}

// A container Docker does not remove is told of, and waited for no longer than asked.
func TestAContainerOfAKitDeletedThatStays(t *testing.T) {
	m := manager(t, time.Minute)
	m.confirmed.Store("1")
	m.lives(t, testCourse, ownKit("1"))
	m.docker.script(strings.Replace(m.docker.read(t, "docker.sh"), "rm) shift;", "rm) if [ -f \"$dir/busy\" ]; then echo busy >&2; exit 1; fi; shift;", 1))
	m.docker.write("busy", "")
	if err := m.RemoveKit(t.Context(), "own-beads"); err == nil || !strings.Contains(err.Error(), Name(1000, testCourse)+" was not removed") {
		t.Errorf("the removal gives %v", err)
	}
	// Asked again, it is tried again, and is over once Docker removes it.
	if err := m.RemoveKit(t.Context(), "own-beads"); err == nil {
		t.Error("the container is said to be removed")
	}
	if err := os.Remove(filepath.Join(m.docker.dir, "busy")); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := m.RemoveKit(t.Context(), "own-beads"); err != nil {
			t.Error(err)
		}
	}
	if removed := m.docker.lines("removed"); !slices.Equal(removed, []string{Name(1000, testCourse)}) {
		t.Errorf("removed are %q", removed)
	}

	m = manager(t, time.Minute)
	m.confirmed.Store("1")
	m.lives(t, testCourse, ownKit("1"))
	m.docker.script(strings.Replace(m.docker.read(t, "docker.sh"), "stop) ", "stop) sleep 1; ", 1))
	ending, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	if err := m.RemoveKit(ending, "own-beads"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("the removal waited for gives %v", err)
	}

	// Nor is it waited for while what a gradus before left is being removed.
	waiting := &Manager{cleaned: make(chan struct{})}
	if err := waiting.RemoveKit(ending, "own-beads"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("before the containers left are removed it gives %v", err)
	}
}

// A container that stayed once is no matter of the deletion any more when another of its course has its
// name: the course went on to another kit, and its container lives.
func TestTheNextContainerOfACourseIsNotRemoved(t *testing.T) {
	m := manager(t, time.Minute)
	m.confirmed.Store("1")
	m.lives(t, testCourse, ownKit("1"))
	m.docker.script(strings.Replace(m.docker.read(t, "docker.sh"), "rm) shift;", "rm) if [ -f \"$dir/busy\" ]; then echo busy >&2; exit 1; fi; shift;", 1))
	m.docker.write("busy", "")
	m.Rekit(testCourse, testKit.ID)
	m.lives(t, testCourse, testKit)
	if err := os.Remove(filepath.Join(m.docker.dir, "busy")); err != nil {
		t.Fatal(err)
	}
	m.confirmed.Store(deleted)
	if err := m.RemoveKit(t.Context(), "own-beads"); err != nil {
		t.Error(err)
	}
	if removed := m.docker.lines("removed"); len(removed) != 0 {
		t.Errorf("removed are %q", removed)
	}
	if state := m.State(t.Context(), testCourse, testKit); state.State != Running {
		t.Errorf("the container of the other kit is %+v", state)
	}

	// Nor is it touched while the other starts, and the name is not free yet.
	m.mu.Lock()
	m.stuck[testCourse] = "own-beads"
	m.mu.Unlock()
	if err := m.RemoveKit(t.Context(), "own-beads"); err != nil || len(m.docker.lines("removed")) != 0 {
		t.Errorf("the removal gives %v, and removed are %q", err, m.docker.lines("removed"))
	}
}

// read is a file of the fake's folder.
func (f *fakeDocker) read(t *testing.T, name string) string {
	t.Helper()
	return strings.Join(f.lines(name), "\n") + "\n"
}
