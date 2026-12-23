package container

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

// A path of the course's workspace shown in the course's environment (DECISIONS.md, entry 35, the
// paths of the lesson's files): the lesson's page asks gradus to show a file the tutor's text names,
// and code-server of the course's container opens it in the window of the IDE, whose Explorer
// reveals its folder. code-server is reached as its own terminal reaches it: by the socket of its
// CLI, which each extension host of a window opens in /tmp, and `code-server -r`, which opens a file
// in that window. That socket takes no command but an open, of a file or of a folder, and a folder
// opened so becomes the window's workspace, the IDE loaded again: so a folder is not shown. The
// image is not changed for it: the script runs by docker exec, as the learner's uid, as the bridge
// and the model's commands do.

// AreaIDE is the area of the lesson's page that shows a path: the IDE.
const AreaIDE = "ide"

// showScript shows the file its first argument names in every window of code-server: one socket of
// the CLI for each extension host, a window of a page gone among them while its grace lasts, which
// may never answer. So each window is asked at once, beside the others, for three seconds at most,
// and the file is shown if one took it. It refuses anything but a file that is not a link, since
// the CLI opens a folder as the window's workspace and a path that is not there as a new file; it
// exits 3 while no window has opened its socket yet, and 4 when no window took the file.
const showScript = `[ -f "$1" ] && [ ! -L "$1" ] || exit 5
pids=
for s in /tmp/vscode-ipc-*.sock; do
	[ -S "$s" ] || continue
	VSCODE_IPC_HOOK_CLI="$s" timeout -s KILL 3 code-server -r "$1" >/dev/null 2>&1 &
	pids="$pids $!"
done
[ -n "$pids" ] || exit 3
shown=0
for p in $pids; do
	wait "$p" && shown=1
done
[ "$shown" = 1 ] || exit 4`

// The codes of showScript.
const (
	showNoWindow = 3
	showRefused  = 4
	showNotFile  = 5
)

// Timings of a show, variables so that a test need not wait as long.
var (
	// showLimit is how long one docker exec of the script may take, inside the container: a run of
	// the CLI takes a fraction of a second for each window.
	showLimit = 10 * time.Second
	// showWait is how long a show waits for a window of the IDE to open its socket: the page that
	// asked has the IDE loaded, or loading, and its extension host comes in a few seconds.
	showWait = 15 * time.Second
	// showPoll is how often the socket is looked for meanwhile.
	showPoll = 500 * time.Millisecond
)

var (
	// ErrNotRunning is a show of a course whose container does not run: the lesson's page shows the
	// state of its IDE, and asks again once it runs.
	ErrNotRunning = errors.New("the course's IDE is not running")
	// ErrNoWindow is a show that found no window of the IDE open, or none that took the file.
	ErrNoWindow = errors.New("no window of the course's IDE took the file")
	// ErrNotFile is a show of what is no file in the container: a folder, a link, or nothing.
	ErrNotFile = errors.New("there is no such file in the course's container")
)

// Shows says whether the environment of a course of the kit shows a path of its workspace of the
// kind: a file, not a folder, which code-server would open as its window's workspace, and only
// where the kit's web interface is code-server: another is not told what to show. The settings of
// the folder are covered in its container (settings.go), so a file of theirs is not there to show.
func (m *Manager) Shows(kit kits.Kit, rel string, dir bool) bool {
	covered := rel == settingsFolder || strings.HasPrefix(rel, settingsFolder+"/")
	return kit.Container.CodeServer != nil && !dir && !covered
}

// Show shows the file of the course's workspace at rel — relative to it, with slashes — in the
// window of the course's IDE, and gives the area of the lesson's page that shows it, AreaIDE. The
// container must run: one that does not is ErrNotRunning, and Show starts nothing, as a page that
// reaches the bridge starts nothing. With no window of the IDE open yet, it waits for one up to
// showWait. Once gradus stops, it is ErrStopping.
func (m *Manager) Show(ctx context.Context, id, rel string) (string, error) {
	switch {
	case !courseID.MatchString(id):
		return "", fmt.Errorf("%q is not the id of a course", id)
	case !filepath.IsLocal(filepath.FromSlash(rel)) || strings.Contains(rel, `\`):
		return "", fmt.Errorf("%q is no path inside the workspace, counted from it", rel)
	}
	release := m.Hold(id)
	defer release()
	deadline := time.Now().Add(showWait)
	for {
		name, err := m.runningName(id)
		if err != nil {
			return "", err
		}
		code, output, err := m.show(ctx, name, path.Join(workspace, rel))
		switch {
		case err != nil:
			return "", err
		case code == 0:
			return AreaIDE, nil
		case code == showNotFile:
			return "", ErrNotFile
		case code == showRefused, code == killed:
			// No window took it, or none answered within the script's limit.
			return "", ErrNoWindow
		case code != showNoWindow:
			return "", fmt.Errorf("the show of the file in the course's IDE ended with %d: %s", code, strings.TrimSpace(output))
		case !time.Now().Before(deadline):
			return "", ErrNoWindow
		}
		select {
		case <-time.After(showPoll):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

// runningName is the name of the course's container if it runs code-server; ErrStopping once gradus
// stops, and ErrNotRunning while it does not run, or runs an interface that shows no file.
func (m *Manager) runningName(id string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ending() {
		return "", ErrStopping
	}
	c, ok := m.courses[id]
	if !ok || c.box == nil || c.box.state.State != Running || c.box.stopping || c.box.ended || c.box.kit.Container.CodeServer == nil {
		return "", ErrNotRunning
	}
	return c.box.name, nil
}

// show runs showScript on the file at target in the container of the name, and gives the code it
// exited with and what it said; an error when docker exec never ran it.
func (m *Manager) show(ctx context.Context, name, target string) (int, string, error) {
	running, cancel := context.WithTimeout(ctx, showLimit+execGrace)
	defer cancel()
	cmd, err := m.cli.Command(running, nil,
		"exec", "--user", strconv.Itoa(m.uid)+":"+strconv.Itoa(m.gid), name,
		"timeout", "-s", "KILL", seconds(showLimit),
		"sh", "-c", showScript, "sh", target,
	)
	if err != nil {
		return 0, "", err
	}
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return 0, "", ctx.Err()
	}
	var exit *exec.ExitError
	switch {
	case errors.Is(running.Err(), context.DeadlineExceeded):
		return 0, "", errors.New("the course's IDE did not answer in time")
	case errors.As(err, &exit):
		if notRun(exit.ExitCode(), string(out)) {
			return 0, "", fmt.Errorf("docker exec did not run the show, %d: %s", exit.ExitCode(), strings.TrimSpace(string(out)))
		}
		return exit.ExitCode(), string(out), nil
	case err != nil:
		return 0, "", err
	}
	return 0, string(out), nil
}
