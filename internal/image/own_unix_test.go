//go:build unix

package image

import (
	"os"
	"path/filepath"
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
		kit.ID, kit.Home, kit.Confirmed = "own-beads", "0123abcd", hash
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

// The failure of a build is of its own version alone, and of the kit's own fault: gradus gives the one it
// remembers without Docker, and neither that nor a look for an image makes the version the current one.
func TestTheFailureOfABuild(t *testing.T) {
	f := newFakeDocker(t)
	ctx, bs := builders(t, f)
	first := fixture
	first.ID, first.Home, first.Confirmed = "own-beads", "0123abcd", "1"
	second := changedImage(first, "second")
	fails := func(what string, kit kits.Kit, want bool) State {
		t.Helper()
		state, failed := bs.Failure(kit)
		if failed != want {
			t.Errorf("%s, the build has failed: %v", what, failed)
		}
		return state
	}
	fails("before any build", first, false)
	f.write("build.sh", gated("#5 [2/8] RUN one", "#5 ERROR: wrong\nERROR: wrong", 7))
	bs.Build(ctx, first)
	fails("while it runs", first, false)
	f.write("go", "")
	until(t, bs.Of(first), is(Failed))
	f.write("no-daemon", "no daemon")
	state := fails("once it failed", first, true)
	if state.ExitCode == nil || *state.ExitCode != 7 || state.Step == nil || state.Step.N != 2 || len(state.Output) != 3 || state.StartedAt.IsZero() {
		t.Errorf("the failure is %+v", state)
	}
	fails("of another version", second, false)
	unconfirmed := first
	unconfirmed.Confirmed = ""
	fails("of a kit not confirmed", unconfirmed, false)
	if bs.Holds(ctx, first) {
		t.Error("a Docker that does not answer holds the image")
	}
	// The builder of another version takes the place of the one that failed.
	bs.Of(second)
	fails("once another version is asked for", first, false)
	bs.Holds(ctx, first)
	if !bs.byKit["own-beads"].shared.current(bs.found(second)) {
		t.Error("a look at a version made it the kit's current one")
	}
	if err := os.Remove(filepath.Join(f.dir, "no-daemon")); err != nil {
		t.Fatal(err)
	}
	if bs.Holds(ctx, first) {
		t.Error("an image not built is held")
	}

	// A build that ended well and left no image, and one after which the image is there, are no failure
	// of the kit's.
	f.write("build.sh", "exit 0\n")
	bs.Build(ctx, first)
	if state := until(t, bs.Of(first), is(Failed)); state.ExitCode == nil || *state.ExitCode != 0 {
		t.Errorf("a build that left no image is %+v", state)
	}
	fails("with no image left", first, false)
	f.write("build.sh", "touch \"$dir/built\"\n")
	bs.Build(ctx, first)
	until(t, bs.Of(first), is(Built))
	fails("once it is built", first, false)
	if !bs.Holds(ctx, first) || bs.Holds(ctx, unconfirmed) {
		t.Error("the image that is there is not held, or that of a kit not confirmed is")
	}
}
