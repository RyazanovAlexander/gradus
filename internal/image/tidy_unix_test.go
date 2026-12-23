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

// tidied builds the image of the kit through the fake, as the script says, by builders of the retired kits
// and of who says that a kit is lost, waits until the build is done with what it removed, and gives the log.
func tidied(t *testing.T, f *fakeDocker, script string, retired []string, lost func(kits.Kit) string) (*Builders, *logged) {
	t.Helper()
	bs, log := deleting(t, f)
	bs.cfg.Retired, bs.cfg.Lost = retired, lost
	f.write("build.sh", script)
	buildAgain(t, bs, fixture)
	return bs, log
}

func buildAgain(t *testing.T, bs *Builders, kit kits.Kit) {
	t.Helper()
	bs.Build(context.Background(), kit)
	if err := bs.Of(kit).Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
}

const builds = "touch \"$dir/built\"\n"

// said are the lines that hold the words.
func (l *logged) said(words string) []string {
	return slices.DeleteFunc(l.all(), func(line string) bool { return !strings.Contains(line, words) })
}

// The images of the kits the binary once had leave after a build of another that ended well, of any
// version and any gid of the uid, and the volumes of their caches. One a container was made of stays; so
// do those of another uid, of a kit whose id only begins or ends so, of the learner's own of that name,
// and of a kit gradus does not know and nobody retired, as an older gradus does not know a newer one's.
func TestABuildRemovesWhatTheRetiredKitsLeft(t *testing.T) {
	f := newFakeDocker(t)
	const (
		first  = "gradus-course:1000-1000-old-0123456789ab"
		second = "gradus-course:1000-20-old-aaaaaaaaaaaa"
		used   = "gradus-course:1000-1000-older-bbbbbbbbbbbb"
	)
	f.write("images", strings.Join([]string{
		first, second, used,
		"gradus-course:1001-1000-old-0123456789ab",
		"gradus-course:1000-1000-old-x-0123456789ab",
		"gradus-course:1000-1000-very-old-0123456789ab",
		"gradus-course:1000-1000-own-old-0123abcd-0123456789ab",
		"gradus-course:1000-1000-newer-0123456789ab",
		"other/gradus-course:1000-1000-old-0123456789ab",
	}, "\n")+"\n")
	f.write("used", used+"\tgradus-course-1000-1\n")
	_, log := tidied(t, f, builds, []string{"old", "older"}, nil)

	var removed []string
	for _, call := range f.calls() {
		if strings.Contains(call, " rm ") {
			removed = append(removed, call)
		}
	}
	want := []string{"volume rm gradus-cache-1000", "image rm " + first, "image rm " + second, "volume rm gradus-cache-1000-old", "volume rm gradus-cache-1000-older"}
	if !slices.Equal(removed, want) {
		t.Errorf("docker removed\n%s\nwant\n%s", strings.Join(removed, "\n"), strings.Join(want, "\n"))
	}
	wantLog := []string{
		"gradus: removed the image " + first + " of a kit gradus no longer has",
		"gradus: removed the image " + second + " of a kit gradus no longer has",
		"gradus: kept the image " + used + " of a kit gradus no longer has: the container gradus-course-1000-1 uses it",
		"gradus: removed the volume gradus-cache-1000-old of a kit gradus no longer has",
		"gradus: removed the volume gradus-cache-1000-older of a kit gradus no longer has",
	}
	if got := log.said("no longer has"); !slices.Equal(got, wantLog) {
		t.Errorf("the log says\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(wantLog, "\n"))
	}
}

// What the retired kits left goes though the images of the other versions of the kit built may not go yet;
// a volume that is not there is no news; and a list Docker does not give leaves the images, and says so.
func TestTheRetiredKitsWaitForNoOther(t *testing.T) {
	f := newFakeDocker(t)
	f.write("images", "gradus-course:1000-1000-beads-0123456789ab\ngradus-course:1000-1000-old-0123456789ab\n")
	f.write("volume-refuses", "Error response from daemon: get gradus-cache-1000-old: no such volume")
	bs, log := deleting(t, f)
	bs.cfg.Retired = []string{"old"}
	bs.cfg.Built = func(kits.Kit) bool { return false }
	f.write("build.sh", builds)
	buildAgain(t, bs, fixture)
	if got, want := log.all(), []string{"gradus: removed the image gradus-course:1000-1000-old-0123456789ab of a kit gradus no longer has"}; !slices.Equal(got, want) {
		t.Errorf("the log says %q, want %q", got, want)
	}

	silent := newFakeDocker(t)
	silent.write("ls-fails", "Error response from daemon: busy")
	_, log = tidied(t, silent, builds, []string{"old"}, nil)
	if got := log.said("the kits gradus no longer has were not looked for"); len(got) != 1 || !strings.Contains(got[0], "busy") {
		t.Errorf("the log says %q", log.all())
	}
	if calls := silent.read("calls"); strings.Contains(calls, "image rm") {
		t.Errorf("docker was run with\n%s", calls)
	}
}

// A build that did not end well removes and tells nothing; nor does gradus once it stops.
func TestNothingIsTidiedWithNoBuild(t *testing.T) {
	left := "gradus-course:1000-1000-old-0123456789ab\ngradus-course:1000-1000-own-x-0123abcd-0123456789ab\n"
	gone := func(kits.Kit) string { return "it is gone" }
	for name, script := range map[string]string{"failed": "exit 1\n", "no image": ""} {
		f := newFakeDocker(t)
		f.write("images", left)
		if _, log := tidied(t, f, script, []string{"old"}, gone); f.read("calls") != "" || len(log.all()) != 0 {
			t.Errorf("%s: docker was run with %q, and the log says %q", name, f.read("calls"), log.all())
		}
	}
	f := newFakeDocker(t)
	f.write("images", left)
	ctx, stop := context.WithCancel(context.Background())
	stop()
	bs := NewBuilders(ctx, Config{Docker: f.cli, UID: 1000, GID: 1000, Retired: []string{"old"}, Lost: gone})
	log := &logged{}
	bs.logf = log.logf
	bs.tidy(ctx)
	if f.read("calls") != "" || len(log.all()) != 0 {
		t.Errorf("stopped: docker was run with %q, and the log says %q", f.read("calls"), log.all())
	}
}

// What Docker holds of a kit of the learner's own with no folder is told of in the log, a line for each kit,
// with the commands that remove it, once while gradus runs; none of it is removed. Of the kits that are
// there, of another uid's and of the binary's nothing is said.
func TestTheLearnersKitsThatAreLostAreToldOf(t *testing.T) {
	f := newFakeDocker(t)
	f.write("images", strings.Join([]string{
		"gradus-course:1000-1000-own-x-0123abcd-0123456789ab",
		"gradus-course:1000-20-own-x-0123abcd-aaaaaaaaaaaa",
		"gradus-course:1000-1000-own-there-0123abcd-0123456789ab",
		"gradus-course:1000-1000-own-x-ffffffff-0123456789ab",
		"gradus-course:1001-1000-own-other-0123abcd-0123456789ab",
		"gradus-course:1000-1000-newer-0123abcd-0123456789ab",
	}, "\n")+"\n")
	f.write("volumes", strings.Join([]string{
		"gradus-cache-1000-own-x-0123abcd",
		"gradus-cache-1000-own-y-0123abcd",
		"gradus-cache-1000-own-there-0123abcd",
		"gradus-cache-1000-newer-0123abcd",
		"gradus-cache-1000-go",
		"my-gradus-cache-1000-own-z-0123abcd",
	}, "\n")+"\n")
	lost := func(kit kits.Kit) string {
		switch {
		case kit.ID == "own-there":
			return ""
		case kit.Home != "0123abcd":
			return "it is of elsewhere"
		}
		return "it is gone"
	}
	bs, log := tidied(t, f, builds, nil, lost)
	want := []string{
		"gradus: Docker holds the image and the cache of the learner's own kit own-x, and gradus does not remove them: it is gone. If nothing uses them: docker image rm gradus-course:1000-1000-own-x-0123abcd-0123456789ab gradus-course:1000-20-own-x-0123abcd-aaaaaaaaaaaa; docker volume rm gradus-cache-1000-own-x-0123abcd",
		"gradus: Docker holds the image of the learner's own kit own-x, and gradus does not remove it: it is of elsewhere. If nothing uses it: docker image rm gradus-course:1000-1000-own-x-ffffffff-0123456789ab",
		"gradus: Docker holds the cache of the learner's own kit own-y, and gradus does not remove it: it is gone. If nothing uses it: docker volume rm gradus-cache-1000-own-y-0123abcd",
	}
	if got := log.said("learner's own"); !slices.Equal(got, want) {
		t.Errorf("the log says\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	bs.tidy(context.Background())
	if got := log.said("learner's own"); len(got) != len(want) {
		t.Errorf("told again, the log says\n%s", strings.Join(got, "\n"))
	}
	if calls := f.read("calls"); strings.Contains(calls, "image rm") || strings.Contains(calls, "volume rm gradus-cache-1000-") {
		t.Errorf("docker was run with\n%s", calls)
	}
}

// The deletion of the kit just built does not wait for what the retired kits left to go: that is cut short,
// said nowhere, and left to the next build. Nor does the build of another kit wait for it.
func TestADeletionEndsTheTidying(t *testing.T) {
	f := newFakeDocker(t)
	bs, log := deleting(t, f)
	bs.cfg.Retired = []string{"old"}
	f.write("images", "gradus-course:1000-1000-old-0123456789ab\n")
	f.write("rm-waits", "")
	f.write("build.sh", builds)
	ctx := context.Background()
	bs.Build(ctx, ownBeads())
	for deadline := time.Now().Add(10 * time.Second); !f.exists("removing"); {
		if time.Now().After(deadline) {
			t.Fatal("nothing was being removed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	bs.tidy(ctx)
	waiting, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := bs.Stop(waiting, "own-beads"); err != nil {
		t.Errorf("the deletion waited: %v", err)
	}
	if got := log.said("no longer has"); len(got) != 0 {
		t.Errorf("the log says %q", got)
	}
	if calls := f.read("calls"); strings.Contains(calls, "volume rm gradus-cache-1000-old") {
		t.Errorf("the removal went on:\n%s", calls)
	}
}

// Volumes Docker does not list leave the images told of, and the log says so.
func TestTheLostKitsOfASilentDocker(t *testing.T) {
	f := newFakeDocker(t)
	f.write("images", "gradus-course:1000-1000-own-x-0123abcd-0123456789ab\n")
	f.write("volume-ls-fails", "Error response from daemon: busy")
	_, log := tidied(t, f, builds, nil, func(kits.Kit) string { return "it is gone" })
	got := log.said("learner's own")
	if len(got) != 2 || !strings.Contains(got[0], "was not looked for whole") || !strings.Contains(got[1], "docker image rm gradus-course:1000-1000-own-x-") {
		t.Errorf("the log says %q", got)
	}
}
