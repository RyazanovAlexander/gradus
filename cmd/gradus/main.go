// Command gradus is the local tutor: it serves its interface to a browser on 127.0.0.1 until it
// is stopped by Ctrl+C or SIGTERM, and keeps the learner's courses in a folder of courses,
// ~/gradus/courses or the one -courses names.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/server"
)

// defaultCourses is where the folder of courses lies without a flag, under the learner's home: in
// sight, since the learner opens a course's workspace/ in their editor (DECISIONS.md, entry 30).
var defaultCourses = filepath.Join("gradus", "courses")

// coursesDir is the folder of courses: the flag's, made absolute so that what is printed is where
// it is, or else the one under the home folder.
func coursesDir(flagged string) (string, error) {
	if flagged != "" {
		return filepath.Abs(flagged)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("there is no home folder to keep the courses in, ~/%s: name a folder with -courses DIR (%w)", defaultCourses, err)
	}
	return filepath.Join(home, defaultCourses), nil
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// The exit codes: 2 for arguments it does not take, as the flag package has it, 1 for a server
// that failed, 0 for one stopped by a signal, which is how it is meant to stop.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// run is the program, its arguments without the name, and its exit code.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gradus", flag.ContinueOnError)
	flags.SetOutput(stderr)
	port := flags.Int("port", server.DefaultPort, "the port on 127.0.0.1 to serve on; 0 takes a free one")
	coursesFlag := flags.String("courses", "", "the folder of courses, made with the first course (default ~/"+defaultCourses+")")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "gradus takes no arguments, only flags: %q\n", flags.Args())
		return exitUsage
	}
	if *port < 0 || *port > 65535 {
		_, _ = fmt.Fprintf(stderr, "gradus: -port takes a number from 0 to 65535, not %d\n", *port)
		return exitUsage
	}
	dir, err := coursesDir(*coursesFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus: %v\n", err)
		return exitError
	}

	// The signals are caught before the port is open: once the address is printed, Ctrl+C stops
	// the server rather than the process. The first one is all that is caught: a second, while the
	// stop waits for a request, ends the process.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	listener, err := server.Listen(*port)
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			_, _ = fmt.Fprintf(stderr, "gradus: port %d is taken: choose another with -port N\n", *port)
		} else {
			_, _ = fmt.Fprintf(stderr, "gradus: %v\n", err)
		}
		return exitError
	}
	_, _ = fmt.Fprintf(stdout, "gradus is at http://%s/ — Ctrl+C stops it.\n", listener.Addr())
	_, _ = fmt.Fprintf(stdout, "The courses are kept in %s.\n", dir)

	if err := server.Serve(ctx, listener, course.NewStore(dir)); err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus: %v\n", err)
		return exitError
	}
	_, _ = fmt.Fprintln(stdout, "gradus stopped.")
	return exitOK
}
