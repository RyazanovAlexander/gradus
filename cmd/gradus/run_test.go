package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// TestTheServerRunsACommandThroughGradus: gradus mcp, given gradus's address, runs a command of a
// lesson by asking gradus's own API, which runs it in the course's container, and says what it
// answered.
func TestTheServerRunsACommandThroughGradus(t *testing.T) {
	folder, call := newCourse(t, true)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	entry, err := token.Load(filepath.Dir(folder), t.Errorf)
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	gradus := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in workspace.RunInput
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &in); err != nil {
			t.Errorf("the body %s: %v", body, err)
		}
		asked = append(asked, r.Header.Get("Authorization")+" "+r.URL.Path+" "+in.Dir+": "+strings.Join(in.Command, " "))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":0,"output":"ok  \tlesson\t1.2s\n","truncated":false,"timedOut":false}`)
	}))
	defer gradus.Close()

	args := toolset.Server{Folder: folder, Call: call, Gradus: gradus.URL}.Args()
	// The arguments, which every user of the machine reads, say nothing of the token.
	if strings.Contains(strings.Join(args, " "), entry.Secret()) {
		t.Errorf("the arguments are %q", args)
	}
	s := serve(t, args)
	text, failed := s.call(workspace.RunName, `{"command":["abacus","check","-strict","."],"dir":"lesson"}`)
	if failed || !strings.Contains(text, "abacus check -strict . exited with code 0. Its output:\nok  \tlesson\t1.2s\n") {
		t.Errorf("run gave %q, %v", text, failed)
	}
	if want := "Bearer " + entry.Secret() + " /api/courses/" + filepath.Base(folder) + "/run lesson: abacus check -strict ."; len(asked) != 1 || asked[0] != want {
		t.Errorf("gradus was asked %q, want %q", asked, want)
	}
	s.end()

	// With no file of the token nothing is asked, and the model is not told where it lies.
	if err := os.Remove(filepath.Join(filepath.Dir(folder), token.FileName)); err != nil {
		t.Fatal(err)
	}
	s = serve(t, args)
	text, failed = s.call(workspace.RunName, `{"command":["abacus","check","-strict","."],"dir":"lesson"}`)
	if !failed || !strings.Contains(text, "gradus's token") || strings.Contains(text, filepath.Dir(folder)) || len(asked) != 1 {
		t.Errorf("run with no token gave %q, %v; gradus was asked %d times", text, failed, len(asked))
	}
	s.end()
}
