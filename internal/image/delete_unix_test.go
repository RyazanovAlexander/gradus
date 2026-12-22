//go:build unix

package image

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

// ownBeads is the kit of these tests as one of the learner's own, confirmed.
func ownBeads() kits.Kit {
	kit := fixture
	kit.ID, kit.Home, kit.Confirmed = "own-beads", "0123abcd", "1"
	return kit
}

// deletedBeads is that kit as the registry names it once it is deleted.
var deletedBeads = kits.Kit{ID: "own-beads", Home: "0123abcd"}

func always() bool { return true }

// deleting are builders through the fake whose log is kept.
func deleting(t *testing.T, f *fakeDocker) (*Builders, *logged) {
	t.Helper()
	_, bs := builders(t, f)
	log := &logged{}
	bs.logf = log.logf
	return bs, log
}

// The names in Docker of what is a kit's are of the learner's own folder of kits too: a kit of one id in
// two folders has two images and two volumes. One of no home has none.
func TestTheNamesOfAnOwnKitHoldItsHome(t *testing.T) {
	kit := ownBeads()
	hash := Hash(kit)
	if tag, err := Tag(1000, 1000, kit, hash); err != nil || tag != "gradus-course:1000-1000-own-beads-0123abcd-"+hash[:12] {
		t.Errorf("the tag is %q, %v", tag, err)
	}
	if got := CacheVolume(1000, kit); got != "gradus-cache-1000-own-beads-0123abcd" {
		t.Errorf("the volume is %q", got)
	}
	kit.Home = ""
	if tag, err := Tag(1000, 1000, kit, hash); err == nil {
		t.Errorf("a kit of no home has the tag %q", tag)
	}
}

// The images of all the versions of a kit deleted leave by their tags, for any gid of the uid, and the
// volume of its cache; those of another kit, of the kit of its id in another folder of courses, of another
// uid and of the binary's stay.
func TestAKitDeletedLeavesDocker(t *testing.T) {
	f := newFakeDocker(t)
	of := []string{"gradus-course:1000-1000-own-beads-0123abcd-0123456789ab", "gradus-course:1000-20-own-beads-0123abcd-aaaaaaaaaaaa"}
	f.write("images", strings.Join(append(slices.Clone(of),
		of[0],
		"gradus-course:1000-1000-own-beads-4567cdef-0123456789ab",
		"gradus-course:1000-1000-own-beads-0123456789ab",
		"gradus-course:1000-1000-own-beads-0123abcd-x-0123abcd-0123456789ab",
		"gradus-course:1000-1000-beads-0123456789ab",
		"gradus-course:1000-1000-0123456789ab",
		"gradus-course:1001-1000-own-beads-0123abcd-0123456789ab",
		"other/gradus-course:1000-1000-own-beads-0123abcd-0123456789ab",
	), "\n")+"\n")
	bs, log := deleting(t, f)
	if left := bs.Remove(t.Context(), deletedBeads, always); left != nil {
		t.Errorf("there is left %+v", left)
	}
	want := []string{"image ls --filter label=io.gradus.image=course --format {{.Repository}}:{{.Tag}} gradus-course"}
	for _, image := range of {
		want = append(want, "container ls --all --filter ancestor="+image+" --format {{.Names}}", "image rm "+image)
	}
	want = append(want, "volume rm gradus-cache-1000-own-beads-0123abcd")
	if got := f.calls(); !slices.Equal(got, want) {
		t.Errorf("docker was run with\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if said := log.all(); len(said) != 3 || said[0] != "gradus: removed the image "+of[0]+" of the kit own-beads, which was deleted" {
		t.Errorf("the log says %q", said)
	}
	// What is not there is no news.
	f.write("images", "")
	f.write("volume-refuses", "Error response from daemon: get gradus-cache-1000-own-beads-0123abcd: no such volume")
	if left := bs.Remove(t.Context(), deletedBeads, always); left != nil || len(log.all()) != 3 {
		t.Errorf("there is left %+v, and the log says %q", left, log.all())
	}
}

// What Docker refuses to remove is told by its names; what it does not say, by the shape of them.
func TestWhatOfAKitDeletedStaysInDocker(t *testing.T) {
	const gone, used, refused = "gradus-course:1000-1000-own-beads-0123abcd-aaaaaaaaaaaa", "gradus-course:1000-1000-own-beads-0123abcd-bbbbbbbbbbbb", "gradus-course:1000-1000-own-beads-0123abcd-cccccccccccc"
	const shape, volume = "gradus-course:1000-1000-own-beads-0123abcd-*", "gradus-cache-1000-own-beads-0123abcd"
	for _, tc := range []struct {
		name   string
		files  map[string]string
		images []string
		volume string
		says   []string
	}{
		{"refused", map[string]string{"used": used + "\tmine\n", "rm-refuses": refused + "\tError: conflict\n", "volume-refuses": "volume is in use"},
			[]string{used, refused}, volume, []string{"the container mine uses it", "conflict", "volume is in use"}},
		{"an image alone", map[string]string{"used": used + "\tmine\n"}, []string{used}, "", []string{"the container mine uses it"}},
		{"the volume alone", map[string]string{"images": "", "volume-refuses": "volume is in use"}, []string{}, volume, []string{"in use"}},
		{"silent", map[string]string{"no-daemon": "Cannot connect to the Docker daemon"}, []string{shape}, volume, []string{"Cannot connect"}},
		{"not listed", map[string]string{"ls-fails": "Error response from daemon: busy"}, []string{shape}, volume, []string{"busy"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeDocker(t)
			f.write("images", gone+"\n"+used+"\n"+refused+"\n")
			for name, content := range tc.files {
				f.write(name, content)
			}
			bs, _ := deleting(t, f)
			left := bs.Remove(t.Context(), deletedBeads, always)
			if left == nil || !slices.Equal(left.Images, tc.images) || left.Volume != tc.volume {
				t.Fatalf("there is left %+v", left)
			}
			for _, word := range tc.says {
				if !strings.Contains(left.Error, word) {
					t.Errorf("why it stays is %q, want %q in it", left.Error, word)
				}
			}
		})
	}
}

// Once another kit has taken the id, nothing more is removed: it is that kit's.
func TestNothingOfTheKitPutInThePlaceIsRemoved(t *testing.T) {
	for asked := range 3 {
		f := newFakeDocker(t)
		f.write("images", "gradus-course:1000-1000-own-beads-0123abcd-aaaaaaaaaaaa\ngradus-course:1000-1000-own-beads-0123abcd-bbbbbbbbbbbb\n")
		bs, _ := deleting(t, f)
		n := 0
		if left := bs.Remove(t.Context(), deletedBeads, func() bool { n++; return n <= asked }); left != nil {
			t.Errorf("there is left %+v", left)
		}
		if removed := strings.Count(f.read("calls"), " rm "); removed != asked {
			t.Errorf("%d were removed after %d answers", removed, asked)
		}
	}
}

// With no uid on this system, or root's, nothing was built, and Docker is not asked; nor is it of a kit
// with no home.
func TestNothingIsLookedForWhereNothingIsBuilt(t *testing.T) {
	f := newFakeDocker(t)
	for _, uid := range []int{-1, 0} {
		bs := NewBuilders(t.Context(), Config{Docker: f.cli, UID: uid, GID: uid})
		if left := bs.Remove(t.Context(), deletedBeads, always); left != nil {
			t.Errorf("for the uid %d there is left %+v", uid, left)
		}
	}
	bs, _ := deleting(t, f)
	if left := bs.Remove(t.Context(), kits.Kit{ID: "own-beads"}, always); left != nil || f.read("calls") != "" {
		t.Errorf("of no home there is left %+v, and docker was asked %q", left, f.read("calls"))
	}
}

// The build of a kit deleted is interrupted and waited for, those who watch it told; what it ended with is
// forgotten; and none begins once the kit is gone, though the request came before.
func TestTheBuildOfAKitDeletedIsStopped(t *testing.T) {
	f := newFakeDocker(t)
	f.write("build.sh", "trap 'echo interrupted > \"$dir/signal\"; exit 130' INT\necho '#4 [1/9] FROM base' >&2\nwhile :; do sleep 0.02; done\n")
	ctx, bs := builders(t, f)
	deleted := false
	bs.cfg.Gone = func(kits.Kit) bool { return deleted }
	kit := ownBeads()
	if bs.Building(kit.ID) {
		t.Error("a build is under way before it began")
	}
	b := bs.Of(kit)
	bs.Build(ctx, kit)
	until(t, b, func(s State) bool { return s.Step != nil })
	if !bs.Building(kit.ID) || bs.Building("beads") {
		t.Error("the build under way is not seen, or is another kit's")
	}
	changed, stop := bs.Watch(kit.ID)
	defer stop()
	deleted = true
	waiting, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := bs.Stop(waiting, kit.ID); err != nil {
		t.Fatal(err)
	}
	if f.read("signal") != "interrupted\n" || bs.Building(kit.ID) {
		t.Error("the build goes on")
	}
	select {
	case <-changed:
	default:
		t.Error("those who watch the kit were not told")
	}
	if state := b.last.state(b.tag, nil); state.State != Failed || !strings.Contains(state.Error, "the learner deleted this kit") {
		t.Errorf("the build ended as %+v", state)
	}
	if state := bs.Build(ctx, kit); state.State != Failed || !strings.Contains(state.Error, "deleted this kit") || f.builds() != 1 {
		t.Errorf("a build of the kit deleted gives %+v, and %d ran", state, f.builds())
	}
	// Put back, the kit has nothing of what was.
	deleted = false
	if state := bs.State(ctx, kit); state.State != NotBuilt {
		t.Errorf("the kit put there again is %+v", state)
	}
	if err := bs.Stop(waiting, "own-none"); err != nil {
		t.Errorf("a kit never built is not stopped: %v", err)
	}
}
