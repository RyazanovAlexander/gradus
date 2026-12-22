package image

import (
	"context"
	"errors"

	"github.com/RyazanovAlexander/gradus/kits"
)

// Builders are the builders of the images of the kits, one for each (DECISIONS.md, entry 41): the
// lesson's page asks for the image of its course's kit, the page of a kit for its own.
type Builders struct {
	byKit map[string]*Builder
}

// NewBuilders are the builders of the images of the kits ks for the uid and gid of cfg, whose kit
// each takes from ks, and whose builds end when ctx does.
func NewBuilders(ctx context.Context, cfg Config, ks []kits.Kit) *Builders {
	bs := &Builders{byKit: map[string]*Builder{}}
	for _, kit := range ks {
		each := cfg
		each.Kit = kit
		bs.byKit[kit.ID] = NewBuilder(ctx, each)
	}
	return bs
}

// Of is the builder of the image of the kit with the id, nil if there is no such kit.
func (bs *Builders) Of(kit string) *Builder {
	return bs.byKit[kit]
}

// noKit is the state of the image of a kit there is none of.
func noKit(kit string) State {
	return State{State: Failed, Error: "gradus has no kit " + kit}
}

// State is the state of the image of the kit, as its builder says it.
func (bs *Builders) State(ctx context.Context, kit string) State {
	b := bs.Of(kit)
	if b == nil {
		return noKit(kit)
	}
	return b.State(ctx)
}

// Build starts the build of the image of the kit, as its builder does.
func (bs *Builders) Build(ctx context.Context, kit string) State {
	b := bs.Of(kit)
	if b == nil {
		return noKit(kit)
	}
	return b.Build(ctx)
}

// Image is the name and tag of the image of the kit, empty if there is none.
func (bs *Builders) Image(kit string) string {
	b := bs.Of(kit)
	if b == nil {
		return ""
	}
	return b.Image()
}

// Watch gives a channel that has a value whenever the state of the build of the kit's image
// changes, at most one waiting, and a function that stops it: a page of a course, or of a kit, is
// told of its own kit's build alone, not woken by another's (DECISIONS.md, entry 41). A kit there is
// none of never changes.
func (bs *Builders) Watch(kit string) (<-chan struct{}, func()) {
	b := bs.Of(kit)
	if b == nil {
		return make(chan struct{}), func() {}
	}
	return b.Watch()
}

// Wait waits for the builds under way, which end when gradus stops, until ctx ends.
func (bs *Builders) Wait(ctx context.Context) error {
	var errs []error
	for _, b := range bs.byKit {
		errs = append(errs, b.Wait(ctx))
	}
	return errors.Join(errs...)
}
