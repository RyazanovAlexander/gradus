//go:build unix

package container

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
)

func TestADeletedCourseLosesItsContainerWithAPageOpen(t *testing.T) {
	m := manager(t, time.Minute)
	release := m.Hold(testCourse)
	defer release()
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)

	if err := m.Remove(context.Background(), testCourse); err != nil {
		t.Fatal(err)
	}

	if got := m.docker.lines("removed"); len(got) != 1 || got[0] != Name(1000, testCourse) {
		t.Fatalf("the containers removed are %q, want the course's", got)
	}
	if got := m.State(context.Background(), testCourse, testKit); got.State != image.Built {
		t.Errorf("after the removal the course is %+v, want the image's state", got)
	}
	if m.Transport(testCourse) != nil {
		t.Error("a container removed has a bridge")
	}
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); !errors.Is(err, ErrDeleted) {
		t.Errorf("a start after the deletion gave %v, want ErrDeleted", err)
	}
	if _, err := m.Exec(context.Background(), testCourse, testKit, t.TempDir(), ".", []string{"go", "test"}, time.Second); !errors.Is(err, ErrDeleted) {
		t.Errorf("a command after the deletion gave %v, want ErrDeleted", err)
	}
	if runs := strings.Count(strings.Join(m.docker.lines("calls"), "\n"), "run "); runs != 1 {
		t.Errorf("docker run ran %d times, want once", runs)
	}
}

func TestADeletedCourseWithNoContainerAsksDockerNothing(t *testing.T) {
	m := manager(t, time.Minute)
	<-m.cleaned
	before := len(m.docker.lines("calls"))
	if err := m.Remove(context.Background(), testCourse); err != nil {
		t.Fatal(err)
	}
	if after := m.docker.lines("calls"); len(after) != before {
		t.Errorf("the removal asked docker %q", after[before:])
	}
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); !errors.Is(err, ErrDeleted) {
		t.Errorf("a start after the deletion gave %v, want ErrDeleted", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.courses) != 0 {
		t.Errorf("the manager keeps %d courses", len(m.courses))
	}
}

func TestADeletionDuringTheRunMakesNoWorkspace(t *testing.T) {
	m := manager(t, time.Minute)
	// docker run that takes its time: the course is deleted while it runs.
	slow := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "run)\n", "run)\n    sleep 0.3\n", 1)
	m.docker.script(slow)
	folder := filepath.Join(t.TempDir(), "workspace")
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)

	if err := m.Remove(context.Background(), testCourse); err != nil {
		t.Fatal(err)
	}
	// The removal has waited for the run to end: nothing makes the folder after it.
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if _, err := os.Stat(folder); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the workspace is made after the removal: %v", err)
	}
	m.removed(t, 1)
}

func TestARemovalThatHangsEndsWithItsContext(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	hang := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "rm) ", "rm) sleep 30; ", 1)
	m.docker.script(hang)
	waiting, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := m.Remove(waiting, testCourse); err == nil || !strings.Contains(err.Error(), "was not removed") {
		t.Errorf("a removal that hung gave %v", err)
	}
}

func TestACrashedContainerOfADeletedCourseIsNotStartedAgain(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("run-fails", "no space left on device")
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Crashed)
	if err := m.Remove(context.Background(), testCourse); err != nil {
		t.Fatal(err)
	}
	if got := m.State(context.Background(), testCourse, testKit); got.State != image.Built {
		t.Errorf("after the removal the course is %+v, want the image's state", got)
	}
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); !errors.Is(err, ErrDeleted) {
		t.Errorf("a start after the deletion gave %v, want ErrDeleted", err)
	}
}

func TestARemovalThatFailsSaysSoAndGivesTheCourseBack(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	fails := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "rm) ", "rm) echo 'Error response from daemon: the daemon is busy' >&2; exit 1; ", 1)
	m.docker.script(fails)

	if err := m.Remove(context.Background(), testCourse); err == nil || !strings.Contains(err.Error(), "the daemon is busy") {
		t.Fatalf("a removal that failed gave %v", err)
	}
	// The course is not deleted: its container may start again.
	m.docker.script(fmt.Sprintf(fakeScript, m.docker.dir))
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); errors.Is(err, ErrDeleted) {
		t.Errorf("a start after the failed removal gave %v", err)
	}
}

func TestAContainerThatIsNotThereIsRemoved(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	gone := strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "rm) ", "rm) echo 'Error response from daemon: No such container: x' >&2; touch \"$dir/gone-$3\"; exit 1; ", 1)
	m.docker.script(gone)
	if err := m.Remove(context.Background(), testCourse); err != nil {
		t.Fatalf("the removal of a container that is not there gave %v", err)
	}
}
