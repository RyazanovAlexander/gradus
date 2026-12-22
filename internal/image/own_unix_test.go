//go:build unix

package image

import (
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/kits"
)

// Nothing is built of a kit of the learner's own that is not confirmed, whoever gives it (DECISIONS.md,
// entry 45); and it does not take the place of the version asked for last,
// whose builder is kept.
func TestAKitNotConfirmedIsNotBuilt(t *testing.T) {
	f := newFakeDocker(t)
	ctx, bs := builders(t, f)
	own := func(hash string) kits.Kit {
		kit := fixture
		kit.ID, kit.Confirmed = "own-beads", hash
		return kit
	}
	first, second := own("1"), own("2")
	kept := bs.Of(first)
	for _, got := range []State{bs.Build(ctx, own("")), bs.State(ctx, own("")), bs.Of(own("")).Build(ctx)} {
		if got.State != Failed || !strings.Contains(got.Error, "has not confirmed the files") {
			t.Errorf("the state of a kit not confirmed is %+v", got)
		}
	}
	if bs.Image(own("")) != "" || f.builds() != 0 {
		t.Errorf("a kit not confirmed has the image %q, and %d were built", bs.Image(own("")), f.builds())
	}
	if bs.Of(first) != kept || len(bs.byKit["own-beads"].byVersion) != 1 {
		t.Error("the builder of the version confirmed was lost")
	}
	// Two versions whose image is one, as those that differ by their commands alone, share it.
	if bs.Of(second) != kept || bs.Image(first) != bs.Image(second) {
		t.Error("two versions of one image have two builders")
	}
}
