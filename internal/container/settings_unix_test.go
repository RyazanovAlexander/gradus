//go:build unix

package container

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

// startedArgs starts a container of the kit on the folder and gives the arguments of docker run.
func startedArgs(t *testing.T, kit kits.Kit, folder string) []string {
	t.Helper()
	m := manager(t, time.Minute)
	defer m.Hold(testCourse)()
	if _, err := m.Start(context.Background(), testCourse, kit, folder); err != nil {
		t.Fatal(err)
	}
	m.until(t, Running)
	return m.docker.lines("run-args")
}

// covers says whether docker run covers the settings of the folder.
func covers(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool { return strings.HasPrefix(arg, "/workspace/.vscode:ro,") })
}

// TestTheSettingsOfAFolderAreCovered: code-server reads .vscode/ at the top of the workspace, whose
// settings start programs by themselves (DECISIONS.md, entry 35): its container has an empty folder in
// their place, on one of the learner's that gradus makes, and what the learner had there stays on
// the machine. A kit with no code-server is given neither.
func TestTheSettingsOfAFolderAreCovered(t *testing.T) {
	t.Run("the folder is made", func(t *testing.T) {
		folder := filepath.Join(t.TempDir(), "workspace")
		if args := startedArgs(t, testKit, folder); !covers(args) {
			t.Errorf("docker run covers no settings of the folder: %q", args)
		}
		if info, err := os.Lstat(filepath.Join(folder, ".vscode")); err != nil || !info.IsDir() || info.Mode().Perm() != 0o755 {
			t.Errorf("the folder of the settings is %v, %v, want one of 0755 made before the run", info, err)
		}
	})
	t.Run("a folder of the learner's stays as it is", func(t *testing.T) {
		folder := t.TempDir()
		write(t, folder, ".vscode/settings.json", "theirs")
		if args := startedArgs(t, testKit, folder); !covers(args) {
			t.Errorf("docker run covers no settings of the folder: %q", args)
		}
		holdsFile(t, folder, ".vscode/settings.json", "theirs")
	})
	t.Run("a link is moved aside", func(t *testing.T) {
		folder := t.TempDir()
		write(t, folder, "real/settings.json", "linked")
		write(t, folder, ".vscode.moved", "an earlier one")
		if err := os.Symlink("real", filepath.Join(folder, ".vscode")); err != nil {
			t.Fatal(err)
		}
		if args := startedArgs(t, testKit, folder); !covers(args) {
			t.Errorf("docker run covers no settings of the folder: %q", args)
		}
		if info, err := os.Lstat(filepath.Join(folder, ".vscode")); err != nil || !info.IsDir() {
			t.Errorf("in the place of the link is %v, %v, want a folder", info, err)
		}
		if to, err := os.Readlink(filepath.Join(folder, ".vscode.moved-2")); err != nil || to != "real" {
			t.Errorf("the link moved aside leads to %q, %v, want real", to, err)
		}
		holdsFile(t, folder, ".vscode.moved", "an earlier one")
		holdsFile(t, folder, "real/settings.json", "linked")
	})
	t.Run("a file is moved aside", func(t *testing.T) {
		folder := t.TempDir()
		write(t, folder, ".vscode", "a file")
		startedArgs(t, testKit, folder)
		holdsFile(t, folder, ".vscode.moved", "a file")
	})
	t.Run("a kit with no code-server", func(t *testing.T) {
		folder := t.TempDir()
		kit := testKit
		kit.Container.Relay, kit.Container.CodeServer = nil, nil
		if args := startedArgs(t, kit, folder); covers(args) {
			t.Errorf("docker run covers the settings of a folder no code-server opens: %q", args)
		}
		if _, err := os.Lstat(filepath.Join(folder, ".vscode")); !os.IsNotExist(err) {
			t.Errorf("a folder of settings is made for no code-server: %v", err)
		}
	})
}

// write writes a file of the folder at the path, with slashes, its folders made.
func write(t *testing.T, folder, path, content string) {
	t.Helper()
	full := filepath.Join(folder, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// holdsFile checks what the file of the folder at the path holds.
func holdsFile(t *testing.T, folder, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(filepath.Join(folder, filepath.FromSlash(path))); err != nil || string(got) != want {
		t.Errorf("%s holds %q, %v, want %q", path, got, err, want)
	}
}
