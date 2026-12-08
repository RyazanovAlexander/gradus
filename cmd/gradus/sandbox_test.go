package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/sandbox"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// TestMain makes the test binary gradus sandbox too, as main does for gradus: gradus mcp, served in
// the test, starts its own program as the sandbox's helper.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == sandbox.Command {
		os.Exit(sandbox.Main(os.Args[2:]))
	}
	os.Exit(m.Run())
}

// TestTheServerRunsACommandInTheSandbox: gradus mcp, given the cache, runs go test of a lesson in
// the course's workspace, in the sandbox set by its own program.
func TestTheServerRunsACommandInTheSandbox(t *testing.T) {
	if err := sandbox.Available(); err != nil {
		t.Skipf("no sandbox here: %v", err)
	}
	folder, call := newCourse(t, true)
	lesson := filepath.Join(course.WorkspacePath(folder), "lesson")
	if err := os.MkdirAll(lesson, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"go.mod":         "module lesson\n\ngo 1.27\n",
		"lesson_test.go": "package lesson\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {}\n",
	} {
		if err := os.WriteFile(filepath.Join(lesson, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cache := t.TempDir()
	s := serve(t, toolset.ServerArgs(folder, call, cache))
	text, failed := s.call(workspace.RunName, `{"command":["go","test","-race","."],"dir":"lesson"}`)
	if failed || !strings.Contains(text, "exited with code 0") {
		t.Errorf("run gave %q, %v", text, failed)
	}
	if _, err := os.Stat(filepath.Join(cache, "go-build")); err != nil {
		t.Errorf("the cache was not used: %v", err)
	}
	s.end()
}

func TestTheCacheIsTheOSs(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "/home/a/.cache")
	t.Setenv("HOME", "/home/a")
	want := filepath.Join("/home/a/.cache", "gradus")
	if got := cacheDir(); got != want && !strings.HasSuffix(got, filepath.Join("Library", "Caches", "gradus")) {
		t.Errorf("cacheDir() = %q, want %q", got, want)
	}
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	if got := cacheDir(); got != "" {
		t.Errorf("with no home the cache is %q", got)
	}
}
