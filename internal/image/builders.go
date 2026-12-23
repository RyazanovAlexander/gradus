package image

import (
	"context"
	"errors"
	"log"
	"sync"

	"github.com/RyazanovAlexander/gradus/kits"
)

// Builders are the builders of the images of the kits, one for each version of a kit (DECISIONS.md,
// entries 41 and 45): the lesson's page asks for the image of its course's kit, the page of a kit for
// its own. A builder is made when the image of its kit is first asked for, and holds the kit it was
// made of: a kit of the learner's own changed on the disk meanwhile is another version, of another
// builder.
type Builders struct {
	ctx context.Context
	cfg Config
	// logf is gradus's log, where they say what they removed of a kit deleted.
	logf func(format string, args ...any)

	mu    sync.Mutex
	byKit map[string]*kitBuilders
	ready func(kit kits.Kit, anew bool) func()

	// tidying holds one tidy at a time, and told are the lost kits it has told of, as inDocker names them.
	tidying sync.Mutex
	told    map[string]bool
}

// kitBuilders are the builders of the versions of one kit, by the hash of what the image is built from.
type kitBuilders struct {
	shared    *shared
	byVersion map[string]*versionBuilder
}

// versionBuilder is the builder of a version, and how many requests to build are in it now.
type versionBuilder struct {
	*Builder
	requests int
}

// NewBuilders are the builders of the images of the kits for the uid and gid of cfg, whose kit is that
// of each request, and whose builds end when ctx does.
func NewBuilders(ctx context.Context, cfg Config) *Builders {
	return &Builders{ctx: ctx, cfg: cfg, logf: log.Printf, byKit: map[string]*kitBuilders{}, told: map[string]bool{}}
}

// Ready has ready called each time the image of a kit is there after a build was asked for: anew, built
// now, before anybody is told that it is, and the function it gives once they are, before the images of
// other versions are removed; or found there, and that function at once. The kit is one of the image,
// which may be of several versions. It is set before the first build is asked for.
func (bs *Builders) Ready(ready func(kit kits.Kit, anew bool) func()) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	bs.ready = ready
}

// Wake tells those who watch the kit with the id (Watch) that what is said of its image may be another.
func (bs *Builders) Wake(kit string) {
	bs.mu.Lock()
	shared := bs.each(kit).shared
	bs.mu.Unlock()
	shared.notify()
}

// Of is the builder of the image of the kit as it is given, which is then the kit's current version:
// whoever asks has the kit as it is now, one put back to an earlier version too. A kit of the learner's
// own that is not confirmed is no version of it: its builder builds nothing (Builder.prepare), and is
// kept for nobody.
func (bs *Builders) Of(kit kits.Kit) *Builder {
	if !kit.Usable() {
		cfg := bs.cfg
		cfg.Kit = kit
		return NewBuilder(bs.ctx, cfg)
	}
	bs.mu.Lock()
	defer bs.mu.Unlock()
	return bs.of(kit).Builder
}

// of is Of; mu is held. A new version's builder takes the place of those of the earlier ones, but one
// that builds or is asked to.
func (bs *Builders) of(kit kits.Kit) *versionBuilder {
	each := bs.each(kit.ID)
	version := Hash(kit)
	if b, found := each.byVersion[version]; found {
		each.shared.ask(b.Builder)
		return b
	}
	for earlier, b := range each.byVersion {
		if b.requests == 0 && !b.busy() {
			delete(each.byVersion, earlier)
		}
	}
	cfg := bs.cfg
	cfg.Kit = kit
	b := &versionBuilder{Builder: newVersionBuilder(bs.ctx, cfg, each.shared)}
	b.ready = bs.ready
	b.tidy = bs.tidy
	each.byVersion[version] = b
	each.shared.ask(b.Builder)
	return b
}

// each are the builders of the kit with the id; mu is held.
func (bs *Builders) each(kit string) *kitBuilders {
	each, found := bs.byKit[kit]
	if !found {
		each = &kitBuilders{shared: newShared(), byVersion: map[string]*versionBuilder{}}
		bs.byKit[kit] = each
	}
	return each
}

// State is the state of the image of the kit, as its builder says it.
func (bs *Builders) State(ctx context.Context, kit kits.Kit) State {
	return bs.Of(kit).State(ctx)
}

// Failure is the build of the image of the kit that failed, if the last one ended so by the kit's own
// fault, as far as gradus knows: docker build ran, and exited with a code but 0; what kept it from
// running, or its image from Docker, is no fault of the kit. It is what State gives, but Docker is not
// asked, and the version is not taken for the kit's current one.
func (bs *Builders) Failure(kit kits.Kit) (State, bool) {
	b := bs.found(kit)
	if b == nil {
		return State{}, false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.last == nil || b.last.running || b.last.exitCode == nil || *b.last.exitCode == 0 {
		return State{}, false
	}
	return b.last.state(b.tag, b.kit.Image.Marks), true
}

// Building says whether an image of the kit with the id is being built, whatever its version.
func (bs *Builders) Building(id string) bool {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	each, asked := bs.byKit[id]
	if !asked {
		return false
	}
	for _, b := range each.byVersion {
		if _, running := b.running(); running {
			return true
		}
	}
	return false
}

// found is the builder of the version of the kit, if one was asked for.
func (bs *Builders) found(kit kits.Kit) *Builder {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	if each, asked := bs.byKit[kit.ID]; asked && kit.Usable() {
		if b, asked := each.byVersion[Hash(kit)]; asked {
			return b.Builder
		}
	}
	return nil
}

// Holds says whether Docker holds the image of the kit, which is not taken for the kit's current
// version; false too when Docker does not say.
func (bs *Builders) Holds(ctx context.Context, kit kits.Kit) bool {
	tag, err := Tag(bs.cfg.UID, bs.cfg.GID, kit, Hash(kit))
	if err != nil || !kit.Usable() {
		return false
	}
	exists, err := bs.cfg.Docker.ImageExists(ctx, tag)
	return err == nil && exists
}

// Build starts the build of the image of the kit, as its builder does. An image there already is as one
// built: Config.Built is told of it.
func (bs *Builders) Build(ctx context.Context, kit kits.Kit) State {
	if !kit.Usable() {
		return bs.Of(kit).Build(ctx)
	}
	bs.mu.Lock()
	b := bs.of(kit)
	b.requests++
	ready := bs.ready
	bs.mu.Unlock()
	defer func() {
		bs.mu.Lock()
		b.requests--
		bs.mu.Unlock()
	}()
	state := b.Build(ctx)
	if state.State == Built {
		bs.cfg.built(kit)
		if ready != nil {
			ready(kit, false)()
		}
	}
	return state
}

// Image is the name and tag of the image of the kit, empty if there is none on this system.
func (bs *Builders) Image(kit kits.Kit) string {
	return bs.Of(kit).Image()
}

// Watch gives a channel that has a value whenever the state of a build of the image of the kit with
// the id changes, whatever its version, at most one waiting, and a function that stops it: a page of
// a course, or of a kit, is told of its own kit's builds alone, not woken by another's (DECISIONS.md,
// entry 41).
func (bs *Builders) Watch(kit string) (<-chan struct{}, func()) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	return bs.each(kit).shared.watch()
}

// Wait waits for the builds under way, which end when gradus stops, until ctx ends.
func (bs *Builders) Wait(ctx context.Context) error {
	bs.mu.Lock()
	var all []*Builder
	for _, each := range bs.byKit {
		for _, b := range each.byVersion {
			all = append(all, b.Builder)
		}
	}
	bs.mu.Unlock()
	var errs []error
	for _, b := range all {
		errs = append(errs, b.Wait(ctx))
	}
	return errors.Join(errs...)
}
