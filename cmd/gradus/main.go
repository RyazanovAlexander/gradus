// Command gradus is the local tutor: it serves its interface to a browser on 127.0.0.1 until it
// is stopped by Ctrl+C or SIGTERM, keeps the learner's courses in a folder of courses,
// gradus/courses in the system's folder of the data of programs, dataHome, or the one -courses
// names, and calls the model in them through the provider the learner chose on the page of the
// settings, kept in the folder of courses, or for one run by -provider: the learner's own Claude
// Code by default, with -model or its own model, or their own Codex, asking for -model; or an API
// — OpenAI-compatible or of Anthropic's messages — at -base-url, asking for -model, with the key
// of GRADUS_API_KEY if the API needs one. The address it prints holds its token, without which it lets
// nobody in: a browser that opened the address once keeps it.
//
// `gradus mcp -course DIR -call N -gradus URL` is gradus's MCP server of the tools of a call of the
// model, over stdio, which an engine — Claude Code or Codex — starts by itself with the course, the
// call and gradus's own address that gradus names in its configuration; the learner never runs it.
// Its run asks gradus, at that address, to run the command in the course's container.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/anthropic"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
	"github.com/RyazanovAlexander/gradus/internal/provider/claudecode"
	"github.com/RyazanovAlexander/gradus/internal/provider/codex"
	"github.com/RyazanovAlexander/gradus/internal/provider/openai"
	"github.com/RyazanovAlexander/gradus/internal/server"
	"github.com/RyazanovAlexander/gradus/internal/settings"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
)

// defaultCourses is where the folder of courses lies without a flag, in the folder of the data of
// programs, dataHome (DECISIONS.md, entry 30).
var defaultCourses = filepath.Join("gradus", "courses")

// coursesDir is the folder of courses: the flag's, made absolute so that what is printed is where
// it is, or else the one in the folder of the data of programs of the system gradus runs on.
func coursesDir(flagged string) (string, error) {
	if flagged != "" {
		return filepath.Abs(flagged)
	}
	data, err := dataHome(runtime.GOOS)
	if err != nil {
		return "", fmt.Errorf("there is no folder to keep the courses in: name one with -courses DIR (%w)", err)
	}
	return filepath.Join(data, defaultCourses), nil
}

// dataHome is the folder where the system keeps the data that programs make for the learner, by
// the system's own convention: on macOS ~/Library/Application Support; on Windows %LOCALAPPDATA%,
// which does not roam, since a course's workspace may be large; elsewhere $XDG_DATA_HOME, or
// ~/.local/share where it is unset or relative, as the XDG Base Directory specification says.
func dataHome(goos string) (string, error) {
	if goos == "windows" {
		if dir := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(dir) {
			return dir, nil
		}
		return "", errors.New("%LOCALAPPDATA% names no folder")
	}
	if dir := os.Getenv("XDG_DATA_HOME"); goos != "darwin" && filepath.IsAbs(dir) {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if goos == "darwin" {
		return filepath.Join(home, "Library", "Application Support"), nil
	}
	return filepath.Join(home, ".local", "share"), nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == toolsCommand {
		os.Exit(serveTools(context.Background(), os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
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
	coursesFlag := flags.String("courses", "", "the folder of courses, made if it is not there (default "+defaultCourses+" in the system's folder of the data of programs: $XDG_DATA_HOME or ~/.local/share on Linux and the other Unixes, ~/Library/Application Support on macOS, %LOCALAPPDATA% on Windows)")
	flags.String(providerFlag, claudecode.Name, "what the model is called through: "+claudecode.Name+", the learner's own Claude Code; "+codex.Name+", the learner's own Codex, with -model; "+openai.Name+", an OpenAI-compatible API; or "+anthropic.Name+", an API of Anthropic's messages; the key of an API, if it needs one, is taken from "+api.KeyEnv)
	flags.String(baseURLFlag, "", "where the API is (default "+openai.DefaultBaseURL+" for -provider "+openai.Name+", "+anthropic.DefaultBaseURL+" for "+anthropic.Name+"); Ollama's is http://localhost:11434/v1 for "+openai.Name+", http://localhost:11434 for "+anthropic.Name)
	flags.String(modelFlag, "", "the model asked of the provider, by the provider's name of it; Claude Code's own without it")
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
	// server, gradus mcp.
	self, err := os.Executable()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus: its own program, which serves the model's tools, is not found: %v\n", err)
		return exitError
	}
	dir, err := coursesDir(*coursesFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus: %v\n", err)
		return exitError
	}
	chosen, kept, flagged, err := startSettings(flags, dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gradus: %v\n", err)
		return exitError
	}
	// The key is read here, by the name gradus gives it, and passed to the adapter: nothing else
	// reads the environment for it (entry 27). It goes to the API gradus starts with alone, as when
	// the flags alone chose: a choice of the page for another API or address is called with none.
	// The page tells whether its choice has the key, never what it is.
	key := strings.TrimSpace(os.Getenv(api.KeyEnv))
	keyed := func(s settings.Settings) bool { return key != "" && sameAPI(s, chosen) }
	// using is the line that tells the learner what the model is called through, of the choice
	// built last; the keeper of the settings builds and uses a choice under its own lock.
	var using string
	build := func(s settings.Settings) (provider.Provider, error) {
		c := choice{name: s.Provider, baseURL: s.BaseURL, model: s.Model, self: self}
		if keyed(s) {
			c.key = key
		} else {
			c.withheld = key != ""
		}
		p, line, err := chooseProvider(c)
		using = line
		return p, err
	}
	model, err := build(chosen)
	if err != nil {
		if flagged {
			_, _ = fmt.Fprintf(stderr, "gradus: %v\n", err)
		} else {
			_, _ = fmt.Fprintf(stderr, "gradus: the settings in %s choose what cannot be called: %v; choose by the flags, then again on the page of the settings\n", filepath.Join(dir, settings.FileName), err)
		}
		return exitUsage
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
	// The address holds gradus's token, which lets in the browser that opens it, and no other user of the
	// machine (DECISIONS.md, entry 46): it is printed here and written nowhere else.
	entry, err := token.Load(dir, log.Printf)
	if err != nil {
		_ = listener.Close()
		_, _ = fmt.Fprintf(stderr, "gradus: its token, which lets the learner's browser in, is not kept: %v\n", err)
		return exitError
	}
	_, _ = fmt.Fprintf(stdout, "gradus is at http://%s/?%s=%s — Ctrl+C stops it.\n", listener.Addr(), token.Param, entry.Secret())
	_, _ = fmt.Fprintf(stdout, "The courses are kept in %s.\n", dir)
	_, _ = fmt.Fprintln(stdout, using)

	// The kits are those of the binary and the learner's own, in their folder beside the courses
	// (DECISIONS.md, entry 45).
	registry := kits.NewRegistry(builtin, kits.OwnFolder(dir))
	registry.Recover()
	// The model is reached through the provider the learner chose (DECISIONS.md, entry 27). Its
	// calls run in ctx: they end when gradus stops, not when a page goes.
	store := course.NewStore(dir)
	// The courses this gradus acted in are its own until it ends (entry 30).
	defer store.Close()
	tu := tutor.New(ctx, store, model, registry)
	// What the learner chooses on the page of the settings is written into its file and called from
	// the next call on, over the flags (entry 27).
	chooser := settings.NewKeeper(dir, chosen, kept, keyed, build, func(p provider.Provider) {
		tu.Choose(p)
		_, _ = fmt.Fprintln(stdout, "The settings changed. "+using)
	})
	// The image of each kit's container is built by the learner's own Docker, for their uid, on their
	// action alone (DECISIONS.md, entries 35 and 41); a build ends when gradus stops.
	images := image.NewBuilders(ctx, image.Config{Docker: docker.CLI{}, UID: os.Getuid(), GID: os.Getgid(), Built: registry.Built,
		Retired: kits.Retired, Lost: registry.Lost,
		Gone: func(kit kits.Kit) bool { return registry.Now().Named(kit.ID).Standing == kits.Gone }})
	// The container of a course runs from the image of its kit, started by the lesson's page or a command of
	// the model and stopped once no page of the course is open and no command runs, and when gradus
	// stops; those a gradus before left are removed.
	ides := container.NewManager(ctx, container.Config{Docker: docker.CLI{}, UID: os.Getuid(), GID: os.Getgid(), Images: images, Theme: chooser.Theme, Take: tu.Take,
		Named: func(id string) kits.Named { return registry.Now().Named(id) }})
	// The example of a kit of the learner's own runs in a container of the kit once its image is built,
	// or they ask for it (entry 45).
	env := example.New(ctx, images, registry, dir)
	env.Execute(ides)
	// What Docker holds still of a kit the learner deleted leaves it.
	env.FinishDeletions()
	// The model's commands run in the course's container too: in gradus itself in an API's loop, and
	// through gradus's own address from gradus mcp, which an engine starts: plain HTTP, since gradus
	// listens on 127.0.0.1 alone.
	own := url.URL{Scheme: "http", Host: listener.Addr().String()}
	tu.Execute(ides, own.String())
	err = server.Serve(ctx, listener, tu, env, ides, chooser, entry)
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

// The flags of the model's choice.
const (
	providerFlag = "provider"
	modelFlag    = "model"
	baseURLFlag  = "base-url"
)

// startSettings is the settings gradus starts with, those of its file — the zero Settings where
// there is none —, and whether the flags made the choice of the model: the flags of the model
// choose for this run alone and write nothing; without them, the settings the learner chose on the
// page, kept in the folder of courses (DECISIONS.md, entry 27); with neither, the learner's own
// Claude Code with its own model. The language and the theme of the interface are the file's, flags
// or not. Its
// error is a file of the settings that cannot be read.
func startSettings(flags *flag.FlagSet, dir string) (settings.Settings, settings.Settings, bool, error) {
	kept, _, err := settings.Load(dir)
	if err != nil {
		return settings.Settings{}, settings.Settings{}, false, err
	}
	flagged := false
	flags.Visit(func(f *flag.Flag) {
		flagged = flagged || f.Name == providerFlag || f.Name == modelFlag || f.Name == baseURLFlag
	})
	if flagged {
		value := func(name string) string { return flags.Lookup(name).Value.String() }
		return settings.Settings{
			Provider: value(providerFlag),
			Model:    value(modelFlag),
			BaseURL:  value(baseURLFlag),
			Language: kept.Language,
			Theme:    kept.Theme,
		}, kept, true, nil
	}
	s := kept
	// A file with no provider, one that holds the other settings alone, leaves it Claude Code.
	if s.Provider == "" {
		s.Provider = claudecode.Name
	}
	return s, kept, false, nil
}
