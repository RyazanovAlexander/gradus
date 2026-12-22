//go:build unix

package container

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/theme"
)

// paintExec is the fake's exec of these tests: what it is given on stdin is the settings written,
// each write a line of the file paints, and its arguments in exec-args. The settings come into their
// place last, since the tests wait for them and read the rest then.
const paintExec = `cat > "$dir/painted.next"
echo painted >> "$dir/paints"
printf '%s\n' "$@" > "$dir/exec-args"
mv "$dir/painted.next" "$dir/painted"
`

// themed is a manager whose interface is in the theme the test sets, dark to begin with.
func themed(t *testing.T) (*managed, *atomic.Value) {
	t.Helper()
	m := manager(t, time.Minute)
	chosen := new(atomic.Value)
	chosen.Store(theme.Dark)
	// Set before anything starts, so that no goroutine of the manager reads it unset.
	m.theme = func() string { return chosen.Load().(string) }
	m.docker.write("exec.sh", paintExec)
	return m, chosen
}

// settingsIn are the IDE's settings in the theme.
func settingsIn(t *testing.T, chosen string) []byte {
	t.Helper()
	content, err := image.IDESettings(testKit, chosen)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

// paintedUntil waits for the IDE's settings the fake was given to be those of the theme.
func (m *managed) paintedUntil(t *testing.T, chosen string) {
	t.Helper()
	want := settingsIn(t, chosen)
	deadline := time.Now().Add(5 * time.Second)
	for {
		got, _ := os.ReadFile(filepath.Join(m.docker.dir, "painted"))
		if bytes.Equal(got, want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the IDE's settings are\n%s\nwant those of the %s theme", got, chosen)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestTheIDEOfALightInterfaceIsLightOnceItRuns(t *testing.T) {
	m, chosen := themed(t)
	chosen.Store(theme.Light)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, filepath.Join(t.TempDir(), "workspace")); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	// Written before the page is told: the workbench opens light.
	m.paintedUntil(t, theme.Light)
	want := []string{"exec", "-i", "--user", "1000:1000", Name(1000, testCourse), "sh", "-c", paintScript, "sh", "/home/coder/data/User/settings.json"}
	if got := m.docker.lines("exec-args"); !slices.Equal(got, want) {
		t.Errorf("docker %q, want %q", got, want)
	}
	if paints := m.docker.lines("paints"); len(paints) != 1 {
		t.Errorf("the IDE was written %d times, want once", len(paints))
	}
}

func TestTheIDEOfADarkInterfaceKeepsTheImagesSettings(t *testing.T) {
	m, _ := themed(t)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, filepath.Join(t.TempDir(), "workspace")); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	for _, call := range m.docker.lines("calls") {
		if strings.HasPrefix(call, "exec ") {
			t.Errorf("docker %s: the image's settings are dark already", call)
		}
	}
}

// A kit of the learner's own need not set the theme: code-server would open in its own, a light one.
func TestTheIDEOfAKitThatSetsNoThemeIsInTheDarkOfTheInterface(t *testing.T) {
	m, _ := themed(t)
	kit := testKit
	kit.Image.Files = slices.Clone(kit.Image.Files)
	kit.Image.Files[1].Content = []byte(`{"telemetry.telemetryLevel": "off"}`)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, kit, filepath.Join(t.TempDir(), "workspace")); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	written, err := os.ReadFile(filepath.Join(m.docker.dir, "painted"))
	if err != nil || !bytes.Contains(written, []byte(image.DarkIDE)) {
		t.Errorf("the IDE's settings are %s, %v", written, err)
	}
}

func TestAThemeChosenTurnsTheRunningIDEAtOnce(t *testing.T) {
	m, chosen := themed(t)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, filepath.Join(t.TempDir(), "workspace")); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	chosen.Store(theme.Light)
	m.Repaint()
	m.paintedUntil(t, theme.Light)
	chosen.Store(theme.Dark)
	m.Repaint()
	m.paintedUntil(t, theme.Dark)
	if paints := m.docker.lines("paints"); len(paints) != 2 {
		t.Errorf("the IDE was written %d times, want twice", len(paints))
	}
}

func TestAnIDEThatCannotBeWrittenRunsAndIsWrittenAtTheNextChange(t *testing.T) {
	m, chosen := themed(t)
	m.docker.write("exec.sh", "exit 1\n")
	chosen.Store(theme.Light)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, testKit, filepath.Join(t.TempDir(), "workspace")); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	m.docker.write("exec.sh", paintExec)
	m.Repaint()
	m.paintedUntil(t, theme.Light)
	if got := m.State(context.Background(), testCourse, testKit); got.State != Running {
		t.Errorf("the container is %+v", got)
	}
}

func TestNoIDEIsWrittenOnceGradusStops(t *testing.T) {
	m, chosen := themed(t)
	m.quit()
	chosen.Store(theme.Light)
	m.Repaint()
	if paints := m.docker.lines("paints"); len(paints) != 0 {
		t.Errorf("the IDE was written %d times", len(paints))
	}
}
