//go:build unix

package container

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
)

// The container of a course another gradus has bears the name this one's would: it is neither started
// over nor removed, nor is its log read.
func TestTheContainerOfACourseAnotherGradusHasIsLeftAlone(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("logs", "the other gradus's log\n")
	asked := make(chan string, 2)
	elsewhere := true
	m.takes = func(id string) error {
		asked <- id
		if elsewhere {
			return errors.New("another gradus has it")
		}
		return nil
	}
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	crashed := m.until(t, Crashed)
	if !strings.Contains(crashed.Error, "another gradus has it") || len(crashed.Output) != 0 || crashed.ExitCode != nil {
		t.Errorf("the crash is %+v", crashed)
	}
	if id := <-asked; id != testCourse {
		t.Errorf("the course taken is %q", id)
	}
	if err := m.Remove(context.Background(), testCourse); err != nil {
		t.Errorf("Remove = %v", err)
	}
	if calls := m.docker.lines("calls"); slices.ContainsFunc(calls, func(call string) bool {
		return strings.HasPrefix(call, "run") || strings.HasPrefix(call, "logs") || strings.Contains(call, Name(1000, testCourse))
	}) {
		t.Errorf("docker was asked %q", calls)
	}

	// Once the other has stopped, the button that restarts the IDE starts it.
	m.mu.Lock()
	delete(m.deleted, testCourse)
	m.mu.Unlock()
	elsewhere = false
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
}

// A stop that comes while the course is being taken removes no container by its name.
func TestAStopBeforeTheCourseIsTakenRemovesNothing(t *testing.T) {
	for _, refused := range []bool{true, false} {
		m := manager(t, time.Minute)
		asked, answer := make(chan struct{}), make(chan error)
		m.takes = func(string) error {
			close(asked)
			return <-answer
		}
		if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
			t.Fatal(err)
		}
		<-asked
		m.mu.Lock()
		b := m.courses[testCourse].box
		m.retire(m.courses[testCourse])
		m.mu.Unlock()
		// The stop has run by the time the box's context has ended, but for its last step.
		<-b.ctx.Done()
		time.Sleep(50 * time.Millisecond)
		if removed := m.docker.lines("removed"); len(removed) != 0 {
			t.Errorf("before the course was taken, docker removed %q", removed)
		}
		var err error
		if refused {
			err = errors.New("another gradus has it")
		}
		answer <- err
		select {
		case <-b.gone:
		case <-time.After(5 * time.Second):
			t.Fatal("the box did not end")
		}
		if removed := m.docker.lines("removed"); refused && len(removed) != 0 {
			t.Errorf("refused the course, docker removed %q", removed)
		}
		if state := m.State(context.Background(), testCourse, testKit); state.State != image.Built {
			t.Errorf("the state after the stop is %+v", state)
		}
	}
}

// A start refused while another gradus had the course is no crash of the kit's: the model's command, which
// comes once this gradus has the course, starts the container, and a goal told anew forgets the refusal.
func TestARefusalOfTheCourseIsForgottenOnceItIsTaken(t *testing.T) {
	refused := func(t *testing.T) *managed {
		m := manager(t, time.Minute)
		first := make(chan struct{}, 1)
		first <- struct{}{}
		m.takes = func(string) error {
			select {
			case <-first:
				return errors.New("another gradus has it")
			default:
				return nil
			}
		}
		t.Cleanup(m.Hold(testCourse))
		if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
			t.Fatal(err)
		}
		m.until(t, Crashed)
		return m
	}
	t.Run("by a command", func(t *testing.T) {
		m := refused(t)
		m.docker.write("exec.sh", "echo done\n")
		if res, err := m.Exec(context.Background(), testCourse, testKit, t.TempDir(), ".", []string{"go", "test"}, time.Minute); err != nil || res.Code != 0 {
			t.Errorf("the command gave %+v, %v", res, err)
		}
	})
	t.Run("by the kit told", func(t *testing.T) {
		m := refused(t)
		m.Rekit(testCourse, testKit.ID)
		if state := m.State(context.Background(), testCourse, testKit); state.State != image.Built {
			t.Errorf("the state is %+v, want the image's", state)
		}
	})
}

// A deletion refuses the course to a start under way: the container before it is waited for all the same,
// and one that Docker did not remove is said.
func TestADeletionWaitsForTheContainerBeforeAStartRefused(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	folder := t.TempDir()
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.takes = func(string) error { return errors.New("the course is being deleted") }
	m.docker.script(strings.Replace(fmt.Sprintf(fakeScript, m.docker.dir), "rm) shift", "rm) sleep 0.5; echo 'the daemon does not answer' >&2; exit 1; shift", 1))
	m.mu.Lock()
	m.retire(m.courses[testCourse])
	m.mu.Unlock()
	if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
		t.Fatal(err)
	}
	if err := m.Remove(context.Background(), testCourse); err == nil || !strings.Contains(err.Error(), "the daemon does not answer") {
		t.Errorf("Remove = %v, want why the container before is there still", err)
	}
	m.docker.script(fmt.Sprintf(fakeScript, m.docker.dir))
}
