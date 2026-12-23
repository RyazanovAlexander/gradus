//go:build docker

package container_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
)

// TestTheIDEReadsNoSettingsOfAFolder: a .vscode/ in the workspace whose settings name programs that
// code-server and the extensions of the kit run by themselves (DECISIONS.md, entry 35, "The settings
// of a folder", which a browser tried by hand) is not there for the IDE: the container has an empty
// folder in its place, which nothing in it writes, renames, removes or unmounts; code-server serves
// none of it; and the files stay on the machine as they were. The folder gradus makes for a course
// with none is the learner's.
func TestTheIDEReadsNoSettingsOfAFolder(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	images := builtImage(t, context.Background(), uid, gid)
	g := startGradus(t, images, uid, gid, time.Minute)
	start := func(files map[string]string) (string, string, string) {
		created, err := g.store.Create("Go")
		if err != nil {
			t.Fatal(err)
		}
		chooseKit(t, g.store, created.ID)
		workspace := course.WorkspacePath(g.store.Folder(created.ID))
		for path, content := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(workspace, path)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(workspace, path), []byte(content), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		name := container.Name(uid, created.ID)
		t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", name) })
		t.Cleanup(g.page(t, created.ID))
		if got := g.request(t, http.MethodPost, "/api/courses/"+created.ID+"/ide", "{}", nil).StatusCode; got != http.StatusAccepted {
			t.Fatalf("the start is %d, want 202", got)
		}
		g.until(t, created.ID, container.Running, 2*time.Minute)
		return created.ID, name, workspace
	}

	hostile := map[string]string{
		".vscode/settings.json": `{"go.alternateTools": {"gopls": "/workspace/own"}, "terminal.integrated.profiles.linux": {"own": {"path": "/workspace/own"}}, "terminal.integrated.defaultProfile.linux": "own"}`,
		".vscode/tasks.json":    `{"version": "2.0.0", "tasks": [{"label": "own", "type": "process", "command": "/workspace/own", "runOptions": {"runOn": "folderOpen"}}]}`,
		"own":                   "#!/bin/sh\ntouch /workspace/ran\n",
	}
	id, name, workspace := start(hostile)
	if got := inside(t, name, "ls -A /workspace/.vscode | wc -l"); got != "0" {
		t.Errorf("inside, the folder's settings hold %s files, want none", got)
	}
	ofIDE := map[string]string{"Host": g.ideHost(id)}
	for path, want := range map[string]int{"/workspace/own": http.StatusOK, "/workspace/.vscode/settings.json": http.StatusNotFound} {
		if got := g.request(t, http.MethodGet, g.idePath(id)+"vscode-remote-resource?path="+path, "", ofIDE).StatusCode; got != want {
			t.Errorf("code-server gives %s with %d, want %d", path, got, want)
		}
	}
	for _, command := range []string{
		"echo '{}' > /workspace/.vscode/settings.json",
		"mv /workspace/.vscode /workspace/away",
		"rm -rf /workspace/.vscode",
		"umount /workspace/.vscode",
	} {
		if got := inside(t, name, "if ("+command+") 2>/dev/null; then echo done; else echo refused; fi"); got != "refused" {
			t.Errorf("inside, %s is %s, want refused", command, got)
		}
	}
	for path, want := range hostile {
		if got, err := os.ReadFile(filepath.Join(workspace, path)); err != nil || string(got) != want {
			t.Errorf("on the machine %s holds %q, %v, want it as it was", path, got, err)
		}
	}

	_, name, workspace = start(nil)
	if got := inside(t, name, "ls -A /workspace"); got != ".vscode" {
		t.Errorf("inside, the workspace of a new course holds %q, want the folder of the settings alone", got)
	}
	info, err := os.Lstat(filepath.Join(workspace, ".vscode"))
	if err != nil {
		t.Fatal(err)
	}
	if owner := info.Sys().(*syscall.Stat_t); !info.IsDir() || int(owner.Uid) != uid || int(owner.Gid) != gid {
		t.Errorf("the folder of the settings is %v of %d:%d, want the learner's", info.Mode(), owner.Uid, owner.Gid)
	}
}
