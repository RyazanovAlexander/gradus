package image

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The states of the course's environment, as the screen draws them ("The lesson with the IDE" of
// draft/mockup/README.md).
const (
	// NoDocker: no docker program, or its daemon does not answer; gradus says to install Docker.
	NoDocker = string(docker.NoDocker)
	// NoAccess: the daemon refuses the learner's user, who is not in Docker's group.
	NoAccess = string(docker.NoAccess)
	// Unsupported: what answers is Podman, or a rootless Docker, on which gradus runs no container; Cause
	// says which.
	Unsupported = string(docker.Unsupported)
	// NotBuilt: Docker answers, and the image of these files for this uid is not there.
	NotBuilt = "not-built"
	// Building: the build runs, with its step and its output.
	Building = "building"
	// Built: the image is there.
	Built = "built"
	// Failed: the last build failed, with its step, the tail of its output and its exit code; or
	// gradus cannot build the image on this system at all, with the error alone.
	Failed = "failed"
)

// State is the state of the course's environment as the screen takes it, in JSON.
type State struct {
	State string `json:"state"`
	// Image is the image's name and tag.
	Image string `json:"image,omitempty"`
	// Version is the hash of the files of a kit of the learner's own the state is of, as they confirmed
	// them, which the server gives: a kit is asked for by its id, and may be another version by then.
	Version string `json:"version,omitempty"`
	// Step is the step the build is at, or failed at: the k of BuildKit's [k/N], its N, and the name
	// of the step from the Dockerfile.
	Step *Step `json:"step,omitempty"`
	// StartedAt is when the build began.
	StartedAt time.Time `json:"startedAt,omitzero"`
	// Output is the last lines of the build's output, oldest first.
	Output []string `json:"output,omitempty"`
	// ExitCode is that of `docker build` that failed.
	ExitCode *int `json:"exitCode,omitempty"`
	// Error says what failed: the error of the build, what docker said, or why there is no build.
	Error string `json:"error,omitempty"`
	// Cause names why a container of a course did not start, where gradus knows it and the screen says it
	// in the learner's language: container.CauseProfile, with what docker said in Output; or why it starts none
	// on what answers in Docker's place, docker.CausePodman and docker.CauseRootless. Of any other Error alone
	// says it.
	Cause string `json:"cause,omitempty"`
	// Ran says of a container of a course that ended by itself that its web interface had answered: it
	// started, and fell later. Of a kit with no web interface nobody knows, and nothing is said.
	Ran bool `json:"ran,omitempty"`
	// Lacks are the limits Docker on this machine cannot hold for a container of a course: memory and
	// pids, for which none was started, or swap, without which one starts and runs (DECISIONS.md, entry 44).
	Lacks []string `json:"lacks,omitempty"`
}

// Step is a step of the build: the k-th of N, by its name — the mark the kit's Dockerfile gives it,
// or else the instruction as BuildKit writes it (DECISIONS.md, entry 41).
type Step struct {
	N    int    `json:"n"`
	Of   int    `json:"of"`
	Name string `json:"name"`
	// line is the instruction as the build's output writes it; staged says that BuildKit counted the
	// step in a stage it named, of a Dockerfile of more than one.
	line   string
	staged bool
}

// tailLines is how many of the last lines of the build's output are kept; maxLine is how long a
// line is kept, the rest of it dropped.
const (
	tailLines = 200
	maxLine   = 4096
)

// The lines of the build's output that say where it is: BuildKit's `#<vertex> [k/N] <instruction>`,
// `[<stage> k/N]` in a Dockerfile of more than one stage, and `#<vertex> ERROR: …`, and the old
// builder's `Step k/N : <instruction>`.
var (
	buildkitStep  = regexp.MustCompile(`^#(\d+) \[(?:([^\] ]+) )?(\d+)/(\d+)\] (.*)$`)
	buildkitError = regexp.MustCompile(`^#(\d+) ERROR`)
	legacyStep    = regexp.MustCompile(`^Step (\d+)/(\d+) : (.*)$`)
)

// Config is what a Builder is made of.
type Config struct {
	// Docker is the learner's docker program.
	Docker docker.CLI
	// UID and GID are the learner's, which the image is built for; negative, as on Windows, or
	// root's, 0, there is no build.
	UID, GID int
	// Kit is the kit whose image is built.
	Kit kits.Kit
	// Built is told that the image of the kit is there, built or found when its build was asked for,
	// and answers whether the images of the kit's other versions may go: kits.Registry.Built, which
	// keeps the image of a version the learner may put back. nil for always.
	Built func(kits.Kit) bool
	// Retired are the ids of the kits the binary once had, kits.Retired: what Docker holds of them leaves it
	// once a build ends well.
	Retired []string
	// Lost says why a kit of the learner's own, given by its ID and Home, has no folder, "" for one that
	// has: kits.Registry.Lost. nil for no such kits.
	Lost func(kits.Kit) string
	// Gone says that the kit, one of the learner's own, is there no more, deleted since the caller took
	// it: nothing of it is built. nil for never.
	Gone func(kits.Kit) bool
}

// built is Built of the config.
func (cfg Config) built(kit kits.Kit) bool {
	return cfg.Built == nil || cfg.Built(kit)
}

// gone is Gone of the config.
func (cfg Config) gone(kit kits.Kit) bool {
	return kit.Own() && cfg.Gone != nil && cfg.Gone(kit)
}

// Builder builds the image of a kit, one build at a time, and says what state the environment of
// the kit's courses is in. A build goes on whatever page asked for it, and ends when gradus stops.
type Builder struct {
	cli      docker.CLI
	uid, gid int
	kit      kits.Kit
	tag      string
	// broken is why there is no build on this system or of these files, if there is none.
	broken error
	tarred []byte
	// built is told of the image there, and answers whether those of other versions may go.
	built func(kits.Kit) bool
	// gone says that the kit was deleted.
	gone func(kits.Kit) bool
	// ready is Builders.Ready's, of a kit just built; nil for a builder with no other beside it.
	ready func(kit kits.Kit, anew bool) func()
	// tidy is Builders.tidy; nil for a builder with no other beside it.
	tidy func(ctx context.Context)
	// logf is gradus's log, where the builder says what it removed of earlier versions.
	logf func(format string, args ...any)

	// ctx is gradus's: a build ends with it.
	ctx context.Context
	// starting holds a request to build for its probe of Docker, so that two do not both start.
	starting sync.Mutex

	// shared is what the builder has with those of the other versions of its kit.
	shared *shared

	mu   sync.Mutex
	last *build
}

// shared is what the builders of the versions of one kit share: those who watch the kit's builds, and
// the builder of the version asked for last, whose build alone removes what other versions left
// (prune); nil for a builder with no other beside it.
type shared struct {
	mu       sync.Mutex
	asked    *Builder
	watchers map[chan struct{}]struct{}
}

func newShared() *shared {
	return &shared{watchers: map[chan struct{}]struct{}{}}
}

// ask says that the version of the builder is asked for: its state, its image or its build.
func (s *shared) ask(b *Builder) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = b
}

// current says whether no other version of the kit was asked for after the builder's.
func (s *shared) current(b *Builder) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.asked == nil || s.asked == b
}

// watch gives a channel that has a value whenever the state of a build changes, at most one waiting,
// and a function that stops it.
func (s *shared) watch() (<-chan struct{}, func()) {
	changed := make(chan struct{}, 1)
	s.mu.Lock()
	s.watchers[changed] = struct{}{}
	s.mu.Unlock()
	return changed, func() {
		s.mu.Lock()
		delete(s.watchers, changed)
		s.mu.Unlock()
	}
}

func (s *shared) notify() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for changed := range s.watchers {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
}

// build is one run of `docker build`, under way or ended.
type build struct {
	startedAt  time.Time
	step       Step
	vertices   map[string]Step // BuildKit's vertex → its step
	failedStep *Step           // the step of the vertex that failed, nil if none
	tail       []string
	running    bool
	exitCode   *int
	err        string
	// ctx ends with gradus, or by stop, once the kit is deleted (Builders.Stop).
	ctx  context.Context
	stop context.CancelFunc
	// done is closed once the build has ended, and what it removed of earlier versions with it.
	done chan struct{}
}

// newBuild is a build that begins now, and ends with ctx.
func newBuild(ctx context.Context) *build {
	run := &build{startedAt: time.Now().UTC(), vertices: map[string]Step{}, running: true, done: make(chan struct{})}
	run.ctx, run.stop = context.WithCancel(ctx)
	return run
}

// NewBuilder is the builder of the image of the kit of cfg for its uid and gid, whose builds end
// when ctx does.
func NewBuilder(ctx context.Context, cfg Config) *Builder {
	return newVersionBuilder(ctx, cfg, newShared())
}

// newVersionBuilder is NewBuilder, for a kit whose other versions have builders too.
func newVersionBuilder(ctx context.Context, cfg Config, shared *shared) *Builder {
	b := &Builder{cli: cfg.Docker, uid: cfg.UID, gid: cfg.GID, kit: cfg.Kit, built: cfg.built, gone: cfg.gone, ctx: ctx, logf: log.Printf, shared: shared}
	b.broken = b.prepare()
	return b
}

// errUnconfirmed is why nothing is built of a kit of the learner's own they did not confirm.
var errUnconfirmed = errors.New("the learner has not confirmed the files of this kit: nothing of it is built")

// errDeleted is why nothing is built of a kit of the learner's own they deleted.
var errDeleted = errors.New("the learner deleted this kit")

// prepare reads the kit's image: its tag for the uid, and the context of its build. A kit that is not
// kits.Kit.Usable has neither (DECISIONS.md, entry 45).
func (b *Builder) prepare() error {
	if !b.kit.Usable() {
		return errUnconfirmed
	}
	var err error
	if b.tag, err = Tag(b.uid, b.gid, b.kit, Hash(b.kit)); err != nil {
		return err
	}
	b.tarred, err = contextTar(b.kit)
	return err
}

// Kit is the id of the kit whose image the builder builds.
func (b *Builder) Kit() string {
	return b.kit.ID
}

// Image is the name and tag of the image the builder builds, empty if it builds none.
func (b *Builder) Image() string {
	return b.tag
}

// State is the state of the course's environment. While a build runs it is the build's; otherwise
// Docker is asked anew — whether it answers, and whether it holds the image —, so that the learner's
// action that checks again is a new State. A build that failed is remembered by this gradus alone.
func (b *Builder) State(ctx context.Context) State {
	if b.broken != nil {
		return State{State: Failed, Error: b.broken.Error()}
	}
	if state, running := b.running(); running {
		return state
	}
	state, ready := b.docker(ctx)
	b.mu.Lock()
	defer b.mu.Unlock()
	// A build may have begun, or ended, while Docker was asked: its state is the newer.
	if b.last != nil && b.last.running {
		return b.last.state(b.tag, b.kit.Image.Marks)
	}
	if !ready {
		return state
	}
	if b.last != nil && b.last.failed() {
		return b.last.state(b.tag, b.kit.Image.Marks)
	}
	return State{State: NotBuilt, Image: b.tag}
}

// running is the state of the build under way, if one is.
func (b *Builder) running() (State, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.last != nil && b.last.running {
		return b.last.state(b.tag, b.kit.Image.Marks), true
	}
	return State{}, false
}

// docker probes Docker and looks for the image: the state if it is not one to build in — Docker
// missing or refusing, Podman in its place, the image there —, and false; or true, Docker ready and no
// image. Whether Docker is rootless is asked before a build alone: with the image there, the start of a container asks it.
func (b *Builder) docker(ctx context.Context) (State, bool) {
	probe := b.cli.Probe(ctx)
	if probe.Status != docker.OK {
		return State{State: string(probe.Status), Image: b.tag, Error: probe.Detail, Cause: probe.Cause}, false
	}
	exists, err := b.cli.ImageExists(ctx, b.tag)
	if err != nil {
		return State{State: NoDocker, Image: b.tag, Error: err.Error()}, false
	}
	if exists {
		return State{State: Built, Image: b.tag}, false
	}
	if b.cli.Rootless(ctx) {
		return State{State: Unsupported, Image: b.tag, Error: docker.RootlessDetail, Cause: docker.CauseRootless}, false
	}
	return State{}, true
}

// Build starts the build, the learner's explicit action, and gives the state it leaves: building,
// and the build under way if one was; or, with no build started, Docker missing, refusing or unsupported, the
// image built already, or no build on this system.
func (b *Builder) Build(ctx context.Context) State {
	if b.broken != nil {
		return State{State: Failed, Error: b.broken.Error()}
	}
	b.starting.Lock()
	defer b.starting.Unlock()
	if state, running := b.running(); running {
		return state
	}
	if state, ok := b.docker(ctx); !ok {
		return state
	}
	if b.ctx.Err() != nil {
		return State{State: Failed, Image: b.tag, Error: "gradus is stopping"}
	}
	b.mu.Lock()
	// Asked under the lock Builders.Stop takes after the deletion of the kit: a build either is seen by it
	// or does not begin.
	if b.gone(b.kit) {
		b.mu.Unlock()
		return State{State: Failed, Error: errDeleted.Error()}
	}
	run := newBuild(b.ctx)
	b.last = run
	state := run.state(b.tag, b.kit.Image.Marks)
	b.mu.Unlock()
	b.shared.notify()
	go b.run(run)
	return state
}

// run runs `docker build` with the files of the kit's image as its context on stdin, through BuildKit, its
// output plain, for the learner's uid, keeping BuildKit's cache — no --no-cache —, so that a build
// that failed goes on from the step it failed at; and the base as the digest pins it — no --pull. A
// build that ended with the image in Docker removes what earlier versions left (prune), if they may go,
// and what the kits that are no more left (Builders.tidy), before it is done, so that gradus, stopping,
// waits for that too.
func (b *Builder) run(run *build) {
	defer close(run.done)
	defer run.stop()
	cmd, err := b.cli.Command(run.ctx, []string{"DOCKER_BUILDKIT=1"},
		"build", "--progress=plain",
		"--tag", b.tag,
		"--label", Label,
		"--label", KitLabel+"="+b.kit.ID,
		"--build-arg", "LEARNER_UID="+strconv.Itoa(b.uid),
		"--build-arg", "LEARNER_GID="+strconv.Itoa(b.gid),
		"-")
	if err != nil {
		b.end(run, nil, err.Error())
		return
	}
	output, written := io.Pipe()
	// One writer for both: exec gives the process one pipe for its stdout and its stderr.
	cmd.Stdout = written
	cmd.Stderr = written
	cmd.Stdin = bytes.NewReader(b.tarred)
	if err := cmd.Start(); err != nil {
		b.end(run, nil, "start docker build: "+err.Error())
		return
	}
	read := make(chan struct{})
	go func() {
		defer close(read)
		readLines(output, func(line string) { b.take(run, line) })
	}()
	err = cmd.Wait()
	_ = written.Close()
	<-read
	switch exit := new(exec.ExitError); {
	case err == nil:
		// docker build may end well and leave Docker no image: a builder of buildx that is not
		// Docker's own — the driver docker-container — keeps what it built in its cache unless told
		// to load it, and --load is a flag the older docker build, BuildKit's without buildx, does
		// not take. So the build is the image Docker holds after it, whatever the builder.
		code := 0
		missing := b.loaded()
		// Whoever sees the image built finds no earlier version to put back.
		alone := missing == "" && b.built(b.kit)
		then := func() {}
		if missing == "" && b.ready != nil {
			then = b.ready(b.kit, true)
		}
		b.end(run, &code, missing)
		then()
		if alone {
			b.prune()
		}
		if missing == "" && b.tidy != nil {
			b.tidy(run.ctx)
		}
	case b.ctx.Err() != nil:
		b.end(run, nil, "the build was stopped: gradus stopped")
	case run.ctx.Err() != nil:
		b.end(run, nil, "the build was stopped: "+errDeleted.Error())
	case errors.As(err, &exit):
		code := exit.ExitCode()
		b.end(run, &code, "")
	default:
		b.end(run, nil, "docker build: "+err.Error())
	}
}

// take keeps a line of the build's output, and the step it says the build is at.
func (b *Builder) take(run *build, line string) {
	b.mu.Lock()
	if m := buildkitStep.FindStringSubmatch(line); m != nil {
		k, _ := strconv.Atoi(m[3])
		of, _ := strconv.Atoi(m[4])
		run.step = Step{N: k, Of: of, line: m[5], staged: m[2] != ""}
		run.vertices[m[1]] = run.step
	} else if m := legacyStep.FindStringSubmatch(line); m != nil {
		k, _ := strconv.Atoi(m[1])
		of, _ := strconv.Atoi(m[2])
		run.step = Step{N: k, Of: of, line: m[3]}
	} else if m := buildkitError.FindStringSubmatch(line); m != nil && run.failedStep == nil {
		if step, found := run.vertices[m[1]]; found {
			run.failedStep = &step
		}
	}
	run.tail = append(run.tail, line)
	if len(run.tail) > tailLines {
		run.tail = append(run.tail[:0], run.tail[len(run.tail)-tailLines:]...)
	}
	b.mu.Unlock()
	b.shared.notify()
}

// end ends the build with docker's exit code, or with nil and the error that kept it from one; a
// build that exited 0 and still failed has its error too.
func (b *Builder) end(run *build, exitCode *int, err string) {
	b.mu.Lock()
	run.running = false
	run.exitCode = exitCode
	run.err = err
	if exitCode != nil && *exitCode != 0 {
		run.tail = ownWords(run.tail)
		run.err = lastError(run.tail, *exitCode)
	}
	b.mu.Unlock()
	b.shared.notify()
}

// loaded is why the image is not in Docker's store after a build that ended well, empty if it is.
func (b *Builder) loaded() string {
	exists, err := b.cli.ImageExists(b.ctx, b.tag)
	switch {
	case err != nil:
		return "the build ended, and Docker did not say whether it holds the image: " + err.Error()
	case !exists:
		return "the build ended, and Docker holds no image " + b.tag + ": the builder of buildx in use is not Docker's own and kept the image to itself; `docker buildx use default` chooses Docker's own"
	}
	return ""
}

// failed says whether the build has ended and did not build the image: docker failed, could not
// run it, or left Docker no image.
func (r *build) failed() bool {
	return !r.running && (r.exitCode == nil || *r.exitCode != 0 || r.err != "")
}

// lastError is what the build said last of its failure: its last line that begins with ERROR, the
// vertex's number taken off and the command of a step that failed cut short — BuildKit quotes it
// whole, a step of the Dockerfile in a line, which the step's name says better —; or its exit code.
func lastError(tail []string, exitCode int) string {
	for i := len(tail) - 1; i >= 0; i-- {
		line := tail[i]
		if m := buildkitError.FindStringIndex(line); m != nil {
			line = strings.TrimSpace(line[strings.Index(line, " ")+1:])
		}
		if strings.HasPrefix(line, "ERROR") {
			return shortenProcess(line)
		}
	}
	return "docker build exited with " + strconv.Itoa(exitCode)
}

// shownStep is how much of an instruction a step with no mark is named by.
const shownStep = 80

// stepName is the name of the step: the mark the Dockerfile gives it, marks holding one for each
// step BuildKit numbers — where BuildKit counts the steps of one stage, as many as there are marks,
// and the step has one —; or else the instruction as the build's output writes it, cut short, as
// BuildKit numbers the steps of a Dockerfile of more than one stage, or of a builder that counts
// them otherwise (DECISIONS.md, entry 41).
func stepName(step Step, marks []string) string {
	if !step.staged && step.Of == len(marks) && step.N <= len(marks) && marks[step.N-1] != "" {
		return marks[step.N-1]
	}
	return cutShort(strings.TrimSpace(step.line), shownStep)
}

// failedProcess is BuildKit's word of a step's command that failed, the command quoted whole, or, of a line
// past maxLine, up to its end.
var failedProcess = regexp.MustCompile(`process "(.*?)(?:" did not complete successfully|$)`)

// shownCommand is how much of a failed command the error keeps.
const shownCommand = 60

// shortenProcess is the line with the command it quotes cut short; of a line whose end was dropped with
// the end of the command, all that follows is.
func shortenProcess(line string) string {
	at := failedProcess.FindStringSubmatchIndex(line)
	if at == nil {
		return line
	}
	return line[:at[2]] + cutShort(line[at[2]:at[3]], shownCommand) + line[at[3]:]
}

func cutShort(text string, n int) string {
	if runes := []rune(text); len(runes) > n {
		return string(runes[:n]) + "…"
	}
	return text
}

// What Docker says after a build that failed, over the last lines of the step: the step again, " > [k/N] RUN
// …:"; and under them its lines of the Dockerfile, from "Dockerfile:<line>" to a rule of twenty dashes. A
// line of a step's own output begins with its vertex or its time.
var (
	stepAgain   = regexp.MustCompile(`^ > \[[^\]]+\] `)
	excerptHead = regexp.MustCompile(`^Dockerfile:\d+$`)
)

const excerptRule = "--------------------"

// ownWords is the output of a build that failed without what Docker repeats at its end: the lines of the
// Dockerfile left out, and the step's command, in the lines that quote it whole, cut short. They say
// nothing of why the step failed, and are long: whoever is shown the end of the output, the learner or
// the tutor, would see them alone (DECISIONS.md, entry 45).
func ownWords(tail []string) []string {
	kept := make([]string, 0, len(tail))
	head, rule := -1, -1
	for i, line := range tail {
		switch {
		case excerptHead.MatchString(line):
			head, rule = i, -1
		case line == excerptRule:
			rule = i
		}
	}
	for i, line := range tail {
		switch {
		case head >= 0 && rule > head && i >= head && i <= rule:
			continue
		case stepAgain.MatchString(line):
			line = cutShort(line, shownStep)
		case buildkitError.MatchString(line), strings.HasPrefix(line, "ERROR"):
			line = shortenProcess(line)
		}
		kept = append(kept, line)
	}
	return kept
}

// state is the build as the screen takes it. Its step is the one it failed at, if BuildKit said
// which, or the last it began, named by its mark among marks (stepName).
func (r *build) state(tag string, marks []string) State {
	state := State{Image: tag, StartedAt: r.startedAt, Output: append([]string(nil), r.tail...)}
	step := r.step
	if r.failedStep != nil {
		step = *r.failedStep
	}
	if step.N > 0 {
		step.Name = stepName(step, marks)
		state.Step = &step
	}
	switch {
	case r.running:
		state.State = Building
	case !r.failed():
		state.State = Built
	default:
		state.State = Failed
		state.ExitCode = r.exitCode
		state.Error = r.err
	}
	return state
}

// Watch gives a channel that has a value whenever the state of the build changes, at most one
// waiting, and a function that stops it.
func (b *Builder) Watch() (<-chan struct{}, func()) {
	return b.shared.watch()
}

// busy says whether a build is under way, or what it removes of earlier versions.
func (b *Builder) busy() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.last == nil {
		return false
	}
	select {
	case <-b.last.done:
		return false
	default:
		return true
	}
}

// Wait waits for the build under way, which ends when gradus stops, until ctx ends.
func (b *Builder) Wait(ctx context.Context) error {
	b.mu.Lock()
	last := b.last
	b.mu.Unlock()
	if last == nil {
		return nil
	}
	select {
	case <-last.done:
		return nil
	case <-ctx.Done():
		return errors.New("the build of the image did not end: " + ctx.Err().Error())
	}
}

// readLines calls take with each line r gives that is not blank, without its line break, up to
// maxLine bytes of it.
func readLines(r io.Reader, take func(string)) {
	reader := bufio.NewReaderSize(r, maxLine)
	var line []byte
	for {
		chunk, err := reader.ReadSlice('\n')
		if len(line) < maxLine {
			line = append(line, chunk[:min(len(chunk), maxLine-len(line))]...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if text := strings.TrimRight(string(line), "\r\n"); text != "" {
			take(text)
		}
		line = line[:0]
		if err != nil {
			return
		}
	}
}
