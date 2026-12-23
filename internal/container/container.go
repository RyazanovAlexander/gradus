// Package container runs the container of a course (DECISIONS.md, entries 35 and 41): one for each
// course, from the image of its kit, which package image builds and of which gradus requires
// nothing; with no network, as the learner's uid, with no capability, no new privileges and a
// read-only root, a limit of processes and of memory with no swap, which Docker is asked for before the
// start (daemon.go, entry 44), widened only by what
// its kit names of gradus's short list — namespaces of the learner's own, the randomization of a
// process's addresses turned off by itself and the hardware's counters of the container's own
// processes, by gradus's profile of seccomp, and a TUN device (entry 44) —, its standard input
// open; the course's workspace/ mounted, and /tmp and the paths the kit names on a tmpfs, its volume
// of the cache where it names one, and nothing of the learner's home or environment. The start is
// the image's own. It starts one on the word of the lesson's page or of a command of the model,
// stops it once no page of the course is open and no command runs, when the course's goal names
// another kit and when gradus stops, tells one that fell by itself, bridges gradus to the kit's web
// interface inside it by `docker exec` of the kit's relay, a connection a relay, and runs the
// model's commands in it by `docker exec` too (Exec). It speaks to Docker through the learner's
// own docker program, package docker.
package container

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The states of a course's container, beside those of the image, package image's, which a course
// with no container has.
const (
	// Starting: the container is being started, or the kit's web interface in it does not answer yet.
	Starting = "starting"
	// Running: the kit's web interface answers through the bridge; for a kit with none, the
	// container runs.
	Running = "running"
	// Crashed: the container ended by itself, or could not be started, with its exit code, the tail of
	// its log and what failed; it is removed, and a start starts it again.
	Crashed = "crashed"
	// NoLimits: the container was not started, since Docker cannot hold the limits image.State.Lacks
	// names (DECISIONS.md, entry 44); a start asks Docker again.
	NoLimits = "no-limits"
)

// CauseProfile is the cause of a crash (image.State.Cause) of a container that did not start because
// the docker program does not see the file gradus's profile of seccomp is in (DECISIONS.md, entry 44).
const CauseProfile = "profile"

// over says whether a container of the state is no more, or never was: a start starts it again.
func over(state string) bool {
	return state == Crashed || state == NoLimits || state == image.Unsupported
}

// The labels of a course's container: what it is, the uid of the gradus that started it, its pid,
// and its course. A gradus that starts removes the containers of the first two, its own uid's,
// whose gradus is no longer alive (clean).
const (
	Label       = "io.gradus.container=course"
	UIDLabel    = "io.gradus.uid"
	PIDLabel    = "io.gradus.pid"
	CourseLabel = "io.gradus.course"
)

// DefaultGrace is how long a course's container stays once no page of the course is open: a page
// loaded again, or another page of the course opened, comes back well within it.
const DefaultGrace = 60 * time.Second

// workspace is where the course's workspace/ is mounted in every container: gradus's path, not a
// kit's. The other paths of a container are the kit's (kits.Container).
const workspace = "/workspace"

// tmpfsSize bounds each tmpfs of a path the kit names: a limit, not memory taken.
const tmpfsSize = "256m"

// Timings, variables so that a test need not wait as long.
var (
	// readyPoll is how often the kit's web interface is asked whether it answers while its container
	// starts.
	readyPoll = 250 * time.Millisecond
	// readyTimeout is how long the kit's web interface has to answer once its container runs:
	// code-server starts in a few seconds.
	readyTimeout = 60 * time.Second
	// runTimeout is how long `docker run` has to create and start the container: longer than a
	// question to the daemon, docker.Timeout, since it creates the container's layer and mounts; a
	// daemon that has not done it by then does not answer, and the container has crashed.
	runTimeout = 30 * time.Second
	// removeTimeout is how long a removal of a container is given before docker is interrupted.
	// A stop removes a running container at once: removeTimeout, and docker.StopDelay at most after
	// it, within the five seconds gradus waits when it stops. One stopped while `docker run` runs is
	// removed by its labels at once, while `docker run` is interrupted, and again once that has
	// returned — at its interrupt, or killed at docker.StopDelay —, so that one the daemon created
	// meanwhile goes too: three seconds and removeTimeout, within the five again, for a docker that
	// ignores its interrupt.
	removeTimeout = 1500 * time.Millisecond
)

// logLines is how many of the last lines of a container's log a crash keeps.
const logLines = 100

// ErrStopping is a start refused because gradus stops.
var ErrStopping = errors.New("gradus is stopping")

// ErrAnotherVersion is a start, or a command, refused because its kit, one of the learner's own, is no
// longer the version they confirmed: the caller takes the course's kit again.
var ErrAnotherVersion = errors.New("the files of the course's kit are no longer the ones the command was given for")

// VersionTries is how many times a caller takes the kit anew after ErrAnotherVersion before it says the
// error: each time is a confirmation of the learner's, or a file changed, in the moment of the start.
const VersionTries = 3

// ErrDeleted is a start, or a command, refused because the course is deleted (Remove).
var ErrDeleted = errors.New("the course is deleted")

// courseID is the shape of a course's id the names of containers are made of (package course).
var courseID = regexp.MustCompile(`^[0-9a-z-]+$`)

// Images are the images of the kits, a course's container run from that of its kit (DECISIONS.md,
// entry 41), and their states: *image.Builders is it.
type Images interface {
	// State is the state of the kit's image, Docker asked anew unless a build runs.
	State(ctx context.Context, kit kits.Kit) image.State
	// Image is the name and tag of the kit's image, empty if there is none on this system.
	Image(kit kits.Kit) string
}

// NoKit is the state of a course whose goal names no kit gradus may run: none, one this gradus does not
// have, or one of the learner's own that is not confirmed, cannot be read or is gone. It has no
// container, and its lessons no IDE (DECISIONS.md, entries 41 and 45).
const NoKit = "no-kit"

// Config is what a Manager is made of.
type Config struct {
	// Docker is the learner's docker program.
	Docker docker.CLI
	// UID and GID are the learner's, which the container runs as and the image is built for.
	UID, GID int
	// Images is the image the containers run.
	Images Images
	// Named is the kit of the id as it is now, by which a start that waited knows that its version of
	// a kit of the learner's own is still the one confirmed; with none, no such kit starts. It is not
	// asked of a kit of the binary, which has one version.
	Named func(id string) kits.Named
	// Take takes the course with the id for this gradus before anything of its container is touched, or
	// says why it may not: another gradus has it, and the container of its name is that gradus's
	// (tutor.Tutor.Take). With none, every course is this gradus's. It is asked outside the manager's lock.
	Take func(id string) error
	// Grace is how long a course's container stays once no page of the course is open; zero is
	// DefaultGrace.
	Grace time.Duration
	// Theme is the theme of the interface in use, which the IDE of a course takes (theme.go); nil
	// is the dark.
	Theme func() string
}

// Manager keeps the containers of the courses: one for each course, started on the word of the
// course's page, stopped once no page of the course has been open for its grace, and when gradus
// stops.
type Manager struct {
	cli      docker.CLI
	uid, gid int
	// pid is gradus's, which labels its containers.
	pid    int
	images Images
	named  func(id string) kits.Named
	takes  func(id string) error
	grace  time.Duration
	// theme is the theme of the interface in use, nil for the dark.
	theme func() string
	// ctx is gradus's: once it ends, every container is stopped.
	ctx context.Context
	// dial opens a connection to code-server in the container, a relay by docker exec; a variable of
	// the manager, so that a test can dial a server of its own.
	dial func(ctx context.Context, b *box) (net.Conn, error)
	// logf is gradus's log, where the manager says once that Docker holds no limit of swap.
	logf     func(format string, args ...any)
	swapSaid sync.Once
	// cleaned is closed once the containers a gradus before this one left are removed: no container
	// is started before.
	cleaned chan struct{}

	stopOnce sync.Once

	mu sync.Mutex
	// closed is set when gradus stops: nothing is started after it.
	closed  bool
	courses map[string]*course
	// deleted are the courses deleted while gradus runs (Remove): none of their containers starts
	// again. An id is never reused, and a deletion keeps one id.
	deleted map[string]struct{}
	// stuck are the courses whose last container Docker did not remove, by their ids, each with the id
	// of that container's kit: the deletion of the kit removes it (RemoveKit). A container is told by
	// the name it shares with every other of its course, so a course is here only until a removal by
	// that name ends well, or another container has taken it.
	stuck map[string]string
	// running counts the goroutines of the manager — a start, the wait for a container's end, a
	// removal, a relay —, which Wait waits for. Each is added under mu while closed is not set.
	running sync.WaitGroup
}

// course is what the manager keeps of a course.
type course struct {
	id string
	// pages is how many pages of the course are open: streams of its events.
	pages int
	// idle counts the grace timers armed, so that one replaced does nothing when it fires.
	idle int
	// box is the course's container — starting, running or crashed —, nil if it has none.
	box *box
	// leaving is the container last stopped, whose removal a new start waits for: the name is the
	// course's.
	leaving  *box
	watchers map[chan struct{}]struct{}
}

// box is one container of a course, from its start to its removal.
type box struct {
	name string
	// kit is the course's kit, whose image the container runs.
	kit   kits.Kit
	state image.State
	// created is set once `docker run` has returned: the container may be there from then on. named is set
	// when it said that it made one: the name is this container's until its removal.
	created, named bool
	// taken is set once the course is this gradus's (Config.Take): a container of the box's name is
	// another's until then, and is not removed. refused is set when it is not, or when the container of its
	// name is not one of this gradus's or of one before (unname): nothing is there to stop.
	taken, refused bool
	// stopping is set when the container is stopped on purpose: its end is no crash.
	stopping bool
	// ended is set when its end has begun: the container is removed by the one that set it.
	ended bool
	// outside is set when what ended it says nothing of the kit: Docker, or the machine (crashOutside).
	outside bool
	// ctx ends with the container: its start, its wait and its relays.
	ctx    context.Context
	cancel context.CancelFunc
	// transport is the HTTP client of the bridge, which keeps the relays it opened.
	transport *http.Transport
	// gone is closed once the container is removed, or its removal has failed: removeErr says which.
	gone      chan struct{}
	removeErr error
	// paintMu holds one write of the IDE's theme at a time; painted is the theme last written, "" for
	// the image's own (theme.go).
	paintMu sync.Mutex
	painted string
	// tools is what the container was found to have for a command's limit and mode (exec.go):
	// unknown until the first command asks.
	tools tools
}

// NewManager is the manager of the courses' containers for the uid and gid of cfg, which stops them
// all once ctx ends. It removes, in the background, the containers of its uid a gradus before it left
// — one killed, or one whose stop failed —; containers of another uid, or of a gradus that runs, it
// does not touch.
func NewManager(ctx context.Context, cfg Config) *Manager {
	grace := cfg.Grace
	if grace <= 0 {
		grace = DefaultGrace
	}
	m := &Manager{
		cli:     cfg.Docker,
		uid:     cfg.UID,
		pid:     os.Getpid(),
		gid:     cfg.GID,
		images:  cfg.Images,
		named:   cfg.Named,
		takes:   cfg.Take,
		grace:   grace,
		theme:   cfg.Theme,
		ctx:     ctx,
		cleaned: make(chan struct{}),
		logf:    log.Printf,
		courses: map[string]*course{},
		deleted: map[string]struct{}{},
		stuck:   map[string]string{},
	}
	m.dial = m.relay
	m.running.Add(1)
	go m.clean()
	context.AfterFunc(ctx, m.stopAll)
	return m
}

// clean removes the containers of the label and the uid that a gradus before this one left: those
// whose gradus, by the label of its pid, is no longer alive. A container of a gradus of the same
// uid that runs — another port, or the tests of cmd/gradus beside a gradus of the developer's — is
// left to it. A pid taken again by another process leaves its container to the next start. With no
// Docker, or no uid on this system, there is nothing to remove, and nothing will start; a daemon
// that does not answer in docker.Timeout is not waited for longer.
func (m *Manager) clean() {
	defer m.running.Done()
	defer close(m.cleaned)
	if m.uid < 0 {
		return
	}
	asked, cancel := context.WithTimeout(m.ctx, docker.Timeout)
	defer cancel()
	there, _ := m.listed(asked)
	var left []string
	for _, each := range there {
		if !each.living {
			left = append(left, each.id)
		}
	}
	if len(left) == 0 {
		return
	}
	removing, cancel := context.WithTimeout(m.ctx, docker.Timeout)
	defer cancel()
	_, _ = m.cli.Run(removing, append([]string{"rm", "--force", "--volumes"}, left...)...)
}

// unname removes the containers that bear the name of the course's with the id and are no running gradus's:
// clean looks for them once, at the start, and one may be killed while this one runs. It says whether there
// were any, whose name is to be asked for again, or else why the name stays: a container of another gradus,
// or one gradus does not know whose it is, is left alone. A container that has ended is nobody's, whatever
// the pid says: after a restart of the machine another process may have the pid of a gradus that is no more.
func (m *Manager) unname(ctx context.Context, id string) (left bool, whose string) {
	asked, cancel := context.WithTimeout(ctx, docker.Timeout)
	defer cancel()
	there, err := m.listed(asked, "--filter", "label="+CourseLabel+"="+id)
	if err != nil {
		return false, "a container has the name of this course's already, and Docker did not say whose it is, try again: " + err.Error()
	}
	if len(there) == 0 {
		return false, "a container gradus did not start has the name of this course's: remove it"
	}
	remove := []string{"rm", "--force", "--volumes"}
	for _, each := range there {
		if each.living && !each.over {
			return false, "the container of this course runs already, started by another gradus of this user: stop that one, or open the course there"
		}
		remove = append(remove, each.id)
	}
	// One that could not be removed has the name still, and the start says so.
	_ = m.docker(ctx, docker.Timeout, remove...)
	return true, ""
}

// listing is a container as Docker lists it: whether it is this gradus's, by the label of its pid, whether
// another gradus, by that label, is alive, and whether the container has ended.
type listing struct {
	id                string
	own, living, over bool
}

// listed are the containers of the label and the uid, and of the filters too.
func (m *Manager) listed(ctx context.Context, filters ...string) ([]listing, error) {
	out, err := m.cli.Run(ctx, slices.Concat([]string{"ps", "--all",
		"--filter", "label=" + Label, "--filter", "label=" + UIDLabel + "=" + strconv.Itoa(m.uid)}, filters,
		[]string{"--format", `{{.ID}} {{.State}} {{.Label "` + PIDLabel + `"}}`})...)
	if err != nil {
		return nil, err
	}
	var there []listing
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		each := listing{id: fields[0], over: fields[1] == "exited" || fields[1] == "dead"}
		if len(fields) > 2 {
			n, err := strconv.Atoi(fields[2])
			each.own = err == nil && n == m.pid
			each.living = err == nil && n > 0 && !each.own && alive(n)
		}
		there = append(there, each)
	}
	return there, nil
}

// course is what the manager keeps of the course with the id, made if it has none; mu is held.
func (m *Manager) course(id string) *course {
	c, ok := m.courses[id]
	if !ok {
		c = &course{id: id, watchers: map[chan struct{}]struct{}{}}
		m.courses[id] = c
	}
	return c
}

// Name is the name of the container of the course with the id, for the uid.
func Name(uid int, id string) string {
	return "gradus-course-" + strconv.Itoa(uid) + "-" + id
}

// State is the state of the container of the course, whose kit is kit: starting, running or
// crashed, no-limits or unsupported; or, with no container of that very version of the kit, the state of
// the kit's image, as package image says it — built, when a start would start one —; or NoKit, for a course of no kit, the
// zero kit, which has none.
func (m *Manager) State(ctx context.Context, id string, kit kits.Kit) image.State {
	m.mu.Lock()
	if c, ok := m.courses[id]; ok && c.box != nil && c.box.kit.Is(kit) {
		state := c.box.state
		m.mu.Unlock()
		return state
	}
	m.mu.Unlock()
	if kit.ID == "" {
		return image.State{State: NoKit}
	}
	return m.images.State(ctx, kit)
}

// Living is the state of the course's container that starts or runs from a version of the kit with the
// id, whichever, and that version; false if there is none. It is how a course is seen whose kit is of
// the learner's own and may no longer be run: the container was started from files the learner
// confirmed, and lives to its ordinary end (DECISIONS.md, entry 45).
func (m *Manager) Living(id, kit string) (image.State, kits.Kit, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.courses[id]
	if !ok || kit == "" || c.box == nil || c.box.kit.ID != kit || over(c.box.state.State) {
		return image.State{}, kits.Kit{}, false
	}
	return c.box.state, c.box.kit, true
}

// Start starts the container of the course with the id, whose kit is kit, from the kit's image, on
// its folder workspace, unless one of that kit starts or runs already, and gives the state it
// leaves: starting, or the state of the one there. One that crashed is started again; one of
// another kit, which a goal confirmed later replaced, or of another version of a kit of the learner's
// own, which their confirmation replaced, is stopped (retire): the boundary and the commands are of the
// version it was started from (DECISIONS.md, entry 45). A kit that is not kits.Kit.Usable starts and
// stops nothing, and its state is NoKit; one that is no longer the version confirmed, since the caller
// took it, neither, and the start is ErrAnotherVersion. With no image built — Docker
// missing or refusing, the image not built or building, no image on this system — nothing starts,
// and the state is the image's; with no kit, the zero kit, nothing starts either, and the state is
// NoKit. Once gradus stops, a start is ErrStopping.
func (m *Manager) Start(ctx context.Context, id string, kit kits.Kit, folder string) (image.State, error) {
	if !courseID.MatchString(id) {
		return image.State{}, fmt.Errorf("%q is not the id of a course", id)
	}
	if !kit.Usable() {
		return image.State{State: NoKit}, nil
	}
	if state, ok, err := m.current(id, kit); ok || err != nil {
		return state, err
	}
	if kit.ID == "" {
		return image.State{State: NoKit}, nil
	}
	// Docker is asked outside the lock: it may take its time.
	state := m.images.State(ctx, kit)
	if state.State != image.Built {
		m.reconsider(id)
		return state, nil
	}
	tag := m.images.Image(kit)
	workspacePath, err := filepath.Abs(folder)
	if err != nil {
		return image.State{}, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ending() {
		return image.State{}, ErrStopping
	}
	// The course may have been deleted while Docker was asked.
	if _, gone := m.deleted[id]; gone {
		return image.State{}, ErrDeleted
	}
	// So may another version of the kit have been confirmed.
	if m.replaced(kit) {
		return image.State{}, ErrAnotherVersion
	}
	c := m.course(id)
	// Another start may have begun while Docker was asked, or a goal named another kit.
	if c.box != nil && !c.box.kit.Is(kit) {
		m.retire(c)
	}
	if c.box != nil && !over(c.box.state.State) {
		return c.box.state, nil
	}
	previous := c.leaving
	if c.box != nil {
		previous = c.box
	}
	ctx, cancel := context.WithCancel(m.ctx)
	b := &box{
		name:   Name(m.uid, id),
		kit:    kit,
		state:  image.State{State: Starting, Image: tag, StartedAt: time.Now().UTC()},
		ctx:    ctx,
		cancel: cancel,
		gone:   make(chan struct{}),
	}
	b.transport = m.transport(b)
	c.box = b
	c.leaving = nil
	// A container started with no page open stops as one whose last page went.
	if c.pages == 0 {
		m.armIdle(c)
	}
	m.running.Add(1)
	go m.run(c, b, previous, tag, workspacePath)
	c.notify()
	return b.state, nil
}

// reconsider lets go of a container that did not start for what Docker was, once Docker asked anew has no
// image to start it from: the state of the course is then the image's, whose build the learner follows. One
// that crashed stays, with its log.
func (m *Manager) reconsider(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.courses[id]; ok && c.box != nil && c.box.ended && over(c.box.state.State) && c.box.state.State != Crashed {
		m.retire(c)
		m.forget(c)
	}
}

// current is the state of the course's container if it starts or runs, of the kit, and true; an
// error once gradus stops. A container of another kit, or of another version of it, is stopped
// (retire).
func (m *Manager) current(id string, kit kits.Kit) (image.State, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ending() {
		return image.State{}, false, ErrStopping
	}
	if _, gone := m.deleted[id]; gone {
		return image.State{}, false, ErrDeleted
	}
	c, ok := m.courses[id]
	if ok && c.box != nil && !c.box.kit.Is(kit) {
		if m.replaced(kit) {
			return image.State{}, false, ErrAnotherVersion
		}
		m.retire(c)
	}
	if ok && c.box != nil && !over(c.box.state.State) {
		return c.box.state, true, nil
	}
	return image.State{}, false, nil
}

// replaced says whether the kit, one of the learner's own, is no longer the version they confirmed:
// the caller took it before it asked Docker, or waited for the lock.
func (m *Manager) replaced(kit kits.Kit) bool {
	return kit.Own() && (m.named == nil || !m.named(kit.ID).Kit.Is(kit))
}

// Rekit says that the course's goal, confirmed, names the kit, by its id, "" for none (DECISIONS.md, entry 41, "Another kit
// stops the container"): a container of another kit's image is stopped at once — the next start, by
// the lesson's page or a command, is from kit's —, and the course's watchers are told, so that its
// page takes the state of the new kit's IDE at once. One of another version of the same kit is left to
// the next start, which stops it. It is said too when the course is taken for this gradus after another
// had it, whose learner may have confirmed a goal there: a start refused for that other is forgotten.
func (m *Manager) Rekit(id, kit string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.courses[id]
	if !ok {
		// Nothing is kept of it: no container, and no page that watches.
		return
	}
	if c.box != nil && (c.box.kit.ID != kit || c.box.refused) && !m.ending() {
		m.retire(c)
	}
	c.notify()
}

// Wake tells the watchers of every course that its state may be another: a kit of the learner's own was
// confirmed, which any of the courses may be of.
func (m *Manager) Wake() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.courses {
		c.notify()
	}
}

// retire takes the course's container from it and stops it in the background, as one whose grace
// has passed; mu is held, and gradus does not stop. One that crashed is removed already, and only
// its state goes.
func (m *Manager) retire(c *course) {
	b := c.box
	c.box = nil
	c.notify()
	if b.ended {
		return
	}
	c.leaving = b
	m.running.Add(1)
	go func() {
		defer m.running.Done()
		m.stop(c, b)
	}()
}

// ending says whether gradus stops: its context has ended, which stopAll, setting closed, follows in
// a goroutine of its own, and which comes before any end of a container it stops is told to the
// watchers; mu is held.
func (m *Manager) ending() bool {
	return m.closed || m.ctx.Err() != nil
}

// take takes the course of the box for this gradus, or ends the box with why it may not, once previous, the
// one before it, is gone, which who waits for the box waits for (Remove); a container of
// an example is always this gradus's.
func (m *Manager) take(c *course, b, previous *box) bool {
	var err error
	if m.takes != nil && !isExample(c.id) {
		err = m.takes(c.id)
	}
	if err != nil && previous != nil {
		<-previous.gone
		b.removeErr = previous.removeErr
	}
	if err != nil {
		m.refuse(c, b, "the container of this course did not start: "+err.Error())
		return false
	}
	m.mu.Lock()
	b.taken = true
	m.mu.Unlock()
	return true
}

// refuse ends the box, whose container never started since the course, or the name, is another's. It is no
// crash (crash): a container of this name is not this gradus's, so its log is not read, and it is not
// removed. It says nothing of the kit.
func (m *Manager) refuse(c *course, b *box, reason string) {
	m.mu.Lock()
	b.refused, b.outside = true, true
	state := image.State{State: Crashed, Image: b.state.Image, StartedAt: b.state.StartedAt, Error: reason}
	m.mu.Unlock()
	m.end(c, b, &state)
}

// run starts the container: once the course is this gradus's (take), and once the one before it of the course is removed, and those a gradus
// before left; Docker asked whether it is rootless and whether it holds the container's limits (limits);
// the folder of its workspace/ made, with that of the IDE's settings in it, so that Docker does not make them
// as root, and the volume of the cache, if the kit names one; then `docker run`, the wait for its end, and the wait
// for the kit's web interface, if it has one. A
// stop meanwhile ends the waits; a daemon that does not answer in its time is a crash, which a start
// starts again.
func (m *Manager) run(c *course, b *box, previous *box, tag, workspacePath string) {
	defer m.running.Done()
	if !m.take(c, b, previous) {
		return
	}
	var gone <-chan struct{}
	if previous != nil {
		gone = previous.gone
	}
	for _, before := range []<-chan struct{}{gone, m.cleaned} {
		if before == nil {
			continue
		}
		select {
		case <-before:
		case <-b.ctx.Done():
		}
	}
	err := b.ctx.Err()
	var memory int64
	if err == nil {
		memory, err = m.limits(b)
	}
	if err == nil {
		err = os.MkdirAll(workspacePath, 0o755)
	}
	if err == nil {
		err = makeSettingsFolder(b.kit, workspacePath)
	}
	if err == nil && b.kit.Container.Cache != "" && !isExample(c.id) {
		err = m.docker(b.ctx, docker.Timeout, "volume", "create", image.CacheVolume(m.uid, b.kit))
	}
	whose := "" // of the container that has the name, if it is not to be touched
	if err == nil {
		err = m.create(b, c.id, tag, workspacePath, memory)
		if nameTaken(err) {
			var left bool
			if left, whose = m.unname(b.ctx, c.id); left {
				err = m.create(b, c.id, tag, workspacePath, memory)
			}
		}
	}
	m.mu.Lock()
	b.created, b.named, b.refused = whose == "", err == nil, whose != ""
	if err == nil {
		delete(m.stuck, c.id) // Docker gives a name again only once its container is gone.
	}
	stopping := b.stopping
	m.mu.Unlock()
	unsuited := new(unsuitedError)
	switch failed := new(docker.Error); {
	case stopping:
		m.end(c, b, nil)
		return
	case errors.As(err, &unsuited):
		m.unsuited(c, b, unsuited)
		return
	case whose != "":
		// A gradus that stops ends it itself, as it does one that crashes then (crash).
		if b.ctx.Err() == nil {
			m.refuse(c, b, whose+"; "+err.Error())
		}
		return
	case nameTaken(err):
		m.crashOutside(c, b, "the container a gradus before left of this course was not removed, and has its name; "+err.Error())
		return
	case errors.As(err, &failed) && strings.Contains(failed.Stderr, "opening seccomp profile"):
		// These are the words of the docker program, which reads the profile from gradus's file, not of
		// its daemon, which may refuse the profile itself.
		m.unseen(c, b, failed)
		return
	case errors.As(err, &failed) && strings.Contains(failed.Stderr, "/dev/net/tun"):
		m.crashOutside(c, b, "this kit's container makes TUN devices, and the machine of Docker has no /dev/net/tun: load the kernel's module tun there, `modprobe tun`; "+err.Error())
		return
	case errors.As(err, &failed) && ofImage(failed.Stderr):
		m.crash(c, b, nil, "the container did not start: "+err.Error())
		return
	case err != nil:
		m.crashOutside(c, b, "the container did not start: "+err.Error())
		return
	}
	m.running.Add(1)
	go m.wait(c, b)
	m.ready(c, b)
}

// nameTaken says whether `docker run` failed since a container of the course's name is there.
func nameTaken(err error) bool {
	failed := new(docker.Error)
	return errors.As(err, &failed) && strings.Contains(failed.Stderr, "is already in use")
}

// create runs `docker run` of the course's container, its arguments runArgs; for a kit that widens
// its boundary by namespaces, aslr or perf, with gradus's profile of seccomp written into a file of
// its own for it and removed once docker has returned (writeProfile).
func (m *Manager) create(b *box, id, tag, workspacePath string, memory int64) error {
	var profile string
	if seccompProfiled(b.kit.Container) {
		written, remove, err := writeProfile(b.kit.Container)
		if err != nil {
			return err
		}
		defer remove()
		profile = written
	}
	return m.docker(b.ctx, runTimeout, m.runArgs(b.name, id, b.kit, tag, workspacePath, memory, profile)...)
}

// docker runs docker in ctx for at most limit, and says so when the daemon has not answered in it.
func (m *Manager) docker(ctx context.Context, limit time.Duration, args ...string) error {
	asked, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	_, err := m.cli.Run(asked, args...)
	if err != nil && ctx.Err() == nil && errors.Is(asked.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("the daemon did not answer docker %s %s in %v", args[0], args[1], limit)
	}
	return err
}

// pidsLimit is how many processes, threads counted, a course's container may have (DECISIONS.md,
// entry 44): seven times the most a kit's example was measured to take, and a fork bomb stays
// inside it.
const pidsLimit = 4096

// memoryLimit is the memory a course's container may take of the total Docker has (entry 44):
// three quarters, the rest left to the learner's desktop, browser and gradus; rounded down to a
// mebibyte, so that the kernel, which rounds it to a page, keeps it as it is. It is each container's:
// two courses whose lessons are open at once may take, together, more than the machine has.
func memoryLimit(total int64) int64 {
	const mebibyte = 1 << 20
	return total / 4 * 3 / mebibyte * mebibyte
}

// runArgs are the arguments of `docker run` of the course's container (entries 35, 41 and 44):
// detached, its standard input open, so that a start that reads it, as a shell alone, lasts;
// named and labelled; with Docker's own init as its first process, which reaps the processes a
// shell of the terminal or a command killed by its time leaves behind, as code-server, a program of
// Node, does not; never pulled — the image is gradus's own build, which no registry has —; no
// network; the learner's uid and gid; no capability; no new privileges; a read-only root; at most
// pidsLimit processes, and memory bytes of memory with no swap, the memory and the swap being one
// limit; /tmp on a tmpfs with exec, where `go test` runs its binaries, and each path the kit names
// on a tmpfs the uid's alone, within the limit of memory; the course's workspace/ mounted, and over
// it, for a kit of code-server, an empty folder in place of the settings it reads there (settings.go), and the
// volume of the cache where the kit names its path — of an example, a volume with no name. What the kit widens its boundary by, and nothing
// else, is added (entry 44): namespaces, aslr and perf, the profile of seccomp of gradus's at the
// path profile in place of Docker's default, with the rules of each; tun, the device /dev/net/tun. The
// start is the image's own. Nothing of gradus's environment is passed: docker run gives the
// container the image's, and one variable beside, of a word of gradus's own (namelessProxy).
func (m *Manager) runArgs(name, id string, kit kits.Kit, tag, workspacePath string, memory int64, profile string) []string {
	uid, gid := strconv.Itoa(m.uid), strconv.Itoa(m.gid)
	theirs := ",uid=" + uid + ",gid=" + gid + ",mode=0700"
	args := []string{
		"run", "--detach", "--interactive", "--pull", "never", "--name", name,
		"--label", Label, "--label", UIDLabel + "=" + uid, "--label", PIDLabel + "=" + strconv.Itoa(m.pid),
		"--label", CourseLabel + "=" + id,
		"--init",
		"--network", "none",
		"--user", uid + ":" + gid,
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--read-only",
		"--pids-limit", strconv.Itoa(pidsLimit),
		"--memory", strconv.FormatInt(memory, 10),
		"--memory-swap", strconv.FormatInt(memory, 10),
		"--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=1g,mode=1777",
	}
	if seccompProfiled(kit.Container) {
		args = append(args, "--security-opt", "seccomp="+profile)
	}
	if kit.Container.Widens(kits.TUN) {
		args = append(args, "--device", "/dev/net/tun")
	}
	for _, path := range kit.Container.Tmpfs {
		args = append(args, "--tmpfs", path+":rw,nosuid,nodev,size="+tmpfsSize+theirs)
	}
	args = append(args, "--mount", mount("bind", workspacePath, workspace))
	args = append(args, coverSettings(kit)...)
	args = append(args, namelessProxy(kit)...)
	if kit.Container.Cache != "" {
		volume := image.CacheVolume(m.uid, kit)
		if isExample(id) {
			volume = ""
		}
		args = append(args, "--mount", mount("volume", volume, kit.Container.Cache))
	}
	return append(args, tag)
}

// mount is the value of --mount, which docker reads as a line of CSV: a path with a comma or a
// quote in it is quoted, as CSV quotes it. With no source it is of a volume with no name.
func mount(kind, source, target string) string {
	var line bytes.Buffer
	w := csv.NewWriter(&line)
	fields := []string{"type=" + kind, "source=" + source, "target=" + target}
	if source == "" {
		fields = slices.Delete(fields, 1, 2)
	}
	_ = w.Write(fields)
	w.Flush()
	return strings.TrimSuffix(line.String(), "\n")
}

// wait waits for the container to end. One that ends while it is not stopped on purpose has crashed:
// its exit code and the tail of its log are kept, and it is removed.
func (m *Manager) wait(c *course, b *box) {
	defer m.running.Done()
	out, err := m.cli.Run(b.ctx, "wait", b.name)
	if b.ctx.Err() != nil {
		return
	}
	if err != nil {
		m.crashOutside(c, b, "Docker did not say how the container ended: "+err.Error())
		return
	}
	code, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		m.crashOutside(c, b, "Docker said the container ended with "+strconv.Quote(strings.TrimSpace(string(out))))
		return
	}
	m.crash(c, b, &code, "the container's start ended with "+strconv.Itoa(code))
}

// ready waits until the kit's web interface answers through the bridge, and then the container
// runs, its IDE in the theme of the interface if it is code-server (theme.go): written before the
// page is told, and again after, should the theme have changed between the write and the change of
// the state, which Repaint, taking only a container that runs, would miss. One that has not answered
// in readyTimeout has crashed. A kit with no web interface runs once its container is started: one
// whose start ends has crashed, as wait finds.
func (m *Manager) ready(c *course, b *box) {
	client := &http.Client{
		Transport: b.transport,
		Timeout:   5 * time.Second,
		// An answer that sends elsewhere is an answer.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	deadline := time.Now().Add(readyTimeout)
	for {
		if !b.kit.Container.Web() || answers(b.ctx, client, b.kit.Container.CodeServer != nil) {
			m.paint(b)
			m.mu.Lock()
			if b.state.State == Starting && !b.ended {
				b.state.State = Running
				c.notify()
			}
			m.mu.Unlock()
			m.paint(b)
			return
		}
		if time.Now().After(deadline) {
			m.crash(c, b, nil, fmt.Sprintf("the kit's web interface did not answer in %v", readyTimeout))
			return
		}
		select {
		case <-time.After(readyPoll):
		case <-b.ctx.Done():
			return
		}
	}
}

// answers says whether the kit's web interface answers through the client: code-server its
// /healthz, with 200; another its root, with any answer but an error of the server's.
func answers(ctx context.Context, client *http.Client, codeServer bool) bool {
	path := "/"
	if codeServer {
		path = "/healthz"
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost"+path, nil)
	if err != nil {
		return false
	}
	response, err := client.Do(request)
	if err != nil {
		return false
	}
	_ = response.Body.Close()
	if codeServer {
		return response.StatusCode == http.StatusOK
	}
	return response.StatusCode < http.StatusInternalServerError
}

// crash ends the container as crashed, with its exit code, if it has one, and what failed: the tail
// of its log is read before it is removed. A container stopped on purpose has not crashed, and its
// stop ends it: one whose context has ended is, by its stop or by gradus's, which cancels it before
// stopAll marks it — what failed then is the cancel.
func (m *Manager) crash(c *course, b *box, exitCode *int, reason string) {
	m.mu.Lock()
	stopping := b.stopping || b.ended || b.ctx.Err() != nil
	// Another crash may end it meanwhile, and write its state: what is kept of it is read here.
	tag, startedAt := b.state.Image, b.state.StartedAt
	ran := b.state.State == Running && b.kit.Container.Web()
	m.mu.Unlock()
	if stopping {
		return
	}
	state := image.State{
		State:     Crashed,
		Image:     tag,
		StartedAt: startedAt,
		Output:    m.logs(b),
		ExitCode:  exitCode,
		Error:     reason,
		Ran:       ran,
	}
	m.end(c, b, &state)
}

// crashOutside is crash of a container whose image is not at fault, so far as gradus knows.
func (m *Manager) crashOutside(c *course, b *box, reason string) {
	m.mu.Lock()
	b.outside = true
	m.mu.Unlock()
	m.crash(c, b, nil, reason)
}

// unsuited ends the container, never started, as one gradus starts none of on this Docker. One stopped on
// purpose meanwhile keeps its state (end).
func (m *Manager) unsuited(c *course, b *box, found *unsuitedError) {
	state := found.state
	m.mu.Lock()
	b.created = false // Docker was not asked to run it, so nothing is to be removed.
	state.Image, state.StartedAt = b.state.Image, b.state.StartedAt
	m.mu.Unlock()
	m.end(c, b, &state)
}

// unseen ends the container, never started, as one whose profile of seccomp the docker program did not see:
// a crash that says nothing of the kit, with its cause, by which the screen says in the learner's language
// what to do, and docker's own words apart from gradus's.
func (m *Manager) unseen(c *course, b *box, failed *docker.Error) {
	m.mu.Lock()
	b.outside = true
	state := image.State{State: Crashed, Image: b.state.Image, StartedAt: b.state.StartedAt, Cause: CauseProfile}
	m.mu.Unlock()
	state.Error = "the docker program could not read gradus's profile of seccomp, which this kit's container starts with, from the folder of temporary files — a docker confined from it, as Docker's snap on Ubuntu is, does not see it: stop gradus and start it with TMPDIR naming a folder in the home folder that is not hidden, or install Docker from Docker's own packages; " + failed.Error()
	for line := range strings.Lines(failed.Stderr) {
		if line = strings.TrimSpace(line); line != "" {
			state.Output = append(state.Output, line)
		}
	}
	m.end(c, b, &state)
}

// ofImage says whether what docker run said is a fault of the image: it has no command, or the runtime
// could not start it, unless for want of what the machine gives.
func ofImage(said string) bool {
	return strings.Contains(said, "no command specified") ||
		strings.Contains(said, "OCI runtime") && !strings.Contains(said, "no space left on device") && !strings.Contains(said, "cgroup")
}

// logs is the tail of the container's log, stdout and stderr together, oldest first; nil if Docker
// does not give it in docker.Timeout.
func (m *Manager) logs(b *box) []string {
	asked, cancel := context.WithTimeout(b.ctx, docker.Timeout)
	defer cancel()
	cmd, err := m.cli.Command(asked, nil, "logs", "--tail", strconv.Itoa(logLines), b.name)
	if err != nil {
		return nil
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil
	}
	var lines []string
	for line := range strings.SplitSeq(strings.TrimRight(string(out), "\n"), "\n") {
		if line = strings.TrimRight(line, "\r"); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// end ends the container once — the first who calls it removes it —: its relays and its wait are
// ended, the container removed, and the state, if crashed is given, the crash. A container stopped on
// purpose is left by its course already.
func (m *Manager) end(c *course, b *box, crashed *image.State) {
	m.mu.Lock()
	if b.ended {
		m.mu.Unlock()
		return
	}
	b.ended = true
	if crashed != nil && !b.stopping {
		b.state = *crashed
	}
	created, named := b.created, b.named
	m.mu.Unlock()
	b.cancel()
	// Written before gone is closed, and read once it is (Remove).
	switch {
	case created && named:
		b.removeErr = m.remove(b.name)
	case created:
		b.removeErr = m.removeOwn(c.id)
	}
	b.transport.CloseIdleConnections()
	m.mu.Lock()
	switch {
	case !created: // What is stuck is another's, if anything.
	case b.removeErr != nil:
		m.stuck[c.id] = b.kit.ID
	default:
		delete(m.stuck, c.id)
	}
	if c.leaving == b {
		c.leaving = nil
	}
	c.notify()
	m.forget(c)
	// Said once the course has let it go, under one lock: who waited and asks again finds a container that
	// Docker did not remove among those stuck, to be tried again, not as one that leaves still.
	close(b.gone)
	m.mu.Unlock()
}

// remove removes the container by force — code-server keeps nothing to save: the lesson's code is
// in workspace/, written by the editor as it goes —, in removeTimeout, gradus's context ended by
// then perhaps. The volumes with no name go with it, one for each VOLUME of the image's Dockerfile,
// which would else stay for ever; the volume of the cache, which has one, stays (DECISIONS.md, entry
// 45). It says why the container may still be there: a container that is not there is removed.
func (m *Manager) remove(name string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(m.ctx), removeTimeout)
	defer cancel()
	return m.removeIn(ctx, name)
}

// removeOwn removes, in the time of remove, the containers of the course with the id that this gradus made,
// by its labels, not by their name: where `docker run` did not say that it made one, the name may be of a
// container of another gradus, or of one gradus did not start, which stays (unname).
func (m *Manager) removeOwn(id string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(m.ctx), removeTimeout)
	defer cancel()
	there, err := m.listed(ctx, "--filter", "label="+CourseLabel+"="+id)
	for _, each := range there {
		if each.own {
			err = errors.Join(err, m.removeIn(ctx, each.id))
		}
	}
	return err
}

// removeIn removes the container of the name, or of Docker's id, in ctx.
func (m *Manager) removeIn(ctx context.Context, name string) error {
	_, err := m.cli.Run(ctx, "rm", "--force", "--volumes", name)
	if failed := new(docker.Error); errors.As(err, &failed) && strings.Contains(failed.Stderr, "No such container") {
		return nil
	}
	return err
}

// stop stops the course's container on purpose, whatever its state. One whose `docker run` has
// returned is removed now. One whose `docker run` runs is removed by its labels now, while that is
// interrupted — the daemon may have created it already, and docker may take docker.StopDelay to
// end —, and again by the one that started it once it has returned, for one created meanwhile.
func (m *Manager) stop(c *course, b *box) {
	m.mu.Lock()
	b.stopping = true
	created, taken, refused := b.created, b.taken, b.refused
	m.mu.Unlock()
	b.cancel()
	if created || refused {
		m.end(c, b, nil)
		return
	}
	if taken {
		_ = m.removeOwn(c.id)
	}
}

// Remove removes the container of the course with the id, which is being deleted (DECISIONS.md,
// entry 37): now, whatever page of the course is open or command runs in it, and it waits until the
// container is removed — and the one a stop left before it, if any —, or until ctx ends. No
// container of the course starts after it: a start, or a command, is ErrDeleted. A removal that
// failed, or was not waited for to its end, says so, and the course may start a container again:
// it is not deleted. Asked again, it removes the container Docker did not remove then. A course with no
// container asks Docker nothing.
func (m *Manager) Remove(ctx context.Context, id string) error {
	m.mu.Lock()
	m.deleted[id] = struct{}{}
	c := m.course(id)
	var left []*box
	if c.leaving != nil {
		left = append(left, c.leaving)
	}
	b := c.box
	crashed := b != nil && b.ended
	if b != nil {
		left = append(left, b)
		c.box = nil
		// One that crashed is removed already, or is being removed by the one that ended it.
		if !crashed {
			c.leaving = b
			// The stop runs on its own, so that ctx bounds the wait for it. Once gradus stops, Wait
			// waits for its own stop of every container, not for this one.
			counted := !m.closed
			if counted {
				m.running.Add(1)
			}
			go func() {
				if counted {
					defer m.running.Done()
				}
				m.stop(c, b)
			}()
		}
	}
	c.notify()
	m.forget(c)
	m.mu.Unlock()
	for _, each := range left {
		err := gone(ctx, each)
		// What Docker did not remove of one that crashed is among the stuck, and is tried again.
		if err != nil && (each != b || !crashed || ctx.Err() != nil) {
			return m.notRemoved(id, err)
		}
	}
	// One Docker did not remove before, which none of these has taken the place of.
	for {
		stuck, err := m.stuckIn(id)
		if err == nil && stuck != nil {
			err = gone(ctx, stuck)
		}
		if err != nil {
			return m.notRemoved(id, err)
		}
		if stuck == nil {
			return nil
		}
	}
}

// gone waits until the container is removed, or until ctx ends, and gives why it may be there still.
func gone(ctx context.Context, b *box) error {
	select {
	case <-b.gone:
		return b.removeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

// notRemoved gives the course of a deletion that failed with err back: it may start a container again.
func (m *Manager) notRemoved(id string, err error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.deleted, id)
	return fmt.Errorf("the container of the course was not removed: %w", err)
}

// stuckIn is the container of the course being deleted that Docker did not remove before, being removed
// now; nil if there is none. Once gradus stops, no removal is begun, and one that stays is ErrStopping.
func (m *Manager) stuckIn(id string) (*box, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kit, stuck := m.stuck[id]
	if !stuck {
		return nil, nil
	}
	c := m.course(id)
	if c.leaving != nil {
		return c.leaving, nil
	}
	if m.ending() {
		m.forget(c)
		return nil, ErrStopping
	}
	return m.unstick(c, kit), nil
}

// Hold says that a page of the course is open, or a command of the model runs in its container
// (Exec), and gives what says it has gone: the course's container stays while one is, and stops
// once none has been for the grace.
func (m *Manager) Hold(id string) (release func()) {
	m.mu.Lock()
	c := m.course(id)
	c.pages++
	c.idle++ // a grace timer armed before fires to no effect
	m.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			if c.pages--; c.pages == 0 && c.box != nil {
				m.armIdle(c)
			}
			m.forget(c)
		})
	}
}

// armIdle arms the grace of the course's container: once it has passed with no page open, the
// container is stopped; mu is held.
func (m *Manager) armIdle(c *course) {
	c.idle++
	armed := c.idle
	time.AfterFunc(m.grace, func() {
		m.mu.Lock()
		if m.closed || c.idle != armed || c.pages > 0 || c.box == nil {
			m.mu.Unlock()
			return
		}
		b := c.box
		c.box = nil
		if b.ended {
			// One that crashed is removed already: only its state goes.
			c.notify()
			m.forget(c)
			m.mu.Unlock()
			return
		}
		c.leaving = b
		m.running.Add(1)
		c.notify()
		m.mu.Unlock()
		defer m.running.Done()
		m.stop(c, b)
	})
}

// forget lets the course go once nothing of it is kept — no page open, no container, none leaving,
// no watcher —, so that the courses opened once take no memory; mu is held. What is kept of it is
// made again when it is asked for.
func (m *Manager) forget(c *course) {
	if c.pages == 0 && c.box == nil && c.leaving == nil && len(c.watchers) == 0 && m.courses[c.id] == c {
		delete(m.courses, c.id)
	}
}

// Watch gives a channel that has a value when the state of the course's container changes, or,
// while it has none, that of the image, and a function that stops it.
func (m *Manager) Watch(id string) (<-chan struct{}, func()) {
	changed := make(chan struct{}, 1)
	m.mu.Lock()
	c := m.course(id)
	c.watchers[changed] = struct{}{}
	m.mu.Unlock()
	return changed, func() {
		m.mu.Lock()
		delete(c.watchers, changed)
		m.forget(c)
		m.mu.Unlock()
	}
}

// notify tells the course's watchers that its state changed; mu is held.
func (c *course) notify() {
	for changed := range c.watchers {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
}

// Transport is the HTTP transport of the bridge to the kit's web interface in the course's
// container, while it starts or runs; nil otherwise, and for a kit with no web interface.
func (m *Manager) Transport(id string) http.RoundTripper {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.courses[id]
	if !ok || c.box == nil || c.box.ended || c.box.stopping || !c.box.kit.Container.Web() {
		return nil
	}
	return c.box.transport
}

// stopAll stops every container, once gradus stops, and waits for their removal. Nothing starts
// after it.
func (m *Manager) stopAll() {
	m.stopOnce.Do(func() {
		m.mu.Lock()
		m.closed = true
		type stopped struct {
			c *course
			b *box
		}
		var all []stopped
		for _, c := range m.courses {
			if c.box != nil {
				all = append(all, stopped{c, c.box})
			}
		}
		m.mu.Unlock()
		var wg sync.WaitGroup
		for _, s := range all {
			wg.Go(func() { m.stop(s.c, s.b) })
		}
		wg.Wait()
	})
}

// Wait stops the containers, if gradus has not yet, and waits for their removal and for every
// goroutine of the manager, until ctx ends.
func (m *Manager) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		m.stopAll()
		m.running.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return errors.New("the containers of the courses did not stop: " + ctx.Err().Error())
	}
}
