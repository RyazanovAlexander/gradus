// Package example runs the example of a kit of the learner's own (DECISIONS.md, entry 45), so that they
// see whether the kit works: once a build of the kit ends well, or its image is found there with an example
// that has not run, as a part of their one action; and again when they ask. The files of the kit's example/
// are written, each executable, as a lesson's folder of a folder of gradus's own, and the command of the
// kit's teacher.yaml, checked as a command of the model, runs in a container of the kit's own (package
// container), which is removed whatever the outcome, and the folder with it; a kit of no command has its
// container started. How it ended is written into the mark of the kit's confirmation, and what it wrote
// stays here, while gradus runs. It calls no model, and hinders neither a goal nor a lesson.
package example

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The states of an example beside the outcomes of package kits, which a mark holds.
const (
	// Running: the example runs, or waits for its container.
	Running = "running"
	// Unknown: gradus could not run it — Docker did not answer, or the disk refused —, which says nothing
	// of the kit, and is in no mark.
	Unknown = "unknown"
)

// State is the example of a kit as the interface takes it, in JSON: running, since when; ended, as
// kits.CheckOutcome names it, with the code, when, and, while the gradus that ran it runs, the last lines
// of what it wrote, or of the log of a container that did not start, none if it wrote nothing, with what
// failed; or unknown, with why. Of an example an earlier gradus ran the lines are nil, and absent.
type State struct {
	State     string     `json:"state"`
	StartedAt *time.Time `json:"startedAt,omitempty"`
	Code      *int       `json:"code,omitempty"`
	At        *time.Time `json:"at,omitempty"`
	Output    []string   `json:"output,omitzero"`
	Error     string     `json:"error,omitempty"`
}

// Containers run the example in a container of the kit of its own, and hold those of the courses:
// *container.Manager.
type Containers interface {
	// RemoveKit removes the containers of the courses of the kit with the id, which was deleted.
	RemoveKit(ctx context.Context, id string) error
	// Wake tells the pages of the courses that the state of a kit may be another.
	Wake()
	Example(ctx context.Context, kit kits.Kit, workspace, dir string, argv []string, limit time.Duration) (container.Result, error)
}

// Environment is the images of the kits (package image), with the example of each kit of the learner's
// own: a build of one that ends well runs it.
type Environment struct {
	*image.Builders
	registry *kits.Registry
	place    place
	ctx      context.Context
	logf     func(format string, args ...any)
	clock    func() time.Time

	mu         sync.Mutex
	containers Containers
	// closed is set when gradus stops: nothing runs after it.
	closed  bool
	byKit   map[string]*run
	running sync.WaitGroup
	// deleting holds one deletion of a kit at a time, by its id.
	deleting map[string]*sync.Mutex
}

// run is the run of the example of a version of a kit, under way or ended: the last of the kit.
type run struct {
	kit kits.Kit
	// ctx ends once the run is given up, by cancel, or has ended.
	ctx    context.Context
	cancel context.CancelFunc
	state  State
	// done is closed once the run has ended, its container and its folder removed.
	done chan struct{}
}

// New is the environment of the kits, images being those of their containers, registry the kits as they
// are and courses the folder of courses, in which the folders of the examples are, hidden. It ends every
// run with ctx, and removes the folders a gradus killed left there.
func New(ctx context.Context, images *image.Builders, registry *kits.Registry, courses string) *Environment {
	e := &Environment{Builders: images, registry: registry, place: place{courses: courses}, ctx: ctx, logf: log.Printf, clock: time.Now, byKit: map[string]*run{}, deleting: map[string]*sync.Mutex{}}
	images.Ready(e.ready)
	if err := e.place.sweep(); err != nil {
		e.logf("gradus: the folders of the examples of kits an earlier gradus left stay: %s", err)
	}
	return e
}

// Execute gives the containers the examples run in, whose own images are the environment's; with none,
// no example runs.
func (e *Environment) Execute(containers Containers) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.containers = containers
}

// Build is Builders.Build. A run under way of a version of the kit no more the one confirmed, whose outcome
// nobody will be told, is given up, so that the build has the machine; the build does not wait for its end.
func (e *Environment) Build(ctx context.Context, kit kits.Kit) image.State {
	e.mu.Lock()
	if r := e.byKit[kit.ID]; r != nil && !e.confirmed(r.kit) {
		r.cancel()
	}
	e.mu.Unlock()
	return e.Builders.Build(ctx, kit)
}

// confirmed says whether the kit is the version the learner confirmed last, as its files are now: whoever
// asks may have taken it before another was.
func (e *Environment) confirmed(kit kits.Kit) bool {
	now := e.registry.Now().Named(kit.ID)
	return now.Standing == kits.Ready && now.Kit.Is(kit)
}

// ready runs the example of the kit whose image is there: of the version the learner confirmed last,
// which may be another than the one built, of the same image. One found there runs only an example that
// has not run.
func (e *Environment) ready(built kits.Kit, anew bool) func() {
	kit := e.registry.Now().Named(built.ID).Kit
	if !kit.Own() || !kit.Usable() || image.Hash(kit) != image.Hash(built) || !anew && kit.Checked != nil {
		return func() {}
	}
	start, _ := e.begin(kit)
	if !anew {
		// The learner waits for the answer to their action.
		return func() { go start() }
	}
	return start
}

// RunExample is the learner's action that runs the example of the kit again. It gives the state of the
// kit's image, and whether the example runs: it does not with no image there, and one that runs already
// goes on.
func (e *Environment) RunExample(ctx context.Context, kit kits.Kit) (image.State, bool) {
	state := e.State(ctx, kit)
	if !kit.Own() || !kit.Usable() || state.State != image.Built {
		return state, false
	}
	start, runs := e.begin(kit)
	go start()
	return state, runs
}

// Example is the example of the kit as it is: the run of this very version, or how the mark of the
// kit says that it ended; nil for one that has not run, and for a kit of the binary, whose example gradus
// does not have.
func (e *Environment) Example(kit kits.Kit) *State {
	if !kit.Own() {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	marked := kit.Checked
	if r := e.byKit[kit.ID]; r != nil && r.kit.Is(kit) && r.state.State != "" {
		// Another gradus over the same folder may have run it since.
		if r.state.State == Running || marked == nil || !marked.At.After(*r.state.At) {
			state := r.state
			return &state
		}
	}
	if marked == nil {
		return nil
	}
	return &State{State: string(marked.Outcome), Code: marked.Code, At: &marked.At}
}

// Previous is the version of the kit of the learner's own that its confirmation replaced, if it can be put
// back in the place of this one and used at once: the learner had confirmed it, and Docker holds its image
// still; nil for none, and when Docker does not say.
func (e *Environment) Previous(ctx context.Context, kit kits.Kit) *kits.Previous {
	own, found := e.registry.Now().OwnKit(kit.ID)
	if !found || own.Hash != kit.Confirmed {
		return nil
	}
	previous, found := e.registry.PreviousKit(own)
	if !found || !e.Holds(ctx, previous) {
		return nil
	}
	return &kits.Previous{Hash: previous.Confirmed, Standing: kits.Ready}
}

// begin takes the example of the kit for running, unless it runs already or the kit is no more the version
// confirmed, and gives what starts it, once,
// after the run of another version, given up, has ended with its container, and whether it runs.
func (e *Environment) begin(kit kits.Kit) (start func(), runs bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	before := e.byKit[kit.ID]
	switch {
	case e.closed || e.ctx.Err() != nil || e.containers == nil:
		return func() {}, false
	case before != nil && before.kit.Is(kit) && before.state.State == Running && before.ctx.Err() == nil:
		return func() {}, true
	case !e.confirmed(kit):
		return func() {}, false
	case before != nil:
		before.cancel()
	}
	ctx, cancel := context.WithCancel(e.ctx)
	now := e.clock().UTC()
	r := &run{kit: kit, ctx: ctx, cancel: cancel, state: State{State: Running, StartedAt: &now}, done: make(chan struct{})}
	containers := e.containers
	e.byKit[kit.ID] = r
	e.running.Add(1)
	return func() {
		e.Wake(kit.ID)
		if before != nil {
			<-before.done
		}
		go e.run(r, containers)
	}, true
}

// run runs the example, writes how it ended into the mark, and tells those who watch the kit. Of a run
// given up, by a newer version or by gradus's stop, nothing is written.
func (e *Environment) run(r *run, containers Containers) {
	ctx := r.ctx
	defer e.running.Done()
	defer close(r.done)
	defer r.cancel()
	defer e.Wake(r.kit.ID)
	state := e.check(ctx, r.kit, containers)
	if ctx.Err() == nil && state.State != "" && state.State != Unknown {
		err := e.registry.Checked(r.kit, kits.Checked{Outcome: kits.CheckOutcome(state.State), Code: state.Code, At: *state.At})
		if err != nil && !errors.Is(err, kits.ErrAnotherHash) {
			e.logf("gradus: how the example of the kit %s ended is not kept: %s", r.kit.ID, err)
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if ctx.Err() != nil {
		state = State{}
	}
	r.state = state
}

// check runs the example of the kit and gives how it ended, the zero State for one given up.
func (e *Environment) check(ctx context.Context, kit kits.Kit, containers Containers) State {
	res, err := e.inFolder(ctx, kit, containers)
	at := e.clock().UTC()
	state := State{At: &at}
	fallen := new(container.NotReadyError)
	switch {
	case ctx.Err() != nil, errors.Is(err, container.ErrStopping), errors.Is(err, container.ErrAnotherVersion):
		return State{}
	case errors.As(err, &fallen) && fallen.State.State == container.Crashed:
		state.State, state.Code, state.Error = string(kits.NotStarted), fallen.State.ExitCode, fallen.State.Error
		state.Output = lastOf(fallen.State.Output)
	case err != nil:
		state.State, state.Error = Unknown, err.Error()
		if errors.As(err, &fallen) && fallen.State.Error != "" {
			state.Error = fallen.State.Error
		}
	default:
		state.Output = lastOf(strings.Split(res.Output, "\n"))
		switch {
		case res.TimedOut:
			state.State = string(kits.TimedOut)
		case res.Code != 0:
			state.State, state.Code = string(kits.ExampleFailed), &res.Code
		default:
			state.State = string(kits.Passed)
		}
	}
	state.Error = cut(state.Error)
	return state
}

// inFolder runs the example in a folder of its own, which is removed once it has ended.
func (e *Environment) inFolder(ctx context.Context, kit kits.Kit, containers Containers) (container.Result, error) {
	folder, remove, err := e.place.put(kit.Files)
	if err != nil {
		return container.Result{}, fmt.Errorf("the files of the example could not be written: %w", err)
	}
	defer func() {
		if err := remove(); err != nil {
			e.logf("gradus: the folder of the example of the kit %s stays: %s", kit.ID, err)
		}
	}()
	argv := kit.Commands.Example
	if len(argv) > 0 {
		if _, err := workspace.CheckRun(folder, kit.Commands, workspace.RunInput{Command: argv, Dir: lessonFolder}); err != nil {
			return container.Result{}, err
		}
	}
	return containers.Example(ctx, kit, folder, lessonFolder, argv, kit.Commands.Limit)
}

// The bounds of what is kept of an output: lines, and bytes of all of them.
const (
	maxLines = 200
	maxBytes = container.OutputLimit
)

// lastOf are the last of the lines that are not blank, within the bounds; of a line past them all, its
// end. With none it is empty, not nil: that nothing was written is known.
func lastOf(lines []string) []string {
	kept := []string{}
	left := maxBytes
	for i := len(lines) - 1; i >= 0 && len(kept) < maxLines && left > 0; i-- {
		line := strings.TrimRight(strings.ToValidUTF8(lines[i], "�"), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if len(line) > left {
			if len(kept) > 0 {
				break
			}
			line = endOf(line, left)
		}
		left -= len(line)
		kept = append([]string{line}, kept...)
	}
	return kept
}

// cut is the error within the bounds: Docker may quote what a kit made.
func cut(said string) string {
	return endOf(strings.ToValidUTF8(said, "�"), maxBytes)
}

// endOf is the end of the text of at most n bytes, from the start of a character.
func endOf(text string, n int) string {
	if len(text) <= n {
		return text
	}
	at := len(text) - n
	for at < len(text) && !utf8.RuneStart(text[at]) {
		at++
	}
	return text[at:]
}

// Wait waits for the runs and the builds under way, which end when gradus stops, until ctx ends.
func (e *Environment) Wait(ctx context.Context) error {
	built := e.Builders.Wait(ctx)
	e.mu.Lock()
	e.closed = true
	for _, r := range e.byKit {
		r.cancel()
	}
	e.mu.Unlock()
	done := make(chan struct{})
	go func() {
		e.running.Wait()
		close(done)
	}()
	select {
	case <-done:
		return built
	case <-ctx.Done():
		return errors.Join(built, errors.New("the examples of the kits did not end: "+ctx.Err().Error()))
	}
}
