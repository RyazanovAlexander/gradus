//go:build unix

package image

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/kits"
)

// What follows runs a fake docker: a shell script with no daemon. Its daemon answers unless the
// file no-daemon is in its folder; what it says of its version and of its SecurityOptions are the files
// version and security; it holds the image once the file built is there; and its build
// writes down its arguments, its environment and its context, then runs build.sh of the folder,
// which the test writes. Its list of images is the file images; a container was made of each image
// of the file used, a line of the image and the container's name apart by a tab; it refuses to
// remove an image of the file rm-refuses, a line of the image and its words; and it writes down in
// calls each command that lists or removes.

type fakeDocker struct {
	t   *testing.T
	dir string
	cli docker.CLI
}

func newFakeDocker(t *testing.T) *fakeDocker {
	t.Helper()
	dir := t.TempDir()
	script := fmt.Sprintf(`#!/bin/sh
dir='%s'
case "$1" in
version)
    if [ -f "$dir/no-daemon" ]; then cat "$dir/no-daemon" >&2; exit 1; fi
    cat "$dir/version" 2>/dev/null || echo 29.10.1 ;;
info) cat "$dir/security" 2>/dev/null || true ;;
image)
    case "$2" in
    ls)
        echo "$*" >> "$dir/calls"
        if [ -f "$dir/ls-fails" ]; then cat "$dir/ls-fails" >&2; exit 1; fi
        cat "$dir/images" 2>/dev/null || true ;;
    rm)
        echo "$*" >> "$dir/calls"
        if [ -f "$dir/rm-waits" ]; then touch "$dir/removing"; while [ ! -f "$dir/rm-goes" ]; do sleep 0.02; done; fi
        refused=$(awk -F '\t' -v ref="$3" '$1 == ref { print $2 }' "$dir/rm-refuses" 2>/dev/null)
        if [ -n "$refused" ]; then printf '%%b\n' "$refused" >&2; exit 1; fi ;;
    *)
        if [ -f "$dir/built" ]; then echo sha256:0123; else echo "Error response from daemon: No such image: $5" >&2; exit 1; fi ;;
    esac ;;
container)
    echo "$*" >> "$dir/calls"
    if [ -f "$dir/containers-fail" ]; then cat "$dir/containers-fail" >&2; exit 1; fi
    awk -F '\t' -v ref="${5#ancestor=}" '$1 == ref { print $2 }' "$dir/used" 2>/dev/null || true ;;
volume)
    echo "$*" >> "$dir/calls"
    if [ "$2" = ls ]; then
        if [ -f "$dir/volume-ls-fails" ]; then cat "$dir/volume-ls-fails" >&2; exit 1; fi
        cat "$dir/volumes" 2>/dev/null || true
        exit 0
    fi
    if [ -f "$dir/volume-refuses" ]; then cat "$dir/volume-refuses" >&2; exit 1; fi ;;
build)
    echo build >> "$dir/builds"
    printf '%%s\n' "$@" > "$dir/args"
    env > "$dir/env"
    cat > "$dir/context.tar"
    . "$dir/build.sh" ;;
esac
`, dir)
	binary := filepath.Join(dir, "docker")
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return &fakeDocker{t: t, dir: dir, cli: docker.CLI{Binary: binary, Environ: func() []string { return []string{"PATH=" + os.Getenv("PATH")} }}}
}

// write writes a file of the fake's folder.
func (f *fakeDocker) write(name, content string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.dir, name), []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakeDocker) read(name string) string {
	f.t.Helper()
	content, _ := os.ReadFile(filepath.Join(f.dir, name))
	return string(content)
}

// builds is how many times docker build ran.
func (f *fakeDocker) builds() int {
	return strings.Count(f.read("builds"), "build\n")
}

// gated is a build.sh that writes lines, then waits for the file go before it writes the rest and
// ends with the code.
func gated(before, after string, code int) string {
	return fmt.Sprintf("cat <<'EOF' >&2\n%s\nEOF\nwhile [ ! -f \"$dir/go\" ]; do sleep 0.02; done\ncat <<'EOF' >&2\n%s\nEOF\n[ %d -ne 0 ] || touch \"$dir/built\"\nexit %d\n", before, after, code, code)
}

func newBuilder(t *testing.T, f *fakeDocker) (*Builder, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	b := NewBuilder(ctx, Config{Docker: f.cli, UID: 1000, GID: 1000, Kit: fixture})
	b.logf = t.Logf
	t.Cleanup(func() {
		cancel()
		waiting, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if err := b.Wait(waiting); err != nil {
			t.Error(err)
		}
	})
	return b, cancel
}

// until waits for the builder's state to satisfy ok, and gives it.
func until(t *testing.T, b *Builder, ok func(State) bool) State {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		state := b.State(context.Background())
		if ok(state) {
			return state
		}
		if time.Now().After(deadline) {
			t.Fatalf("the state stayed %+v", state)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func is(name string) func(State) bool {
	return func(s State) bool { return s.State == name }
}

// fixture is the kit of these tests: an image of nine steps, as BuildKit counts those of stepLines,
// each named by its mark but the second, which has none.
var fixture = kits.Kit{ID: "beads", Image: kits.Image{
	Files: []kits.File{{Path: "Dockerfile", Content: []byte("FROM x\n")}, {Path: "conf/start.sh", Content: []byte("#!/bin/sh\n")}},
	Marks: []string{"code-server 4.149.1", "", "gcc 14.2.0 и libc6-dev 2.41", "Go 1.27.5", "gopls 0.24.0", "Delve 1.27.2",
		"Расширение Go 0.58.0", "Настройки code-server", "Пользователь ученика"},
}}

// shown is the step as the screen takes it, in JSON.
func shown(step *Step) Step {
	if step == nil {
		return Step{}
	}
	return Step{N: step.N, Of: step.Of, Name: step.Name}
}

const stepLines = `#1 [internal] load build definition from Dockerfile
#1 DONE 0.0s
#4 [1/9] FROM docker.io/codercom/code-server:4.149.1@sha256:1f1b
#4 CACHED
#6 [2/9] RUN set -eu; rm -rf copilot
#6 CACHED
#7 [3/9] RUN set -eu; apt-get update
#7 0.512 Get:1 http://snapshot.debian.org/archive/debian/20261209T000000Z trixie InRelease`

func TestTheImageIsBuiltOnTheLearnersActionAndItsStepsAreSeen(t *testing.T) {
	f := newFakeDocker(t)
	f.write("build.sh", gated(stepLines, "#7 DONE 21.7s\n#8 [4/9] RUN go\n#13 DONE 12.0s", 0))
	b, _ := newBuilder(t, f)
	changed, stop := b.Watch()
	defer stop()

	if got := b.State(context.Background()); got.State != NotBuilt || got.Image != b.Image() || !strings.HasPrefix(b.Image(), "gradus-course:1000-1000-beads-") {
		t.Fatalf("before the build the state is %+v", got)
	}
	if f.builds() != 0 {
		t.Fatal("the image was built before the learner asked")
	}

	started := b.Build(context.Background())
	if started.State != Building || started.StartedAt.IsZero() {
		t.Fatalf("the build began as %+v", started)
	}
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Fatal("the start of the build was not told to the watcher")
	}
	got := until(t, b, func(s State) bool { return s.Step != nil && s.Step.N == 3 && len(s.Output) == 8 })
	if want := (Step{N: 3, Of: 9, Name: "gcc 14.2.0 и libc6-dev 2.41"}); shown(got.Step) != want {
		t.Errorf("the step is %+v, want %+v", *got.Step, want)
	}
	if got.State != Building || got.Output[0] != "#1 [internal] load build definition from Dockerfile" || got.Output[7] != "#7 0.512 Get:1 http://snapshot.debian.org/archive/debian/20261209T000000Z trixie InRelease" {
		t.Errorf("the build is %+v", got)
	}

	// While it builds, a second request starts no other build.
	if again := b.Build(context.Background()); again.State != Building || !again.StartedAt.Equal(started.StartedAt) {
		t.Errorf("a second request gave %+v", again)
	}

	f.write("go", "")
	built := until(t, b, is(Built))
	if built.Image != b.Image() || built.Output != nil || built.Step != nil {
		t.Errorf("the image built is %+v", built)
	}
	if again := b.Build(context.Background()); again.State != Built {
		t.Errorf("a request with the image built gave %+v", again)
	}
	if f.builds() != 1 {
		t.Errorf("docker build ran %d times, want once", f.builds())
	}

	// How it was built: through BuildKit, its output plain, for the uid, with the cache kept and the
	// base not pulled again, the context on stdin.
	args := strings.Split(strings.TrimSpace(f.read("args")), "\n")
	want := []string{"build", "--progress=plain", "--tag", b.Image(), "--label", "io.gradus.image=course", "--label", "io.gradus.kit=beads",
		"--build-arg", "LEARNER_UID=1000", "--build-arg", "LEARNER_GID=1000", "-"}
	if !slices.Equal(args, want) {
		t.Errorf("docker was run with %q, want %q", args, want)
	}
	if !slices.Contains(strings.Split(f.read("env"), "\n"), "DOCKER_BUILDKIT=1") {
		t.Error("docker build ran without DOCKER_BUILDKIT=1")
	}
	archive := tar.NewReader(strings.NewReader(f.read("context.tar")))
	var names []string
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, header.Name)
	}
	if !slices.Equal(names, []string{"Dockerfile", "conf/start.sh"}) {
		t.Errorf("the context held %q", names)
	}
}

func TestAFailedBuildSaysWhereAndIsBuiltAgain(t *testing.T) {
	f := newFakeDocker(t)
	f.write("go", "")
	f.write("build.sh", gated(stepLines, `#7 ERROR: process "/bin/sh -c set -eu; apt-get update" did not complete successfully: exit code: 100
#8 [4/9] RUN go
#8 CANCELED
------
 > [3/9] RUN set -eu; apt-get update:
#7 0.512 Err:1 http://snapshot.debian.org trixie InRelease
------
Dockerfile:20
--------------------
  20 | >>> RUN set -eu; apt-get update
--------------------
ERROR: failed to build: failed to solve: process "/bin/sh -c set -eu; apt-get update" did not complete successfully: exit code: 100`, 1))
	b, _ := newBuilder(t, f)
	b.Build(context.Background())
	failed := until(t, b, is(Failed))
	if failed.Step == nil || shown(failed.Step) != (Step{N: 3, Of: 9, Name: "gcc 14.2.0 и libc6-dev 2.41"}) {
		t.Errorf("the build failed at %+v, want the step of gcc", failed.Step)
	}
	if failed.ExitCode == nil || *failed.ExitCode != 1 {
		t.Errorf("the exit code is %v", failed.ExitCode)
	}
	if !strings.HasPrefix(failed.Error, "ERROR: failed to build: failed to solve:") {
		t.Errorf("the error is %q", failed.Error)
	}
	if last := failed.Output[len(failed.Output)-1]; !strings.HasPrefix(last, "ERROR: failed to build") {
		t.Errorf("the tail ends with %q", last)
	}
	if slices.Contains(failed.Output, "Dockerfile:20") {
		t.Errorf("the tail repeats the Dockerfile: %q", failed.Output)
	}
	// It stays failed while this gradus runs, Docker asked anew each time.
	if again := b.State(context.Background()); again.State != Failed || again.Step.N != 3 {
		t.Errorf("read again, the state is %+v", again)
	}

	// The learner's action that builds again: a new build, which BuildKit's cache takes on from the
	// failed step.
	f.write("build.sh", "touch \"$dir/built\"\n")
	if again := b.Build(context.Background()); again.State != Building || again.Step != nil || again.Output != nil {
		t.Errorf("the build again began as %+v", again)
	}
	until(t, b, is(Built))
	if f.builds() != 2 {
		t.Errorf("docker build ran %d times, want twice", f.builds())
	}
}

func TestDockerMissingOrRefusingBuildsNothing(t *testing.T) {
	cases := []struct {
		say   string
		state string
	}{
		{"Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?", NoDocker},
		{"permission denied while trying to connect to the docker API at unix:///var/run/docker.sock", NoAccess},
	}
	for _, c := range cases {
		f := newFakeDocker(t)
		f.write("no-daemon", c.say)
		b, _ := newBuilder(t, f)
		if got := b.State(context.Background()); got.State != c.state || got.Error != c.say {
			t.Errorf("the state is %+v, want %s", got, c.state)
		}
		if got := b.Build(context.Background()); got.State != c.state {
			t.Errorf("a build gave %+v, want %s", got, c.state)
		}
		if f.builds() != 0 {
			t.Errorf("%s: docker build ran", c.state)
		}
	}

	t.Setenv("PATH", t.TempDir())
	b := NewBuilder(context.Background(), Config{UID: 1000, GID: 1000, Kit: fixture})
	if got := b.Build(context.Background()); got.State != NoDocker || got.Error != docker.ErrNotFound.Error() {
		t.Errorf("with no docker a build gave %+v", got)
	}
}

// TestNothingIsBuiltWhereNoContainerRuns: Podman in Docker's place, and a rootless Docker, are told from a Docker that is
// not there, before a build and not after it (DECISIONS.md, entry 35).
func TestNothingIsBuiltWhereNoContainerRuns(t *testing.T) {
	for _, c := range []struct{ file, says, cause, why string }{
		{"version", `{"Client":{"Version":"4.9.3","BuiltTime":"Thu Jan  1 00:00:00 1970"}}`, docker.CausePodman, "Podman"},
		{"security", `["name=seccomp,profile=builtin","name=rootless"]`, docker.CauseRootless, "rootless"},
	} {
		f := newFakeDocker(t)
		f.write(c.file, c.says)
		b, _ := newBuilder(t, f)
		for _, got := range []State{b.State(context.Background()), b.Build(context.Background())} {
			if got.State != Unsupported || got.Cause != c.cause || !strings.Contains(got.Error, c.why) || got.Image != b.Image() {
				t.Errorf("%s: the state is %+v", c.cause, got)
			}
		}
		if f.builds() != 0 {
			t.Errorf("%s: docker build ran", c.cause)
		}
		// An ordinary Docker in its place: the image may be built.
		if err := os.Remove(filepath.Join(f.dir, c.file)); err != nil {
			t.Fatal(err)
		}
		if got := b.State(context.Background()); got.State != NotBuilt || got.Cause != "" {
			t.Errorf("%s: with Docker back the state is %+v", c.cause, got)
		}
	}
}

func TestAnImageThereIsBuilt(t *testing.T) {
	f := newFakeDocker(t)
	f.write("built", "")
	b, _ := newBuilder(t, f)
	if got := b.State(context.Background()); got.State != Built {
		t.Errorf("the state is %+v", got)
	}
	if got := b.Build(context.Background()); got.State != Built || f.builds() != 0 {
		t.Errorf("a build gave %+v and ran %d builds", got, f.builds())
	}
}

func TestAnImageThatCannotBeLookedForIsNoDocker(t *testing.T) {
	f := newFakeDocker(t)
	// The daemon answers its version, and then fails to look for the image.
	f.write("build.sh", "")
	if err := os.WriteFile(filepath.Join(f.dir, "docker"), []byte("#!/bin/sh\n[ \"$1\" = version ] && exit 0\necho 'error during connect' >&2\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	b, _ := newBuilder(t, f)
	if got := b.State(context.Background()); got.State != NoDocker || !strings.Contains(got.Error, "error during connect") {
		t.Errorf("the state is %+v", got)
	}
}

func TestNoBuildWithNoUid(t *testing.T) {
	f := newFakeDocker(t)
	b := NewBuilder(context.Background(), Config{Docker: f.cli, UID: -1, GID: -1, Kit: fixture})
	for _, got := range []State{b.State(context.Background()), b.Build(context.Background())} {
		if got.State != Failed || !strings.Contains(got.Error, "no uid and gid") || got.ExitCode != nil {
			t.Errorf("the state is %+v", got)
		}
	}
	if b.Image() != "" || f.builds() != 0 {
		t.Errorf("the image is %q, and %d builds ran", b.Image(), f.builds())
	}
}

func TestTheOutputKeepsItsLastLines(t *testing.T) {
	f := newFakeDocker(t)
	long := strings.Repeat("я", maxLine)
	f.write("build.sh", fmt.Sprintf("i=0\nwhile [ $i -lt 250 ]; do echo \"line $i\" >&2; i=$((i+1)); done\necho '%s' >&2\nprintf 'last\\r\\nno line break' >&2\nexit 2\n", long))
	b, _ := newBuilder(t, f)
	b.Build(context.Background())
	got := until(t, b, is(Failed))
	if len(got.Output) != tailLines {
		t.Fatalf("the output keeps %d lines, want %d", len(got.Output), tailLines)
	}
	n := len(got.Output)
	if got.Output[0] != "line 53" || len(got.Output[n-3]) != maxLine || got.Output[n-2] != "last" || got.Output[n-1] != "no line break" {
		t.Errorf("the output is %q … %q", got.Output[0], got.Output[n-3:])
	}
	if got.Step != nil || got.Error != "docker build exited with 2" || *got.ExitCode != 2 {
		t.Errorf("the failure is %+v", got)
	}
}

func TestTheOldBuildersStepsAreSeen(t *testing.T) {
	f := newFakeDocker(t)
	f.write("build.sh", gated("Step 4/9 : RUN go", "", 0))
	b, _ := newBuilder(t, f)
	b.Build(context.Background())
	got := until(t, b, func(s State) bool { return s.Step != nil })
	if shown(got.Step) != (Step{N: 4, Of: 9, Name: "Go 1.27.5"}) {
		t.Errorf("the step is %+v", *got.Step)
	}
	f.write("go", "")
	until(t, b, is(Built))
}

// A step the marks do not name — one with no mark, one of a count other than the marks', one of a
// stage BuildKit names — is named by its instruction, as BuildKit writes it, cut short.
func TestAStepWithNoMarkIsNamedByItsInstruction(t *testing.T) {
	long := "RUN " + strings.Repeat("x", 100)
	for line, want := range map[string]Step{
		"#6 [2/9] RUN set -eu; rm -rf copilot": {N: 2, Of: 9, Name: "RUN set -eu; rm -rf copilot"},
		"#5 [2/3] RUN x":                       {N: 2, Of: 3, Name: "RUN x"},
		"#5 [build 3/9] COPY a /a":             {N: 3, Of: 9, Name: "COPY a /a"},
		"#5 [4/8] " + long:                     {N: 4, Of: 8, Name: long[:80] + "…"},
		"Step 5/7 : WORKDIR /w":                {N: 5, Of: 7, Name: "WORKDIR /w"},
	} {
		f := newFakeDocker(t)
		f.write("build.sh", gated(line, "", 0))
		b, _ := newBuilder(t, f)
		b.Build(context.Background())
		got := until(t, b, func(s State) bool { return s.Step != nil })
		if shown(got.Step) != want {
			t.Errorf("%s: the step is %+v, want %+v", line, shown(got.Step), want)
		}
		f.write("go", "")
		until(t, b, is(Built))
	}
}

// builders are the builders of the kits through the fake, their builds waited for at the test's end.
func builders(t *testing.T, f *fakeDocker) (context.Context, *Builders) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	bs := NewBuilders(ctx, Config{Docker: f.cli, UID: 1000, GID: 1000})
	t.Cleanup(func() {
		cancel()
		waiting, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if err := bs.Wait(waiting); err != nil {
			t.Error(err)
		}
	})
	return ctx, bs
}

// changedImage is the kit with another file in its image, and so another version.
func changedImage(kit kits.Kit, content string) kits.Kit {
	kit.Image.Files = append(slices.Clone(kit.Image.Files), kits.File{Path: "z", Content: []byte(content)})
	return kit
}

// The builders of the kits: each kit's image by its own builder, no kit failed, and a watch told of a
// change of its own kit's build alone.
func TestTheKitsHaveABuilderEach(t *testing.T) {
	f := newFakeDocker(t)
	other := fixture
	other.ID = "counters"
	ctx, bs := builders(t, f)
	if beads, counters := bs.Of(fixture), bs.Of(other); beads.Kit() != "beads" || counters.Kit() != "counters" || bs.Of(other) != counters {
		t.Fatal("the builders are not one for each kit")
	}
	if !strings.Contains(bs.Image(other), "-counters-") || bs.Image(fixture) == bs.Image(other) || bs.Image(kits.Kit{}) != "" {
		t.Errorf("the images are %q and %q", bs.Image(fixture), bs.Image(other))
	}
	if got := bs.State(ctx, fixture); got.State != NotBuilt || got.Image != bs.Image(fixture) {
		t.Errorf("the state of beads is %+v", got)
	}
	for _, got := range []State{bs.State(ctx, kits.Kit{}), bs.Build(ctx, kits.Kit{})} {
		if got.State != Failed || got.Error != "the image is of no kit" {
			t.Errorf("the state of no kit is %+v", got)
		}
	}
	changed, stop := bs.Watch("counters")
	beads, stopBeads := bs.Watch("beads")
	none, stopNone := bs.Watch("none")
	stopNone()
	f.write("build.sh", gated("#4 [1/9] FROM base", "", 0))
	if got := bs.Build(ctx, other); got.State != Building {
		t.Errorf("the build of counters began as %+v", got)
	}
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Error("the build of a kit was not told to the watcher of that kit")
	}
	stop()
	// The watchers of another kit, and of none, are not woken by it.
	select {
	case <-beads:
		t.Error("the build of counters woke the watcher of beads")
	case <-none:
		t.Error("the build of counters woke the watcher of no kit")
	case <-time.After(100 * time.Millisecond):
	}
	stopBeads()
	f.write("go", "")
	until(t, bs.Of(other), is(Built))
}

// A version of a kit is built by a builder of its own, from the bytes it was made of: a build goes on
// while another version is asked for and built, those who watch the kit are told of both, and the
// builder of an earlier version is forgotten once it does not build.
func TestAVersionOfAKitHasABuilderOfItsOwn(t *testing.T) {
	f := newFakeDocker(t)
	ctx, bs := builders(t, f)
	first, second := changedImage(fixture, "1"), changedImage(fixture, "2")
	if bs.Image(first) == bs.Image(second) {
		t.Fatalf("both versions have the image %s", bs.Image(first))
	}
	changed, stop := bs.Watch("beads")
	defer stop()
	f.write("build.sh", gated("#4 [1/9] FROM base", "", 0))
	building := bs.Of(first)
	if got := bs.Build(ctx, first); got.State != Building || got.Image != bs.Image(first) {
		t.Fatalf("the build of the first version began as %+v", got)
	}
	if got := bs.State(ctx, second); got.State != NotBuilt || got.Image != bs.Image(second) {
		t.Errorf("while the first version builds, the second is %+v", got)
	}
	if got := bs.State(ctx, first); got.State != Building || bs.Of(first) != building {
		t.Errorf("the build of the first version was lost to the second: %+v", got)
	}
	drain(changed)
	if got := bs.Build(ctx, second); got.State != Building || got.Image != bs.Image(second) {
		t.Errorf("the build of the second version began as %+v", got)
	}
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Error("the build of the second version was not told to the watcher of the kit")
	}
	f.write("go", "")
	until(t, building, is(Built))
	if err := bs.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	bs.State(ctx, changedImage(fixture, "3"))
	if n := len(bs.byKit["beads"].byVersion); n != 1 {
		t.Errorf("%d builders of the kit are kept, want that of the version asked for last", n)
	}
}

func drain(changed <-chan struct{}) {
	for {
		select {
		case <-changed:
		case <-time.After(200 * time.Millisecond):
			return
		}
	}
}

func TestTheBuildEndsWithGradus(t *testing.T) {
	f := newFakeDocker(t)
	f.write("build.sh", "trap 'echo interrupted > \"$dir/signal\"; exit 130' INT\necho '#4 [1/9] FROM base' >&2\nwhile :; do sleep 0.02; done\n")
	b, cancel := newBuilder(t, f)
	b.Build(context.Background())
	until(t, b, func(s State) bool { return s.Step != nil })
	cancel()
	waiting, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	if err := b.Wait(waiting); err != nil {
		t.Fatal(err)
	}
	if f.read("signal") != "interrupted\n" {
		t.Error("docker build was not interrupted")
	}
	got := b.State(context.Background())
	if got.State != Failed || got.Error != "the build was stopped: gradus stopped" {
		t.Errorf("the state is %+v", got)
	}
	if again := b.Build(context.Background()); again.State != Failed || again.Error != "gradus is stopping" {
		t.Errorf("a build after the stop gave %+v", again)
	}
}

func TestAWaitEndsWithItsContext(t *testing.T) {
	f := newFakeDocker(t)
	f.write("build.sh", gated("#4 [1/9] FROM base", "", 0))
	b, _ := newBuilder(t, f)
	if err := b.Wait(context.Background()); err != nil {
		t.Errorf("a wait with no build: %v", err)
	}
	b.Build(context.Background())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.Wait(ctx); err == nil {
		t.Error("a wait whose context ended waited for the build")
	}
	f.write("go", "")
	until(t, b, is(Built))
}

func TestADockerThatCannotStartFailsTheBuild(t *testing.T) {
	f := newFakeDocker(t)
	b, _ := newBuilder(t, f)
	if b.State(context.Background()).State != NotBuilt {
		t.Fatal("the fake does not answer")
	}
	// docker answers the probe, and is gone when the build starts.
	b.cli.Binary = filepath.Join(t.TempDir(), "gone")
	b.starting.Lock()
	run := newBuild(b.ctx)
	b.mu.Lock()
	b.last = run
	b.mu.Unlock()
	b.starting.Unlock()
	b.run(run)
	got := run.state(b.tag, b.kit.Image.Marks)
	if got.State != Failed || !strings.Contains(got.Error, "start docker build") || got.ExitCode != nil {
		t.Errorf("the state is %+v", got)
	}

	t.Setenv("PATH", t.TempDir())
	b.cli.Binary = ""
	run = newBuild(b.ctx)
	b.run(run)
	if got := run.state(b.tag, b.kit.Image.Marks); got.State != Failed || got.Error != docker.ErrNotFound.Error() {
		t.Errorf("the state is %+v", got)
	}
}

func TestAWatchStops(t *testing.T) {
	b := NewBuilder(context.Background(), Config{UID: 1000, GID: 1000, Kit: fixture})
	changed, stop := b.Watch()
	stop()
	b.shared.notify()
	select {
	case <-changed:
		t.Error("a watch stopped was told of a change")
	default:
	}
}

func TestLinesAreReadWhole(t *testing.T) {
	var got []string
	readLines(bytes.NewReader([]byte("a\n\nb\r\n"+strings.Repeat("x", 3*maxLine)+"\nc")), func(line string) { got = append(got, line) })
	if len(got) != 4 || got[0] != "a" || got[1] != "b" || len(got[2]) != maxLine || got[3] != "c" {
		t.Errorf("the lines are %d: %.20q", len(got), got)
	}
}

func TestTheErrorCutsTheCommandShort(t *testing.T) {
	command := "/bin/sh -c set -eu; " + strings.Repeat("я", 100)
	tail := []string{
		`#7 ERROR: process "` + command + `" did not complete successfully: exit code: 100`,
		"------",
		`ERROR: failed to build: failed to solve: process "` + command + `" did not complete successfully: exit code: 100`,
		" > [3/9] RUN set -eu",
	}
	want := `ERROR: failed to build: failed to solve: process "/bin/sh -c set -eu; ` + strings.Repeat("я", 40) + `…" did not complete successfully: exit code: 100`
	if got := lastError(tail, 1); got != want {
		t.Errorf("the error is\n%s\nwant\n%s", got, want)
	}
	if got := lastError(tail[:2], 1); !strings.HasPrefix(got, `ERROR: process "/bin/sh -c set -eu; яя`) || !strings.HasSuffix(got, `…" did not complete successfully: exit code: 100`) {
		t.Errorf("the vertex's error is %s", got)
	}
}

// A failed build ends with what its step wrote: the lines of the Dockerfile and the command, which Docker repeats
// after it, whole and up to three times, are taken off and cut short, or they alone would be the last lines the
// pages show and all that fits what the tutor is given.
func TestAFailedBuildEndsWithTheWordsOfItsStep(t *testing.T) {
	const short = "/bin/sh -c set -eu; ghcup install ghc"
	long := "/bin/sh -c set -eu; " + strings.Repeat("a", 2*maxLine)
	cut := "/bin/sh -c set -eu; " + strings.Repeat("a", shownCommand-20) + "…"
	for command, shown := range map[string]string{short: short, long: cut} {
		output := "#8 [5/9] RUN " + command[len("/bin/sh -c "):] + "\n" +
			"#8 9.1 [ Error ] ./configure exited with 1\n" +
			"#8 ERROR: process \"" + command + "\" did not complete successfully: exit code: 1\n" +
			"------\n" +
			" > [5/9] RUN " + command[len("/bin/sh -c "):] + ":\n" +
			"9.1 [ Error ] ./configure exited with 1\n" +
			"------\n" +
			"Dockerfile:73\n" +
			"--------------------\n" +
			"  72 |     # step: GHC\n" +
			"  73 | >>> RUN " + command + "\n" +
			"--------------------\n" +
			"ERROR: failed to build: failed to solve: process \"" + command + "\" did not complete successfully: exit code: 1\n"
		var tail []string
		readLines(strings.NewReader(output), func(line string) { tail = append(tail, line) })
		got := ownWords(tail)
		if len(got) != 8 || got[1] != "#8 9.1 [ Error ] ./configure exited with 1" || got[5] != "9.1 [ Error ] ./configure exited with 1" || got[6] != "------" {
			t.Fatalf("the output is kept as\n%s", strings.Join(got, "\n"))
		}
		for i, begins := range map[int]string{2: "#8 ERROR: process \"", 7: "ERROR: failed to build: failed to solve: process \""} {
			if !strings.HasPrefix(got[i], begins+shown) || len(got[i]) > len(begins)+len(cut)+60 {
				t.Errorf("the error is kept as %s", got[i])
			}
		}
		if !strings.HasPrefix(got[4], " > [5/9] RUN set -eu; ") || len(got[4]) > 120 {
			t.Errorf("the step is told again as %s", got[4])
		}
	}
	// Of what is not Docker's whole excerpt nothing is taken off, nor of what a step wrote like it.
	for _, tail := range [][]string{{"Dockerfile:1", "and no rule"}, {"#8 0.1 Dockerfile:1", "#8 0.1 --------------------", "ERROR: no"}} {
		if got := ownWords(tail); !slices.Equal(got, tail) {
			t.Errorf("%q is kept as %q", tail, got)
		}
	}
}

func TestABuildThatLeavesNoImageFailed(t *testing.T) {
	// A builder of buildx that is not Docker's own builds the image and keeps it to itself.
	f := newFakeDocker(t)
	f.write("build.sh", "echo '#12 [9/9] RUN set -eu' >&2\necho 'WARNING: No output specified with docker-container driver.' >&2\n")
	b, _ := newBuilder(t, f)
	b.Build(context.Background())
	got := until(t, b, is(Failed))
	if got.ExitCode == nil || *got.ExitCode != 0 || !strings.Contains(got.Error, "Docker holds no image "+b.Image()) {
		t.Errorf("a build that left no image is %+v", got)
	}
	if got.Step == nil || got.Step.N != 9 || got.Output[len(got.Output)-1] != "WARNING: No output specified with docker-container driver." {
		t.Errorf("its step and output are %+v, %q", got.Step, got.Output)
	}
}

func TestAStateAskedWhileABuildBeginsIsTheBuilds(t *testing.T) {
	f := newFakeDocker(t)
	f.write("build.sh", gated("#4 [1/9] FROM base", "", 0))
	// The first question of the daemon's version waits for the file answer; the others do not.
	script := f.read("docker")
	script = strings.Replace(script, "version)\n", "version)\n    if [ ! -f \"$dir/asked\" ]; then touch \"$dir/asked\"; while [ ! -f \"$dir/answer\" ]; do sleep 0.02; done; fi\n", 1)
	f.write("docker", script)
	if err := os.Chmod(filepath.Join(f.dir, "docker"), 0o700); err != nil {
		t.Fatal(err)
	}
	b, _ := newBuilder(t, f)
	asked := make(chan State, 1)
	go func() { asked <- b.State(context.Background()) }()
	for deadline := time.Now().Add(5 * time.Second); !f.exists("asked"); {
		if time.Now().After(deadline) {
			t.Fatal("the state did not ask the daemon")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := b.Build(context.Background()); got.State != Building {
		t.Fatalf("the build began as %+v", got)
	}
	f.write("answer", "")
	if got := <-asked; got.State != Building {
		t.Errorf("a state asked while the build began is %+v, want the build's", got)
	}
	f.write("go", "")
	until(t, b, is(Built))
}

func (f *fakeDocker) exists(name string) bool {
	_, err := os.Stat(filepath.Join(f.dir, name))
	return err == nil
}

func TestNoBuildForRoot(t *testing.T) {
	f := newFakeDocker(t)
	b := NewBuilder(context.Background(), Config{Docker: f.cli, UID: 0, GID: 0, Kit: fixture})
	for _, got := range []State{b.State(context.Background()), b.Build(context.Background())} {
		if got.State != Failed || !strings.Contains(got.Error, "start gradus as your own user") {
			t.Errorf("the state for root is %+v", got)
		}
	}
	if f.builds() != 0 {
		t.Error("an image was built for root")
	}
}
