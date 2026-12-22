package image

import (
	"context"
	"errors"
	"fmt"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/kits"
)

// Left is what of a kit of the learner's own deleted stays in Docker, as far as gradus knows, by the
// names a learner may remove it by: the images, or, where Docker did not say which there are, the shape
// of their names, ending with `*`; the volume of the cache; and why, in English. In JSON it is what the
// deletion of a kit answers.
type Left struct {
	Images []string `json:"images"`
	Volume string   `json:"volume,omitempty"`
	Error  string   `json:"error"`
	// Silent says that Docker did not tell what it holds, and nothing may be left; else it refused.
	Silent bool `json:"silent"`
}

// Stop ends the builds of the image of the kit with the id, one of the learner's own that was deleted,
// whatever their versions, and forgets what they ended with. It waits until they have ended, for no longer
// than ctx.
func (bs *Builders) Stop(ctx context.Context, id string) error {
	bs.mu.Lock()
	each := bs.each(id)
	stopped := each.byVersion
	each.byVersion = map[string]*versionBuilder{}
	// What a build that ended removes of earlier versions is the deletion's to remove.
	each.shared.ask(&Builder{})
	bs.mu.Unlock()
	for _, b := range stopped {
		b.mu.Lock()
		if b.last != nil {
			b.last.stop()
		}
		b.mu.Unlock()
	}
	var errs []error
	for _, b := range stopped {
		errs = append(errs, b.Wait(ctx))
	}
	return errors.Join(errs...)
}

// Remove removes what Docker holds of the kit, one of the learner's own that was deleted, for the
// learner's uid: the images of all its versions, by their tags, never forced, and the volume of its cache.
// Before each it asks whether the kit is still the one deleted, and removes nothing more once it is not:
// what is there then is of the kit put in its place. It gives what stays, nil for nothing, and says in the
// log what it removed and what it did not.
func (bs *Builders) Remove(ctx context.Context, kit kits.Kit, still func() bool) *Left {
	if bs.cfg.UID <= 0 || inDocker(kit) == "" {
		return nil // Nothing is built for it.
	}
	volume := CacheVolume(bs.cfg.UID, kit)
	unknown := func(why string) *Left {
		shape := fmt.Sprintf("%s:%d-%d-%s-*", Repository, bs.cfg.UID, bs.cfg.GID, inDocker(kit))
		return &Left{Images: []string{shape}, Volume: volume, Error: why, Silent: true}
	}
	if probe := bs.cfg.Docker.Probe(ctx); probe.Status != docker.OK {
		return unknown(probe.Detail)
	}
	ofKit, _ := earlierTags(bs.cfg.UID, kit)
	images, err := images(ctx, bs.cfg.Docker, ofKit.MatchString)
	if err != nil {
		return unknown(oneLine(err))
	}
	left := &Left{Images: []string{}}
	keep := func(what string, err error) {
		bs.logf("gradus: kept %s of the kit %s, which was deleted: %s", what, kit.ID, oneLine(err))
		if left.Error != "" {
			left.Error += "\n"
		}
		left.Error += what + ": " + oneLine(err)
	}
	for _, image := range images {
		if !still() {
			return nil
		}
		removed, err := removeImage(ctx, bs.cfg.Docker, image)
		if err != nil {
			left.Images = append(left.Images, image)
			keep("the image "+image, err)
		} else if removed {
			bs.logf("gradus: removed the image %s of the kit %s, which was deleted", image, kit.ID)
		}
	}
	if !still() {
		return nil
	}
	removed, err := removeNamed(ctx, bs.cfg.Docker, "no such volume", "volume", "rm", volume)
	if err != nil {
		left.Volume = volume
		keep("the volume "+volume, err)
	} else if removed {
		bs.logf("gradus: removed the volume %s, the cache of the kit %s, which was deleted", volume, kit.ID)
	}
	if left.Error == "" {
		return nil
	}
	return left
}
