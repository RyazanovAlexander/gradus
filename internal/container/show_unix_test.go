//go:build unix

package container

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// showExec is what the fake's `docker exec` of a show does: it writes its arguments down, and exits
// with the codes of the file codes, one a call, the last one again once they are used up.
const showExec = `printf '%s\n' "$@" > "$dir/exec-args"
n=$(cat "$dir/shows" 2>/dev/null || echo 0); n=$((n + 1)); echo "$n" > "$dir/shows"
code=$(sed -n "${n}p" "$dir/codes"); [ -n "$code" ] || code=$(tail -n 1 "$dir/codes")
exit "$code"
`

// running is a manager whose course's container runs, and whose docker exec is a show's.
func running(t *testing.T, codes ...string) *managed {
	t.Helper()
	m := manager(t, time.Minute)
	m.docker.write("exec.sh", showExec)
	m.docker.write("codes", strings.Join(codes, "\n")+"\n")
	if _, err := m.Start(context.Background(), testCourse, testKit, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	return m
}

// short makes the waits of a show short for the test.
func short(t *testing.T) {
	t.Helper()
	wait, poll := showWait, showPoll
	showWait, showPoll = 300*time.Millisecond, 20*time.Millisecond
	t.Cleanup(func() { showWait, showPoll = wait, poll })
}

// TestAFileIsShownInTheIDE: a show runs its script by docker exec, as the learner's uid, in the
// course's container, with its limit inside, on the file's path in /workspace, and names the area of
// the IDE.
func TestAFileIsShownInTheIDE(t *testing.T) {
	m := running(t, "0")
	area, err := m.Show(context.Background(), testCourse, "01-pprof-cpu/NOTES.md")
	if err != nil || area != AreaIDE {
		t.Fatalf("Show = %q, %v", area, err)
	}
	want := []string{
		"exec", "--user", "1000:1000", Name(1000, testCourse),
		"timeout", "-s", "KILL", "10s",
		"sh", "-c", showScript, "sh", "/workspace/01-pprof-cpu/NOTES.md",
	}
	if got := m.docker.lines("exec-args"); !slices.Equal(got, strings.Split(strings.Join(want, "\n"), "\n")) {
		t.Errorf("docker exec\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestAShowWaitsForTheWindowOfTheIDE: with no window open yet, a show looks again until one is, and
// gives up past its wait; a window that refused the file, and a path that is no file there, are said
// at once.
func TestAShowWaitsForTheWindowOfTheIDE(t *testing.T) {
	short(t)
	m := running(t, "3", "3", "0")
	if area, err := m.Show(context.Background(), testCourse, "a.go"); err != nil || area != AreaIDE {
		t.Errorf("a show once the window opened = %q, %v", area, err)
	}
	if got := m.docker.lines("shows"); !slices.Equal(got, []string{"3"}) {
		t.Errorf("the show ran %q times, want 3", got)
	}

	for codes, want := range map[string]error{"3": ErrNoWindow, "4": ErrNoWindow, "5": ErrNotFile, "137": ErrNoWindow} {
		m := running(t, codes)
		if _, err := m.Show(context.Background(), testCourse, "a.go"); !errors.Is(err, want) {
			t.Errorf("with %s: %v, want %v", codes, err, want)
		}
	}
	m = running(t, "7")
	if _, err := m.Show(context.Background(), testCourse, "a.go"); err == nil || !strings.Contains(err.Error(), "ended with 7") {
		t.Errorf("a show that failed otherwise: %v", err)
	}
	m = running(t, "125")
	if _, err := m.Show(context.Background(), testCourse, "a.go"); err == nil || !strings.Contains(err.Error(), "did not run the show") {
		t.Errorf("a docker exec that did not run: %v", err)
	}

	m = running(t, "3")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Show(ctx, testCourse, "a.go"); !errors.Is(err, context.Canceled) {
		t.Errorf("a show whose request ended: %v", err)
	}
}

// TestAShowStartsNothing: with no container running, a show is ErrNotRunning and runs nothing in
// it; a path or a course that is not one is refused; once gradus stops, ErrStopping.
func TestAShowStartsNothing(t *testing.T) {
	m := manager(t, time.Minute)
	m.docker.write("exec.sh", showExec)
	m.docker.write("codes", "0\n")
	if _, err := m.Show(context.Background(), testCourse, "a.go"); !errors.Is(err, ErrNotRunning) {
		t.Errorf("with no container: %v", err)
	}
	m.images.set(image.State{State: image.NotBuilt, Image: testTag})
	if _, err := m.Show(context.Background(), testCourse, "a.go"); !errors.Is(err, ErrNotRunning) {
		t.Errorf("with no image: %v", err)
	}
	for _, path := range []string{"../a.go", "/workspace/a.go", "", `lesson\a.go`} {
		if _, err := m.Show(context.Background(), testCourse, path); err == nil || errors.Is(err, ErrNotRunning) {
			t.Errorf("%q: %v", path, err)
		}
	}
	if _, err := m.Show(context.Background(), "../x", "a.go"); err == nil {
		t.Error("a course that is not one is shown")
	}
	if slices.ContainsFunc(m.docker.lines("calls"), func(call string) bool { return strings.HasPrefix(call, "exec ") || strings.HasPrefix(call, "run ") }) {
		t.Errorf("a show ran or started something: %q", m.docker.lines("calls"))
	}
	m.quit()
	if _, err := m.Show(context.Background(), testCourse, "a.go"); !errors.Is(err, ErrStopping) {
		t.Errorf("once gradus stops: %v", err)
	}
	if !m.Shows(testKit, "lesson/a.go", false) || m.Shows(testKit, "lesson", true) {
		t.Error("the IDE shows a file and not a folder")
	}
	// The settings of the folder are covered in the container (settings.go); those below it are not.
	for path, want := range map[string]bool{".vscode": false, ".vscode/launch.json": false, ".vscode.moved": true, "lesson/.vscode/launch.json": true} {
		if got := m.Shows(testKit, path, false); got != want {
			t.Errorf("the IDE shows %s: %v, want %v", path, got, want)
		}
	}
	web := testKit
	web.Container.CodeServer = nil
	if m.Shows(web, "a.go", false) || m.Shows(kits.Kit{}, "a.go", false) {
		t.Error("an interface not code-server, or none, shows a file")
	}
}

// TestTheScriptOfAShow: the script, run by a shell with a code-server of the test's own on its
// PATH, shows a file in each window whose socket is there and says what failed — a folder, a link,
// nothing, no window, none that took it — by its codes. Its sockets are those of /tmp, which the test
// does not touch: it runs the script with that pattern pointed at a folder of its own.
func TestTheScriptOfAShow(t *testing.T) {
	dir := t.TempDir()
	sockets := filepath.Join(dir, "tmp")
	bin := filepath.Join(dir, "bin")
	for _, d := range []string{sockets, bin, filepath.Join(dir, "work", "lesson")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(dir, "work", "lesson", "NOTES.md")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, filepath.Join(dir, "work", "link")); err != nil {
		t.Fatal(err)
	}
	shown := filepath.Join(dir, "shown")
	// code-server of the test: writes down the socket and the arguments, refuses the socket named bad,
	// and never answers the one named slow, a window of a page gone.
	codeServer := "#!/bin/sh\necho \"$VSCODE_IPC_HOOK_CLI $*\" >> '" + shown + "'\ncase \"$VSCODE_IPC_HOOK_CLI\" in *bad*) exit 1 ;; *slow*) exec sleep 30 ;; esac\n"
	if err := os.WriteFile(filepath.Join(bin, "code-server"), []byte(codeServer), 0o700); err != nil {
		t.Fatal(err)
	}
	// The window that never answers is given half a second, not three.
	script := strings.ReplaceAll(strings.ReplaceAll(showScript, "/tmp/vscode-ipc-", sockets+"/vscode-ipc-"), "KILL 3", "KILL 0.5")
	if !strings.Contains(showScript, "timeout -s KILL 3 code-server") || !strings.Contains(script, sockets) {
		t.Fatal("the script names its sockets or its limit otherwise")
	}
	run := func(target string) int {
		t.Helper()
		cmd := exec.Command("sh", "-c", script, "sh", target)
		cmd.Env = []string{"PATH=" + bin + ":" + os.Getenv("PATH")}
		err := cmd.Run()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		if err != nil {
			t.Fatal(err)
		}
		return 0
	}
	if code := run(file); code != showNoWindow {
		t.Errorf("with no socket: %d", code)
	}
	listen := func(name string) {
		t.Helper()
		// A socket is a file of its own kind: a test makes one by listening on it.
		l, err := net.Listen("unix", filepath.Join(sockets, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = l.Close() })
	}
	listen("vscode-ipc-bad.sock")
	if code := run(file); code != showRefused {
		t.Errorf("with a window that refused: %d", code)
	}
	listen("vscode-ipc-good.sock")
	listen("vscode-ipc-slow.sock")
	if err := os.WriteFile(filepath.Join(sockets, "vscode-ipc-plain.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(shown)
	if code := run(file); code != 0 {
		t.Errorf("with a window that took it: %d", code)
	}
	content, _ := os.ReadFile(shown)
	got := strings.Split(strings.TrimSpace(string(content)), "\n")
	slices.Sort(got)
	want := []string{
		filepath.Join(sockets, "vscode-ipc-bad.sock") + " -r " + file,
		filepath.Join(sockets, "vscode-ipc-good.sock") + " -r " + file,
		filepath.Join(sockets, "vscode-ipc-slow.sock") + " -r " + file,
	}
	if !slices.Equal(got, want) {
		t.Errorf("code-server ran\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, target := range []string{filepath.Join(dir, "work", "lesson"), filepath.Join(dir, "work", "link"), filepath.Join(dir, "work", "none")} {
		if code := run(target); code != showNotFile {
			t.Errorf("%s: %d", target, code)
		}
	}
}
