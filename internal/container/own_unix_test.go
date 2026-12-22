//go:build unix

package container

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

// runs are the containers the fake docker ran, by the arguments of each run.
func (f *fakeDocker) runs() []string {
	return slices.DeleteFunc(f.lines("calls"), func(call string) bool { return !strings.HasPrefix(call, "run ") })
}

// A kit of the learner's own that is not confirmed starts no container and runs no command, whoever
// gives it (DECISIONS.md, entry 45); and it stops none: the one that runs from a version confirmed
// before is of files the learner confirmed.
func TestAKitNotConfirmedStartsAndStopsNothing(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("exec.sh", "echo ran\n")
	folder := t.TempDir()
	refused := func() {
		t.Helper()
		if got, err := m.Start(t.Context(), testCourse, ownKit(""), folder); err != nil || got.State != NoKit {
			t.Errorf("a start of a kit not confirmed gave %+v, %v", got, err)
		}
		if res, err := m.Exec(t.Context(), testCourse, ownKit(""), folder, ".", []string{"count"}, time.Minute); err == nil {
			t.Errorf("a command of a kit not confirmed gave %+v", res)
		}
	}
	refused()
	if runs := m.docker.runs(); len(runs) != 0 {
		t.Errorf("containers ran: %q", runs)
	}

	first := ownKit("1")
	m.confirmed.Store("1")
	if res, err := m.Exec(t.Context(), testCourse, first, folder, ".", []string{"count"}, time.Minute); err != nil || res.Output != "ran\n" {
		t.Fatalf("a command of a kit confirmed gave %+v, %v", res, err)
	}
	refused()
	if len(m.docker.lines("removed")) != 0 || len(m.docker.runs()) != 1 {
		t.Errorf("the container was removed %d times, and %d ran", len(m.docker.lines("removed")), len(m.docker.runs()))
	}
	if state, kit, lives := m.Living(testCourse, "own-beads"); !lives || state.State != Running || !kit.Is(first) {
		t.Errorf("the container that lives is %+v of %q, %v", state, kit.Confirmed, lives)
	}
	for _, id := range []string{"", "beads"} {
		if _, _, lives := m.Living(testCourse, id); lives {
			t.Errorf("a container of the kit %q lives", id)
		}
	}
	if _, _, lives := m.Living("2026-12-10-120000-none", "own-beads"); lives {
		t.Error("a container of another course lives")
	}
}

// Another version of the kit confirmed is another kit: the next start, and the next command, stop the
// container of the version before and run in one of theirs, though both have one image, since what
// widens the boundary is of the version (DECISIONS.md, entry 45). The same version stops nothing.
func TestAnotherVersionOfAKitStopsTheContainer(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("exec.sh", "echo ran\n")
	folder := t.TempDir()
	first, second := ownKit("1"), ownKit("2")
	first.Container.Widen = []kits.Widening{kits.TUN}
	started := func(kit kits.Kit) {
		t.Helper()
		m.confirmed.Store(kit.Confirmed)
		if _, err := m.Start(t.Context(), testCourse, kit, folder); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for m.State(t.Context(), testCourse, kit).State != Running {
			if time.Now().After(deadline) {
				t.Fatalf("the container is %+v", m.State(t.Context(), testCourse, kit))
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	started(first)
	started(first)
	if runs := m.docker.runs(); len(runs) != 1 || !strings.Contains(runs[0], "/dev/net/tun") {
		t.Fatalf("the first version ran %q", runs)
	}
	if got := m.State(t.Context(), testCourse, second); got.State == Running {
		t.Errorf("the second version is %+v by the container of the first", got)
	}
	started(second)
	m.removed(t, 1)
	if runs := m.docker.runs(); len(runs) != 2 || strings.Contains(runs[1], "/dev/net/tun") {
		t.Fatalf("the second version ran %q", runs)
	}
	m.confirmed.Store("1")
	if res, err := m.Exec(t.Context(), testCourse, first, folder, ".", []string{"count"}, time.Minute); err != nil || res.Output != "ran\n" {
		t.Errorf("a command of the version put back gave %+v, %v", res, err)
	}
	m.removed(t, 2)
	if runs := m.docker.runs(); len(runs) != 3 || !strings.Contains(runs[2], "/dev/net/tun") {
		t.Errorf("the version put back ran %q", runs)
	}
}

// A command and a start that took the kit before another version was confirmed, and waited for Docker
// meanwhile, neither stop the container of the version confirmed nor start one of theirs.
func TestAVersionReplacedDoesNotTakeTheContainerBack(t *testing.T) {
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	m.docker.write("exec.sh", "echo ran\n")
	folder := t.TempDir()
	first, second := ownKit("1"), ownKit("2")
	m.confirmed.Store("1")
	// While Docker answers the command of the first version, the second is confirmed and started.
	m.images.asked = func() {
		if m.confirmed.Swap("2") == "2" {
			return
		}
		if state, err := m.Start(t.Context(), testCourse, second, folder); err != nil || state.State != Starting {
			t.Errorf("the start of the second version gave %+v, %v", state, err)
		}
	}
	if res, err := m.Exec(t.Context(), testCourse, first, folder, ".", []string{"count"}, time.Minute); !errors.Is(err, ErrAnotherVersion) {
		t.Errorf("the command of the version replaced gave %+v, %v", res, err)
	}
	if _, err := m.Start(t.Context(), testCourse, first, folder); !errors.Is(err, ErrAnotherVersion) {
		t.Errorf("a start of the version replaced gave %v", err)
	}
	if res, err := m.Exec(t.Context(), testCourse, second, folder, ".", []string{"count"}, time.Minute); err != nil || res.Output != "ran\n" {
		t.Errorf("the command of the version confirmed gave %+v, %v", res, err)
	}
	if runs, removed := m.docker.runs(), m.docker.lines("removed"); len(runs) != 1 || len(removed) != 0 {
		t.Errorf("containers ran %d times and were removed %d", len(runs), len(removed))
	}
}

// A kit changed while Docker was asked starts nothing.
func TestAKitChangedWhileDockerWasAskedStartsNothing(t *testing.T) {
	m := manager(t, time.Minute)
	m.confirmed.Store("1")
	m.images.asked = func() { m.confirmed.Store("") }
	if _, err := m.Start(t.Context(), testCourse, ownKit("1"), t.TempDir()); !errors.Is(err, ErrAnotherVersion) || len(m.docker.runs()) != 0 {
		t.Errorf("the start gave %v, and ran %q", err, m.docker.runs())
	}
}

// A kit confirmed wakes the page of every course.
func TestAWakeTellsEveryCourse(t *testing.T) {
	m := manager(t, time.Minute)
	one, stopOne := m.Watch(testCourse)
	defer stopOne()
	other, stopOther := m.Watch("2026-12-10-120000-none")
	defer stopOther()
	drain(one)
	drain(other)
	m.Wake()
	told(t, one)
	told(t, other)
}

// Every container is removed with its volumes of no name, those of a gradus before too; the volume of
// the kit's cache has one, and is removed by nothing.
func TestAContainerIsRemovedWithItsVolumesOfNoName(t *testing.T) {
	m := manager(t, time.Minute)
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.Rekit(testCourse, "")
	m.removed(t, 1)
	for _, call := range m.docker.lines("calls") {
		if strings.HasPrefix(call, "rm ") && !strings.HasPrefix(call, "rm --force --volumes ") || strings.HasPrefix(call, "volume rm") {
			t.Errorf("gradus asked docker to %s", call)
		}
	}
}
