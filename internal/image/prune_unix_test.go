//go:build unix

package image

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

// logged keeps what the builder says in gradus's log.
type logged struct {
	mu    sync.Mutex
	lines []string
}

func (l *logged) logf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *logged) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}

// builtWell builds the image through the fake, its log kept, and waits until the build is done with
// what it removed.
func builtWell(t *testing.T, f *fakeDocker) (*Builder, *logged) {
	t.Helper()
	f.write("build.sh", "touch \"$dir/built\"\n")
	b, _ := newBuilder(t, f)
	log := &logged{}
	b.logf = log.logf
	b.Build(context.Background())
	until(t, b, is(Built))
	if err := b.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	return b, log
}

// calls are the commands of the fake that listed or removed, in their order.
func (f *fakeDocker) calls() []string {
	return strings.Split(strings.TrimSpace(f.read("calls")), "\n")
}

// After a build that ended well, the images of the kit's earlier versions for the learner's uid,
// and those of no kit from before the kits, leave by their tags, and the volume of the cache of the
// uid alone with them; what a container was made of, another uid's, another kit's, another name's,
// and the image built stay; and the log says what left and what stayed.
func TestABuildRemovesWhatEarlierVersionsLeft(t *testing.T) {
	f := newFakeDocker(t)
	current := "gradus-course:1000-1000-beads-" + Hash(fixture)[:hashLength]
	f.write("images", strings.Join([]string{
		current,
		"gradus-course:1000-20-beads-" + Hash(fixture)[:hashLength],
		"gradus-course:1000-1000-beads-0123456789ab",
		"gradus-course:1000-1000-beads-0123456789ab",
		"gradus-course:1000-20-beads-aaaaaaaaaaaa",
		"gradus-course:1000-1000-b2fb58be5d17",
		"gradus-course:1000-1000-beads-bbbbbbbbbbbb",
		"gradus-course:1000-1000-beads-cccccccccccc",
		"gradus-course:1000-1000-beads-dddddddddddd",
		"gradus-course:1001-1001-beads-0123456789ab",
		"gradus-course:1001-1000-0123456789ab",
		"gradus-course:1000-1000-go-0123456789ab",
		"gradus-course:1000-1000-beads-x-0123456789ab",
		"gradus-course:1000-1000-beadsx-0123456789ab",
		"gradus-course:1000-1000-beads-0123456789abc",
		"gradus-course:1000-1000-beads-0123456789AB",
		"gradus-course:latest",
		"gradus-course:<none>",
		"<none>:<none>",
		"gradus-agent-keep:t96",
		"other/gradus-course:1000-1000-beads-0123456789ab",
	}, "\n")+"\n")
	f.write("used", "gradus-course:1000-1000-beads-bbbbbbbbbbbb\tgradus-course-1000-2026-12-15-005319-ltlf\n")
	f.write("rm-refuses", "gradus-course:1000-1000-beads-cccccccccccc\tError response from daemon: conflict:\\n  unable to remove repository reference (must force)\n"+
		"gradus-course:1000-1000-beads-dddddddddddd\tError response from daemon: No such image: gradus-course:1000-1000-beads-dddddddddddd\n")

	b, log := builtWell(t, f)
	if b.Image() != current {
		t.Fatalf("the image built is %s, want %s", b.Image(), current)
	}

	want := []string{
		"image ls --filter label=io.gradus.image=course --format {{.Repository}}:{{.Tag}} gradus-course",
	}
	for _, image := range []string{
		"gradus-course:1000-1000-beads-0123456789ab",
		"gradus-course:1000-20-beads-aaaaaaaaaaaa",
		"gradus-course:1000-1000-b2fb58be5d17",
		"gradus-course:1000-1000-beads-bbbbbbbbbbbb",
		"gradus-course:1000-1000-beads-cccccccccccc",
		"gradus-course:1000-1000-beads-dddddddddddd",
	} {
		want = append(want, "container ls --all --filter ancestor="+image+" --format {{.Names}}")
		if image != "gradus-course:1000-1000-beads-bbbbbbbbbbbb" {
			want = append(want, "image rm "+image)
		}
	}
	want = append(want, "volume rm gradus-cache-1000")
	if got := f.calls(); !slices.Equal(got, want) {
		t.Errorf("docker was run with\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	wantLog := []string{
		"gradus: removed the image gradus-course:1000-1000-beads-0123456789ab of an earlier version",
		"gradus: removed the image gradus-course:1000-20-beads-aaaaaaaaaaaa of an earlier version",
		"gradus: removed the image gradus-course:1000-1000-b2fb58be5d17 of an earlier version",
		"gradus: kept the image gradus-course:1000-1000-beads-bbbbbbbbbbbb of an earlier version: the container gradus-course-1000-2026-12-15-005319-ltlf uses it",
		"gradus: kept the image gradus-course:1000-1000-beads-cccccccccccc of an earlier version: docker image rm gradus-course:1000-1000-beads-cccccccccccc exited with 1: Error response from daemon: conflict: unable to remove repository reference (must force)",
		"gradus: removed the volume gradus-cache-1000, the cache of an earlier version",
	}
	if got := log.all(); !slices.Equal(got, wantLog) {
		t.Errorf("the log says\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(wantLog, "\n"))
	}
}

// A build of a version replaced meanwhile, ending after the build of the newer one, removes nothing:
// the newer image is of another hash than its own, and would leave as an earlier one.
func TestABuildOfAVersionReplacedRemovesNothing(t *testing.T) {
	f := newFakeDocker(t)
	ctx, bs := builders(t, f)
	replaced, newer := changedImage(fixture, "1"), changedImage(fixture, "2")
	f.write("images", bs.Image(newer)+"\ngradus-course:1000-1000-beads-0123456789ab\n")
	f.write("build.sh", fmt.Sprintf(`case "$*" in *%s*) while [ ! -f "$dir/go" ]; do sleep 0.02; done ;; esac
touch "$dir/built"
`, bs.Image(replaced)))
	log := &logged{}
	late := bs.Of(replaced)
	late.logf = log.logf
	if got := bs.Build(ctx, replaced); got.State != Building {
		t.Fatalf("the build of the version replaced began as %+v", got)
	}
	if got := bs.Build(ctx, newer); got.State != Building {
		t.Fatalf("the build of the newer version began as %+v", got)
	}
	if err := bs.Of(newer).Wait(ctx); err != nil {
		t.Fatal(err)
	}
	pruned := f.calls()
	if !slices.Contains(pruned, "image rm gradus-course:1000-1000-beads-0123456789ab") || slices.Contains(pruned, "image rm "+bs.Image(newer)) {
		t.Errorf("the build of the newer version ran docker with\n%s", strings.Join(pruned, "\n"))
	}
	f.write("go", "")
	if err := late.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.calls(); !slices.Equal(got, pruned) || len(log.all()) != 0 {
		t.Errorf("the build of the version replaced ran docker with\n%s\nand said %q", strings.Join(got[len(pruned):], "\n"), log.all())
	}
}

// A version put back while a later one builds is the kit's again, though its image is there and nothing
// of it is built: the build of the later one, ending after, leaves that image. The later one asked for
// again meanwhile, its build removes it.
func TestAVersionPutBackKeepsItsImage(t *testing.T) {
	back, later := changedImage(fixture, "1"), changedImage(fixture, "2")
	for _, test := range []struct {
		name    string
		asked   []kits.Kit
		removed bool
	}{
		{"put back", []kits.Kit{back}, false},
		{"put back, then the later one again", []kits.Kit{back, later}, true},
		{"put back twice", []kits.Kit{back, later, back}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFakeDocker(t)
			ctx, bs := builders(t, f)
			image := bs.Image(back)
			f.write("images", image+"\n")
			f.write("build.sh", gated("#4 [1/9] FROM base", "", 0))
			built := bs.Of(later)
			if got := bs.Build(ctx, later); got.State != Building {
				t.Fatalf("the build of the later version began as %+v", got)
			}
			for _, version := range test.asked {
				bs.State(ctx, version)
			}
			f.write("go", "")
			if err := built.Wait(ctx); err != nil {
				t.Fatal(err)
			}
			if calls := f.read("calls"); strings.Contains(calls, "image rm "+image) != test.removed {
				t.Errorf("the build of the later version ran docker with\n%s", calls)
			}
		})
	}
}

// A version asked for while the build of another removes images keeps its own.
func TestAVersionAskedForDuringARemovalKeepsItsImage(t *testing.T) {
	f := newFakeDocker(t)
	f.write("images", "gradus-course:1000-1000-beads-0123456789ab\ngradus-course:1000-1000-beads-aaaaaaaaaaaa\n")
	f.write("rm-waits", "")
	f.write("build.sh", "touch \"$dir/built\"\n")
	b, _ := newBuilder(t, f)
	b.Build(context.Background())
	for deadline := time.Now().Add(10 * time.Second); !f.exists("removing"); {
		if time.Now().After(deadline) {
			t.Fatal("nothing was being removed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	b.shared.ask(&Builder{})
	f.write("rm-goes", "")
	if err := b.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls := f.read("calls"); strings.Contains(calls, "image rm gradus-course:1000-1000-beads-aaaaaaaaaaaa") {
		t.Errorf("the images went on being removed after another build began:\n%s", calls)
	}
}

// A volume that is not there is no news; one a container uses stays, and the log says why.
func TestTheVolumeOfAnEarlierVersionStaysWhileUsed(t *testing.T) {
	for _, tc := range []struct {
		name, refuses string
		want          []string
	}{
		{"gone", "Error response from daemon: get gradus-cache-1000: no such volume", nil},
		{"in use", "Error response from daemon: remove gradus-cache-1000: volume is in use - [2dfdb0265233]", []string{
			"gradus: kept the volume gradus-cache-1000, the cache of an earlier version: docker volume rm gradus-cache-1000 exited with 1: Error response from daemon: remove gradus-cache-1000: volume is in use - [2dfdb0265233]",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeDocker(t)
			f.write("volume-refuses", tc.refuses)
			_, log := builtWell(t, f)
			if got := log.all(); !slices.Equal(got, tc.want) {
				t.Errorf("the log says %q, want %q", got, tc.want)
			}
		})
	}
}

// A list of images Docker does not give removes no image, and the log says so; the volume is still
// removed.
func TestImagesNotListedAreNotRemoved(t *testing.T) {
	f := newFakeDocker(t)
	f.write("ls-fails", "Error response from daemon: busy")
	_, log := builtWell(t, f)
	want := []string{
		"gradus: the images of earlier versions of the kit beads were not looked for: docker image ls --filter label=io.gradus.image=course --format {{.Repository}}:{{.Tag}} gradus-course exited with 1: Error response from daemon: busy",
		"gradus: removed the volume gradus-cache-1000, the cache of an earlier version",
	}
	if got := log.all(); !slices.Equal(got, want) {
		t.Errorf("the log says\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := f.calls(); slices.ContainsFunc(got, func(call string) bool { return strings.HasPrefix(call, "image rm") }) {
		t.Errorf("an image was removed: %q", got)
	}
}

// An image no one can say whether a container uses stays.
func TestAnImageOfUnknownUseStays(t *testing.T) {
	f := newFakeDocker(t)
	f.write("images", "gradus-course:1000-1000-beads-0123456789ab\n")
	f.write("containers-fail", "Error response from daemon: busy")
	_, log := builtWell(t, f)
	want := "gradus: kept the image gradus-course:1000-1000-beads-0123456789ab of an earlier version: whether a container uses it is not known: docker container ls --all --filter ancestor=gradus-course:1000-1000-beads-0123456789ab --format {{.Names}} exited with 1: Error response from daemon: busy"
	if got := log.all(); len(got) == 0 || got[0] != want {
		t.Errorf("the log says %q, want first %q", got, want)
	}
	if got := f.calls(); slices.Contains(got, "image rm gradus-course:1000-1000-beads-0123456789ab") {
		t.Errorf("the image was removed: %q", got)
	}
}

// A build that failed, or that left Docker no image, removes nothing: the earlier image may be the
// only one the learner has.
func TestABuildThatDidNotBuildRemovesNothing(t *testing.T) {
	for name, script := range map[string]string{
		"failed":   "echo '#9 ERROR: failed' >&2\nexit 1\n",
		"no image": "",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFakeDocker(t)
			f.write("images", "gradus-course:1000-1000-beads-0123456789ab\n")
			f.write("build.sh", script)
			b, _ := newBuilder(t, f)
			b.Build(context.Background())
			until(t, b, is(Failed))
			if err := b.Wait(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := f.read("calls"); got != "" {
				t.Errorf("docker was run with %q", got)
			}
		})
	}
}

// Once gradus stops, nothing more is removed.
func TestNothingIsRemovedOnceGradusStops(t *testing.T) {
	f := newFakeDocker(t)
	f.write("images", "gradus-course:1000-1000-beads-0123456789ab\n")
	b, cancel := newBuilder(t, f)
	log := &logged{}
	b.logf = log.logf
	cancel()
	b.prune()
	if got := f.read("calls"); got != "" {
		t.Errorf("docker was run with %q", got)
	}
	if got := log.all(); len(got) != 0 {
		t.Errorf("the log says %q", got)
	}
}

// A removal gradus's stop cuts short is not told as an image kept, and nothing is removed after it.
func TestAStopDuringARemovalSaysNothing(t *testing.T) {
	f := newFakeDocker(t)
	f.write("build.sh", "touch \"$dir/built\"\n")
	f.write("images", "gradus-course:1000-1000-beads-0123456789ab\n")
	f.write("rm-waits", "")
	b, cancel := newBuilder(t, f)
	log := &logged{}
	b.logf = log.logf
	b.Build(context.Background())
	for deadline := time.Now().Add(5 * time.Second); !f.exists("removing"); {
		if time.Now().After(deadline) {
			t.Fatal("the image was not being removed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	waiting, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	if err := b.Wait(waiting); err != nil {
		t.Fatal(err)
	}
	if got := log.all(); len(got) != 0 {
		t.Errorf("the log says %q", got)
	}
	if got := f.calls(); slices.Contains(got, "volume rm gradus-cache-1000") {
		t.Errorf("the volume was removed after the stop: %q", got)
	}
}

// The image of a kit built is told of before the build is seen to have ended, and the images of its
// other versions stay if they may not go yet; so is one that was there when the build was asked for,
// of the very kit asked for, though another version of the same image was asked for first; and nothing
// is told by a state asked for, nor of a build that failed.
func TestTheImagesOfOtherVersionsGoOnceTheyMay(t *testing.T) {
	f := newFakeDocker(t)
	const earlier = "gradus-course:1000-1000-beads-0123456789ab"
	f.write("images", earlier+"\n")
	ctx, bs := builders(t, f)
	var told []string
	may := false
	bs.cfg.Built = func(kit kits.Kit) bool {
		told = append(told, kit.Confirmed)
		if state, running := bs.byKit[kit.ID].byVersion[Hash(kit)].running(); len(told) == 1 && !running {
			t.Errorf("told of a build seen as %s", state.State)
		}
		return may
	}
	first, second := fixture, fixture
	first.Confirmed, second.Confirmed = "first", "second"
	build := func(kit kits.Kit) {
		t.Helper()
		bs.Build(ctx, kit)
		if err := bs.Of(kit).Wait(ctx); err != nil {
			t.Fatal(err)
		}
	}
	f.write("build.sh", "exit 1\n")
	build(first)
	if bs.State(ctx, first).State != Failed || len(told) != 0 {
		t.Fatalf("of a build that failed it is told %q", told)
	}
	f.write("build.sh", "touch \"$dir/built\"\n")
	build(first)
	if got := bs.State(ctx, first); got.State != Built || !slices.Equal(told, []string{"first"}) {
		t.Fatalf("the image is %s, and it is told of %q", got.State, told)
	}
	build(second)
	if !slices.Equal(told, []string{"first", "second"}) {
		t.Errorf("it is told of %q", told)
	}
	if calls := f.read("calls"); strings.Contains(calls, "image rm") {
		t.Errorf("an image that may not go was removed:\n%s", calls)
	}
	may = true
	later := changedImage(fixture, "later")
	if err := os.Remove(filepath.Join(f.dir, "built")); err != nil {
		t.Fatal(err)
	}
	build(later)
	if calls := f.read("calls"); !strings.Contains(calls, "image rm "+earlier) {
		t.Errorf("an image that may go stays:\n%s", calls)
	}
}
