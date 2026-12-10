// Command gradus is the local tutor: it serves its interface to a browser on 127.0.0.1 until it
// is stopped by Ctrl+C or SIGTERM, keeps the learner's courses in a folder of courses,
// ~/gradus/courses or the one -courses names, and calls the model in them through the provider
// -provider names: the learner's own Claude Code by default, or their own Codex, asking for
// -model; or an API — OpenAI-compatible or of Anthropic's messages — at -base-url, asking for
// -model, with the key of GRADUS_API_KEY if the API needs one.
//
// `gradus mcp -course DIR -call N` is gradus's MCP server of the tools of a call of the model, over
// stdio, which an engine — Claude Code or Codex — starts by itself with the course and the call
// gradus names in its configuration; the learner never runs it. `gradus sandbox` is the helper that
// starts a command of the model in the sandbox of the OS and watches it (package sandbox); gradus
// alone runs it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/provider/anthropic"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/provider/claudecode"
	"github.com/RyazanovAlexander/gradus/internal/provider/codex"
	"github.com/RyazanovAlexander/gradus/internal/provider/openai"
	"github.com/RyazanovAlexander/gradus/internal/sandbox"
	"github.com/RyazanovAlexander/gradus/internal/server"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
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

// cacheDir is gradus's own cache, where the toolchain of the model's commands keeps its builds and
// temporary files: under the OS's cache of the learner, ~/.cache/gradus on Linux and
// ~/Library/Caches/gradus on macOS. With no such folder there is none, and the model's commands
// are refused.
func cacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		log.Printf("gradus has no cache for the toolchain, so the model's commands are refused: %v", err)
		return ""
	}
	return filepath.Join(dir, "gradus")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == toolsCommand {
		os.Exit(serveTools(context.Background(), os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == sandbox.Command {
		os.Exit(sandbox.Main(os.Args[2:]))
	}
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// The exit codes: 2 for arguments it does not take, as the flag package has it, 1 for a server
// that failed, 0 for one stopped by a signal, which is how it is meant to stop.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// callsTimeout is how long a gradus whose server failed waits for its calls of the model, the
// build of the image and the removal of the courses' containers to end: as long as a stop waits
// for its requests, and longer than docker.StopDelay, after which a build is killed.
const callsTimeout = 5 * time.Second

// run is the program, its arguments without the name, and its exit code.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gradus", flag.ContinueOnError)
	flags.SetOutput(stderr)
	// What gradus says while it runs — a call of the model that did not answer and what to do about
	// it, a fault of the disk — goes where the learner who started it reads, while it runs.
	defer log.SetOutput(log.Writer())
	log.SetOutput(stderr)
	port := flags.Int("port", server.DefaultPort, "the port on 127.0.0.1 to serve on; 0 takes a free one")
	coursesFlag := flags.String("courses", "", "the folder of courses, made with the first course (default ~/"+defaultCourses+")")
	providerFlag := flags.String("provider", claudecode.Name, "what the model is called through: "+claudecode.Name+", the learner's own Claude Code; "+codex.Name+", the learner's own Codex, with -model; "+openai.Name+", an OpenAI-compatible API; or "+anthropic.Name+", an API of Anthropic's messages; the key of an API, if it needs one, is taken from "+api.KeyEnv)
	baseURLFlag := flags.String("base-url", "", "where the API is (default "+openai.DefaultBaseURL+" for -provider "+openai.Name+", "+anthropic.DefaultBaseURL+" for "+anthropic.Name+"); Ollama's is http://localhost:11434/v1 for "+openai.Name+", http://localhost:11434 for "+anthropic.Name)
	modelFlag := flags.String("model", "", "the model asked of Codex or of the API, by the provider's name of it")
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
	// An engine is given gradus's tools by this very program, which it starts as gradus's MCP
	// server, gradus mcp; and the sandbox of the model's commands is set by it, gradus sandbox.
	self, err := os.Executable()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus: its own program, which serves the model's tools and sets the sandbox of its commands, is not found: %v\n", err)
		return exitError
	}
	// The key is read here, by the name gradus gives it, and passed to the adapter: nothing else
	// reads the environment for it (entry 27).
	model, using, err := chooseProvider(choice{
		name:    *providerFlag,
		baseURL: *baseURLFlag,
		model:   *modelFlag,
		key:     strings.TrimSpace(os.Getenv(api.KeyEnv)),
		self:    self,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus: %v\n", err)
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
	_, _ = fmt.Fprintln(stdout, using)

	// The model is reached through the provider the learner chose (DECISIONS.md, entry 27). Its
	// calls run in ctx: they end when gradus stops, not when a page goes.
	tu := tutor.New(ctx, course.NewStore(dir), model)
	tu.Execute(toolset.Execution{Cache: cacheDir(), Self: self})
	// The image of a course's container is built by the learner's own Docker, for their uid, on
	// their action alone (DECISIONS.md, entry 35); a build ends when gradus stops.
	env := image.NewBuilder(ctx, image.Config{Docker: docker.CLI{}, UID: os.Getuid(), GID: os.Getgid()})
	// The container of a course runs from that image, started by the lesson's page and stopped once no
	// page of the course is open, and when gradus stops; those a gradus before left are removed.
	ides := container.NewManager(ctx, container.Config{Docker: docker.CLI{}, UID: os.Getuid(), GID: os.Getgid(), Images: env})
	err = server.Serve(ctx, listener, tu, env, ides)
	if err != nil {
		// A server that failed stops gradus too: its calls are ended, and their ends written, before
		// the process exits, which would leave an engine running in a group of its own. ctx is
		// stopped by then: the wait keeps its values, not its end, and has a time of its own.
		stop()
		waiting, cancel := context.WithTimeout(context.WithoutCancel(ctx), callsTimeout)
		defer cancel()
		_, _ = fmt.Fprintf(stderr, "gradus: %v\n", errors.Join(err, tu.Wait(waiting), env.Wait(waiting), ides.Wait(waiting)))
		return exitError
	}
	_, _ = fmt.Fprintln(stdout, "gradus stopped.")
	return exitOK
}
