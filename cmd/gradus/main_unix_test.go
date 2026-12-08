//go:build unix

// The signal is sent by syscall.Kill, which Windows has not; the home folder is $HOME, which on
// Windows it is not.

package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// started is a run of the program in the background: the lines it prints, and its exit code.
type started struct {
	lines  chan string
	code   chan int
	stderr *bytes.Buffer
}

func start(t *testing.T, args ...string) started {
	t.Helper()
	reader, writer := io.Pipe()
	s := started{lines: make(chan string, 16), code: make(chan int, 1), stderr: new(bytes.Buffer)}
	go func() {
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			s.lines <- scanner.Text()
		}
		close(s.lines)
	}()
	go func() {
		code := run(context.Background(), args, writer, s.stderr)
		_ = writer.Close()
		s.code <- code
	}()
	return s
}

func (s started) line(t *testing.T) string {
	t.Helper()
	select {
	case line, ok := <-s.lines:
		if !ok {
			t.Fatalf("the program ended without a line; stderr: %s", s.exit(t))
		}
		return line
	case <-time.After(5 * time.Second):
		t.Fatal("the program printed nothing for 5 s")
		return ""
	}
}

// exit waits for the program to end and returns its stderr; the code is checked by the caller.
func (s started) exit(t *testing.T) string {
	t.Helper()
	select {
	case code := <-s.code:
		s.code <- code
		return s.stderr.String()
	case <-time.After(10 * time.Second):
		t.Fatal("the program did not end in 10 s")
		return ""
	}
}

func TestASignalStopsTheServer(t *testing.T) {
	for _, signal := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(signal.String(), func(t *testing.T) {
			courses := t.TempDir()
			s := start(t, "-port", "0", "-courses", courses)

			first := s.line(t)
			url := strings.Fields(strings.TrimPrefix(first, "gradus is at "))[0]
			if !strings.HasPrefix(url, "http://127.0.0.1:") {
				t.Fatalf("the first line is %q, want the address on 127.0.0.1", first)
			}
			if second := s.line(t); second != "The courses are kept in "+courses+"." {
				t.Fatalf("the second line is %q, want the folder of courses", second)
			}
			response, err := http.Get(url)
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
			if response.StatusCode != http.StatusOK {
				t.Fatalf("GET %s is %d, want 200", url, response.StatusCode)
			}

			// The program has caught the signal before it printed the address, so the signal
			// stops the server, not the test.
			if err := syscall.Kill(syscall.Getpid(), signal); err != nil {
				t.Fatal(err)
			}
			stderr := s.exit(t)
			if code := <-s.code; code != exitOK {
				t.Fatalf("the exit code is %d, want 0; stderr: %s", code, stderr)
			}
			if last := s.line(t); last != "gradus stopped." {
				t.Errorf("the last line is %q", last)
			}
		})
	}
}

func TestTheFolderOfCourses(t *testing.T) {
	t.Setenv("HOME", "/home/learner")
	if dir, err := coursesDir(""); err != nil || dir != "/home/learner/gradus/courses" {
		t.Errorf("without a flag the folder of courses is %q, %v", dir, err)
	}
	if dir, err := coursesDir("/srv/courses"); err != nil || dir != "/srv/courses" {
		t.Errorf("-courses /srv/courses is %q, %v", dir, err)
	}
	wd, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	if dir, err := coursesDir("my/courses"); err != nil || dir != filepath.Join(wd, "my", "courses") {
		t.Errorf("-courses my/courses is %q, %v, want it made absolute", dir, err)
	}
}

func TestWithoutAHomeTheFolderOfCoursesIsAskedFor(t *testing.T) {
	t.Setenv("HOME", "")
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"-port", "0"}, &stdout, &stderr); code != exitError {
		t.Fatalf("the exit code is %d, want %d", code, exitError)
	}
	if !strings.Contains(stderr.String(), "-courses DIR") {
		t.Errorf("stderr is %q, want it to name -courses", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("it printed %q before it failed", stdout.String())
	}
}
