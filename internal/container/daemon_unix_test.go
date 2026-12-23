//go:build unix

package container

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/image"
)

// dockerThat is what `docker info` of a Docker of 8 GiB says, by the limits it holds.
func dockerThat(memory, swap, pids bool) string {
	return fmt.Sprintf(`{"ID":"x","MemTotal":8589934592,"MemoryLimit":%t,"SwapLimit":%t,"PidsLimit":%t,"SecurityOptions":["name=seccomp,profile=builtin","name=cgroupns"]}`, memory, swap, pids)
}

func ran(m *managed) bool {
	return slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool {
		return strings.HasPrefix(call, "run ") || strings.HasPrefix(call, "volume ")
	})
}

// TestNoContainerStartsWithoutItsLimits: on a Docker that holds no limit of memory, or of processes, no
// container starts (DECISIONS.md, entry 44), and its state names what Docker lacks; a command of the model
// is refused by it and does not start one; once Docker holds them, the learner's start does.
func TestNoContainerStartsWithoutItsLimits(t *testing.T) {
	for _, tc := range []struct {
		name  string
		info  string
		lacks []string
		says  string
	}{
		{"both", dockerThat(false, false, false), []string{"memory", "pids"}, "cannot limit the memory and the number of processes of a container"},
		{"memory", dockerThat(false, false, true), []string{"memory"}, "cannot limit the memory of a container"},
		{"processes", dockerThat(true, true, false), []string{"pids"}, "cannot limit the number of processes of a container"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := manager(t, time.Minute)
			defer m.Hold(testCourse)()
			m.docker.write("info", tc.info)
			folder := t.TempDir()
			if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
				t.Fatal(err)
			}
			state := m.until(t, NoLimits)
			if !slices.Equal(state.Lacks, tc.lacks) || !strings.Contains(state.Error, tc.says) || state.Image != testTag || state.Ran || state.ExitCode != nil {
				t.Errorf("the state is %+v", state)
			}
			if m.Transport(testCourse) != nil {
				t.Error("there is a bridge to a container that is not there")
			}
			if _, _, lives := m.Living(testCourse, testKit.ID); lives {
				t.Error("a container that did not start lives")
			}

			_, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"beads"}, time.Second)
			refused := new(NotReadyError)
			if !errors.As(err, &refused) || refused.State.State != NoLimits || !strings.Contains(err.Error(), tc.says) || !strings.Contains(err.Error(), "so no command runs") {
				t.Errorf("a command gave %v", err)
			}
			if ran(m) {
				t.Errorf("docker was asked %q", m.docker.lines("calls"))
			}

			m.docker.write("info", dockerThat(true, true, true))
			if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
				t.Fatal(err)
			}
			if state := m.until(t, Running); state.Lacks != nil || state.Error != "" {
				t.Errorf("the container that runs says %+v", state)
			}
		})
	}
}

// TestNoContainerStartsOnARootlessDocker: whatever limits it holds, its containers cannot write in the course's workspace
// (DECISIONS.md, entry 35); its state says so, a command of the model is refused by it, and the learner's
// start on an ordinary Docker starts the container.
func TestNoContainerStartsOnARootlessDocker(t *testing.T) {
	for _, limits := range []bool{true, false} {
		m := manager(t, time.Minute)
		release := m.Hold(testCourse)
		m.docker.write("info", strings.Replace(dockerThat(limits, limits, limits), "name=cgroupns", "name=rootless", 1))
		folder := t.TempDir()
		_, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"beads"}, time.Second)
		if refused := new(NotReadyError); !errors.As(err, &refused) || refused.State.State != image.Unsupported || !strings.Contains(err.Error(), "Docker here is rootless") || !strings.Contains(err.Error(), "so no command runs") {
			t.Errorf("a command gave %v", err)
		}
		state := m.until(t, image.Unsupported)
		if state.Cause != docker.CauseRootless || state.Lacks != nil || state.Image != testTag || state.StartedAt.IsZero() {
			t.Errorf("the state is %+v", state)
		}
		if _, _, lives := m.Living(testCourse, testKit.ID); lives {
			t.Error("a container that did not start lives")
		}
		if ran(m) {
			t.Errorf("docker was asked %q", m.docker.lines("calls"))
		}
		m.docker.write("info", dockerThat(true, true, true))
		if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
			t.Fatal(err)
		}
		if state := m.until(t, Running); state.Cause != "" || state.Error != "" {
			t.Errorf("the container that runs says %+v", state)
		}
		release()
	}
}

// TestAnotherDockerWithNoImageIsSeen: the learner turns from a Docker gradus starts no container on to one
// that has no image of the kit yet. What the first was is over: the course's state is the image's, whose build
// the learner follows, and a command is told of the image.
func TestAnotherDockerWithNoImageIsSeen(t *testing.T) {
	rootless := strings.Replace(dockerThat(true, true, true), "name=cgroupns", "name=rootless", 1)
	for was, info := range map[string]string{image.Unsupported: rootless, NoLimits: dockerThat(false, false, false)} {
		m := manager(t, time.Minute)
		folder := t.TempDir()
		release := m.Hold(testCourse)
		m.docker.write("info", info)
		if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
			t.Fatal(err)
		}
		m.until(t, was)
		m.docker.write("info", dockerThat(true, true, true))
		m.images.set(image.State{State: image.NotBuilt})
		if state, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil || state.State != image.NotBuilt {
			t.Fatalf("%s: the start gave %+v, %v", was, state, err)
		}
		m.images.set(image.State{State: image.Building})
		if state := m.State(context.Background(), testCourse, testKit); state.State != image.Building {
			t.Errorf("%s: the state is %+v while the image builds", was, state)
		}
		_, err := m.Exec(context.Background(), testCourse, testKit, folder, ".", []string{"beads"}, time.Second)
		if refused := new(NotReadyError); !errors.As(err, &refused) || refused.State.State != image.Building {
			t.Errorf("%s: a command gave %v", was, err)
		}
		m.images.set(image.State{State: image.Built, Image: testTag})
		if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
			t.Fatal(err)
		}
		m.until(t, Running)
		release()
	}
}

// TestACommandAloneMeetsADockerWithNoLimits: a command that starts the container itself is refused too.
func TestACommandAloneMeetsADockerWithNoLimits(t *testing.T) {
	m := manager(t, time.Minute)
	m.docker.write("info", dockerThat(false, false, false))
	_, err := m.Exec(context.Background(), testCourse, testKit, t.TempDir(), ".", []string{"beads"}, time.Second)
	if refused := new(NotReadyError); !errors.As(err, &refused) || refused.State.State != NoLimits {
		t.Errorf("the command gave %v", err)
	}
	if ran(m) {
		t.Errorf("docker was asked %q", m.docker.lines("calls"))
	}
}

// TestAContainerWithNoLimitOfSwapRunsAndSaysSo: its state says so from its start on, and gradus's log
// once, however many start; a container that crashed says nothing of it.
func TestAContainerWithNoLimitOfSwapRunsAndSaysSo(t *testing.T) {
	m := manager(t, time.Minute)
	logged := make(chan string, 10)
	m.logf = func(format string, args ...any) { logged <- fmt.Sprintf(format, args...) }
	defer m.Hold(testCourse)()
	m.docker.write("info", dockerThat(true, false, true))
	folder := t.TempDir()
	for range 2 {
		if _, err := m.Start(context.Background(), testCourse, testKit, folder); err != nil {
			t.Fatal(err)
		}
		if state := m.until(t, Running); !slices.Equal(state.Lacks, []string{"swap"}) {
			t.Errorf("the container that runs says %+v", state)
		}
		if err := os.WriteFile(filepath.Join(m.docker.dir, "exit-"+Name(1000, testCourse)), []byte("3"), 0o600); err != nil {
			t.Fatal(err)
		}
		if state := m.until(t, Crashed); state.Lacks != nil {
			t.Errorf("the container that crashed says %+v", state)
		}
	}
	if len(logged) != 1 {
		t.Fatalf("gradus's log has %d lines of it, want one", len(logged))
	}
	if line := <-logged; !strings.Contains(line, "cannot limit the swap") {
		t.Errorf("gradus's log says %q", line)
	}
}

// TestAnExampleOnADockerWithNoLimitsSaysNothingOfTheKit: it could not be run, which is no failure of the
// kit's own.
func TestAnExampleOnADockerWithNoLimitsSaysNothingOfTheKit(t *testing.T) {
	m := manager(t, time.Minute)
	m.confirmed.Store("aa")
	m.docker.write("info", dockerThat(false, false, false))
	_, err := m.Example(context.Background(), ownKit("aa"), t.TempDir(), ".", []string{"beads"}, time.Second)
	if err == nil || !strings.Contains(err.Error(), "cannot limit the memory") {
		t.Fatalf("the example gave %v", err)
	}
	if refused := new(NotReadyError); errors.As(err, &refused) && refused.State.State == Crashed {
		t.Errorf("the example blames the kit: %+v", refused.State)
	}
	if ran(m) {
		t.Errorf("docker was asked %q", m.docker.lines("calls"))
	}
}
