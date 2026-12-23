//go:build docker

package image

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The tests with Docker build the image through gradus's own Builder on a machine whose daemon
// answers — `just ci-image`, in the dev container and in the job "Course image" of CI — and check
// a container of it as entry 35 runs one: no network, the learner's uid, no capability, no new
// privileges, a read-only root, the home and /tmp on a tmpfs, the cache on a named volume.

// buildTimeout is how long a build may take: from nothing, a pull of the base and every download.
const buildTimeout = 20 * time.Minute

var cli = docker.CLI{}

// run runs docker and gives what it wrote on stdout, trimmed.
func run(t *testing.T, args ...string) string {
	t.Helper()
	out, err := cli.Run(context.Background(), args...)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// buildFor builds the image of the kit for the uid and gid through a Builder, the image's tag taken
// off first, so that the build runs, from BuildKit's cache where there is one, and gives the builder.
func buildFor(t *testing.T, kit kits.Kit, uid, gid int) *Builder {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	t.Cleanup(cancel)
	b := NewBuilder(ctx, Config{Docker: cli, UID: uid, GID: gid, Kit: kit})
	if probe := cli.Probe(ctx); probe.Status != docker.OK {
		t.Fatalf("Docker does not answer: %s, %s", probe.Status, probe.Detail)
	}
	if exists, err := cli.ImageExists(ctx, b.Image()); err != nil {
		t.Fatal(err)
	} else if exists {
		run(t, "image", "rm", b.Image())
	}
	if got := b.State(ctx); got.State != NotBuilt {
		t.Fatalf("before the build the state is %+v", got)
	}
	if got := b.Build(ctx); got.State != Building {
		t.Fatalf("the build began as %+v", got)
	}
	changed, stop := b.Watch()
	defer stop()
	for {
		state := b.State(ctx)
		switch state.State {
		case Built:
			return b
		case Building:
		default:
			t.Fatalf("the build ended %s: %s\n%s", state.State, state.Error, strings.Join(state.Output, "\n"))
		}
		select {
		case <-changed:
		case <-ctx.Done():
			t.Fatalf("the build did not end in %v", buildTimeout)
		}
	}
}

func TestTheGoKitsImageBuildsAndHoldsWhatTheDecisionSays(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	kit := goKit(t)
	kittest.SkipUnlessChosen(t, kit)
	b := buildFor(t, kit, uid, gid)
	labelled(t, b.Image(), kit.ID)

	// BuildKit numbers the steps as the Dockerfile names them: built again, all from its cache, the
	// build says every step, [k/N] with its instruction.
	again := newBuild(b.ctx)
	b.run(again)
	if again.failed() {
		t.Fatalf("the build again failed: %s\n%s", again.err, strings.Join(again.tail, "\n"))
	}
	checkSteps(t, kit.Image.Marks, again.tail)

	ctr := container(t, b.Image(), uid, gid)
	// code-server, started by the image's own script, listens on its socket, the learner's alone.
	socket := inside(t, ctr, "i=0; while [ ! -S /run/ide/ide.sock ] && [ $i -lt 300 ]; do sleep 0.1; i=$((i+1)); done; stat -c '%A %u:%g' /run/ide/ide.sock")
	if want := "srw------- " + strconv.Itoa(uid) + ":" + strconv.Itoa(gid); socket != want {
		t.Errorf("the socket of code-server is %q, want %q", socket, want)
	}
	if got := inside(t, ctr, "id"); !strings.HasPrefix(got, "uid="+strconv.Itoa(uid)+"(coder) gid="+strconv.Itoa(gid)+"(coder)") {
		t.Errorf("id says %q, want coder with the learner's uid and gid", got)
	}
	inside(t, ctr, "gcc --version")
	if got := inside(t, ctr, "gopls version"); !strings.HasPrefix(got, "golang.org/x/tools/gopls v0.24.0") {
		t.Errorf("gopls version says %q", got)
	}
	if got := inside(t, ctr, "dlv version"); !strings.Contains(got, "\nVersion: 1.27.2") {
		t.Errorf("dlv version says %q", got)
	}
	if got := inside(t, ctr, "go version"); !strings.HasPrefix(got, "go version go1.27.5 linux/") {
		t.Errorf("go version says %q", got)
	}
	// The race detector catches a race: gcc and libc6-dev are there, and cgo with them.
	out, err := insideErr(ctr, "cd /workspace && go test -race -count=1 ./...")
	if err == nil || !strings.Contains(out, "WARNING: DATA RACE") || !strings.Contains(out, "FAIL") {
		t.Errorf("go test -race on a race gave %v:\n%s", err, out)
	}
	// What the image removes from its base.
	inside(t, ctr, "test ! -e /usr/lib/code-server/lib/vscode/extensions/copilot")
	inside(t, ctr, "test -z \"$(ls -d /usr/lib/code-server/lib/vscode/node_modules/@microsoft/copilot-sdk-linux-* 2>/dev/null)\"")
	inside(t, ctr, "test -d /usr/lib/code-server/lib/vscode/node_modules/@microsoft/copilot-sdk")
	inside(t, ctr, "test ! -e /etc/sudoers.d/nopasswd && test ! -e /usr/local/bin/fixuid")
	// The image itself, by a container of its own as root with Docker's default capabilities, so that
	// find reads every folder.
	if got := run(t, "run", "--rm", "--network", "none", "--user", "0:0", "--entrypoint", "find", b.Image(), "/", "-xdev", "-perm", "/6000", "-print"); got != "" {
		t.Errorf("set-uid or set-gid files are left:\n%s", got)
	}
	inside(t, ctr, "test -d /usr/lib/gradus-ide/extensions/golang.go-0.58.0 && test ! -w /usr/lib/gradus-ide/extensions")
	inside(t, ctr, "test -r /etc/gradus-ide/settings.json && test -x /etc/gradus-ide/start.sh && test ! -w /etc/gradus-ide/config.yaml")
	if got := inside(t, ctr, "stat -c %u:%g /cache"); got != strconv.Itoa(uid)+":"+strconv.Itoa(gid) {
		t.Errorf("the volume of the cache is %s's, want the learner's", got)
	}
	if got := inside(t, ctr, `echo "$GOPROXY $GOTOOLCHAIN $GOCACHE $EXTENSIONS_GALLERY"`); got != `off local /cache/go-build {"serviceUrl":""}` {
		t.Errorf("the environment is %q", got)
	}
}

func TestTheImageTakesAnotherUid(t *testing.T) {
	kittest.SkipUnlessChosen(t, goKit(t))
	// 20 is macOS's group staff, and dialout in Debian.
	b := buildFor(t, goKit(t), 1234, 20)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "image", "rm", b.Image()) })
	ctr := container(t, b.Image(), 1234, 20)
	if got := inside(t, ctr, "id -un; id -u; id -g; stat -c %u:%g /cache"); got != "coder\n1234\n20\n1234:20" {
		t.Errorf("the user is\n%s\nwant coder, 1234, 20 and the cache theirs", got)
	}
}

// checkSteps checks that the steps BuildKit said, [k/N], are as many as the marks of the
// Dockerfile count, each said: so a step is named by its mark.
func checkSteps(t *testing.T, marks []string, output []string) {
	t.Helper()
	step := regexp.MustCompile(`^#\d+ \[(\d+)/(\d+)\] `)
	seen := map[int]bool{}
	for _, line := range output {
		m := step.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		k, _ := strconv.Atoi(m[1])
		of, _ := strconv.Atoi(m[2])
		if of != len(marks) || k < 1 || k > of {
			t.Errorf("BuildKit says %q, and the Dockerfile has %d steps", line, len(marks))
		}
		seen[k] = true
	}
	if len(seen) != len(marks) {
		t.Errorf("BuildKit said %d steps of %d:\n%s", len(seen), len(marks), strings.Join(output, "\n"))
	}
}

// labelled checks the labels of the image: gradus's, and its kit's.
func labelled(t *testing.T, image, kit string) {
	t.Helper()
	if label := run(t, "image", "inspect", "--format", `{{index .Config.Labels "io.gradus.image"}} {{index .Config.Labels "io.gradus.kit"}}`, image); label != "course "+kit {
		t.Errorf("the image's labels are %q", label)
	}
}

// The image of a kit of which gradus requires nothing — the kit of the tests, its one program and a
// file on scratch, no shell — builds in two stages, labelled, with its tag of the kit; an image
// another kit's builder holds is not taken for it. BuildKit counts the steps of each stage apart,
// so the card of its build names a step by BuildKit's own line, as the tests of build.go hold.
func TestTheImageOfAKitOfNoShellBuilds(t *testing.T) {
	at := slices.IndexFunc(kittest.Kits(t), func(kit kits.Kit) bool { return kit.ID == kittest.ID })
	kit := kittest.Kits(t)[at]
	uid, gid := os.Getuid(), os.Getgid()
	b := buildFor(t, kit, uid, gid)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "image", "rm", b.Image()) })
	labelled(t, b.Image(), kit.ID)
	if !strings.Contains(b.Image(), "-"+kit.ID+"-") {
		t.Errorf("the image is %s, of no kit", b.Image())
	}
	again := newBuild(b.ctx)
	b.run(again)
	if again.failed() {
		t.Fatalf("the build again failed: %s\n%s", again.err, strings.Join(again.tail, "\n"))
	}
	if got := run(t, "image", "inspect", "--format", "{{.Config.WorkingDir}}", b.Image()); got != "/abacus" {
		t.Errorf("the image's folder is %q", got)
	}
	// Its program runs, and there is no shell.
	if got := run(t, "run", "--rm", "--network", "none", "--user", strconv.Itoa(uid)+":"+strconv.Itoa(gid), b.Image(), "abacus", "count", "."); got != "beads.txt: 0" {
		t.Errorf("abacus count says %q", got)
	}
	if out, err := cli.Run(context.Background(), "run", "--rm", "--network", "none", b.Image(), "sh", "-c", "true"); err == nil {
		t.Errorf("the image has a shell: %s", out)
	}
}

// container starts a container of the image as the course's runs (entry 35) — by the image's own
// entrypoint, code-server, with no network, the learner's uid, no capability, a read-only root, the
// home, /tmp and the folder of the socket on a tmpfs —, with a fixture of a race as its workspace/
// and a new volume of the cache, removed with it, and gives its name.
func container(t *testing.T, image string, uid, gid int) string {
	t.Helper()
	workspace := t.TempDir()
	for name, content := range map[string]string{
		"go.mod": "module race\n\ngo 1.27\n",
		"race_test.go": `package race

import (
	"sync"
	"testing"
)

func TestCounter(t *testing.T) {
	var n int
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n++
		}()
	}
	wg.Wait()
	_ = n
}
`,
	} {
		if err := os.WriteFile(filepath.Join(workspace, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The folder is the test's; the container's user is to read it as the learner reads theirs.
	if err := os.Chmod(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)
	volume := "gradus-test-cache-" + suffix
	name := "gradus-test-" + suffix
	user := strconv.Itoa(uid) + ":" + strconv.Itoa(gid)
	run(t, "volume", "create", volume)
	t.Cleanup(func() {
		_, _ = cli.Run(context.Background(), "rm", "-f", name)
		_, _ = cli.Run(context.Background(), "volume", "rm", volume)
	})
	run(t, "run", "-d", "--name", name,
		"--network", "none", "--user", user, "--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--read-only",
		"--tmpfs", "/home/coder:rw,nosuid,nodev,size=256m,uid="+strconv.Itoa(uid)+",gid="+strconv.Itoa(gid)+",mode=0700",
		"--tmpfs", "/tmp:rw,exec,nosuid,nodev,size=1g,mode=1777",
		"--tmpfs", "/run/ide:rw,nosuid,nodev,uid="+strconv.Itoa(uid)+",gid="+strconv.Itoa(gid)+",mode=0700",
		"-v", workspace+":/workspace:ro", "-v", volume+":/cache",
		image)
	return name
}

// inside runs the shell's command in the container, with the options of docker exec, and gives
// what it wrote, trimmed; one that fails
// fails the test.
func inside(t *testing.T, ctr, command string, options ...string) string {
	t.Helper()
	out, err := insideErr(ctr, command, options...)
	if err != nil {
		t.Fatalf("%s: %v\n%s", command, err, out)
	}
	return out
}

func insideErr(ctr, command string, options ...string) (string, error) {
	args := append(append([]string{"exec"}, options...), ctr, "sh", "-c", command)
	cmd, err := cli.Command(context.Background(), nil, args...)
	if err != nil {
		return "", err
	}
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// child builds an image of its own from the image, with a label that tells it apart, under the
// tag, and removes the tag once the test ends.
func child(t *testing.T, image, tag string) {
	t.Helper()
	cmd, err := cli.Command(context.Background(), []string{"DOCKER_BUILDKIT=1"}, "build", "--quiet", "--tag", tag, "-")
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdin = strings.NewReader("FROM " + image + "\nLABEL io.gradus.test=" + tag + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the image %s: %v\n%s", tag, err, out)
	}
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "image", "rm", tag) })
}

// A build that ended well removes the tags of the kit's earlier versions for the learner (entry
// 41), and leaves a tag of another name on the same image, with the image, and an image a container
// was made of.
func TestABuildRemovesTheKitsEarlierImages(t *testing.T) {
	at := slices.IndexFunc(kittest.Kits(t), func(kit kits.Kit) bool { return kit.ID == kittest.ID })
	kit := kittest.Kits(t)[at]
	uid, gid := os.Getuid(), os.Getgid()
	b := buildFor(t, kit, uid, gid)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "image", "rm", b.Image()) })
	// The first build removes what it finds of earlier versions: the images below come after.
	if err := b.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	earlier := Repository + ":" + strconv.Itoa(uid) + "-" + strconv.Itoa(gid) + "-" + kit.ID + "-000000000000"
	used := Repository + ":" + strconv.Itoa(uid) + "-" + strconv.Itoa(gid) + "-" + kit.ID + "-111111111111"
	foreign := "gradus-test-keep:" + strconv.FormatInt(time.Now().UnixNano(), 36)
	child(t, b.Image(), earlier)
	child(t, b.Image(), used)
	run(t, "tag", earlier, foreign)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "image", "rm", foreign) })
	ctr := run(t, "create", "--network", "none", used, "abacus", "count", ".")
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "-f", ctr) })

	b = buildFor(t, kit, uid, gid)
	waiting, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := b.Wait(waiting); err != nil {
		t.Fatal(err)
	}
	for image, want := range map[string]bool{earlier: false, used: true, foreign: true, b.Image(): true} {
		if exists, err := cli.ImageExists(context.Background(), image); err != nil {
			t.Fatal(err)
		} else if exists != want {
			t.Errorf("the image %s is there: %v, want %v", image, exists, want)
		}
	}
	if label := run(t, "image", "inspect", "--format", `{{index .Config.Labels "io.gradus.test"}}`, foreign); label != earlier {
		t.Errorf("the image of the tag of another name is that of %q", label)
	}
}

// A build that ended well removes the images and the volume of the cache of a kit the binary once had, and
// none of a kit it does not know. The ids are of this run alone.
func TestABuildRemovesWhatARetiredKitLeft(t *testing.T) {
	at := slices.IndexFunc(kittest.Kits(t), func(kit kits.Kit) bool { return kit.ID == kittest.ID })
	kit := kittest.Kits(t)[at]
	uid, gid := os.Getuid(), os.Getgid()
	b := buildFor(t, kit, uid, gid)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "image", "rm", b.Image()) })
	now := strconv.FormatInt(time.Now().UnixNano(), 36)
	retired, unknown := kits.Kit{ID: "retired-" + now}, kits.Kit{ID: "unknown-" + now}
	there := func(kit kits.Kit) (image, volume bool) {
		t.Helper()
		tag, err := Tag(uid, gid, kit, "000000000000")
		if err != nil {
			t.Fatal(err)
		}
		if image, err = cli.ImageExists(context.Background(), tag); err != nil {
			t.Fatal(err)
		}
		return image, run(t, "volume", "ls", "--quiet", "--filter", "name="+CacheVolume(uid, kit)) != ""
	}
	for _, kit := range []kits.Kit{retired, unknown} {
		tag, err := Tag(uid, gid, kit, "000000000000")
		if err != nil {
			t.Fatal(err)
		}
		child(t, b.Image(), tag)
		run(t, "volume", "create", CacheVolume(uid, kit))
		t.Cleanup(func() { _, _ = cli.Run(context.Background(), "volume", "rm", CacheVolume(uid, kit)) })
	}
	run(t, "image", "rm", b.Image())

	ctx, cancel := context.WithTimeout(context.Background(), buildTimeout)
	defer cancel()
	bs := NewBuilders(ctx, Config{Docker: cli, UID: uid, GID: gid, Retired: []string{retired.ID}})
	if got := bs.Build(ctx, kit); got.State != Building {
		t.Fatalf("the build began as %+v", got)
	}
	if err := bs.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if got := bs.State(ctx, kit); got.State != Built {
		t.Fatalf("the build ended as %+v", got)
	}
	if image, volume := there(retired); image || volume {
		t.Errorf("of the retired kit the image is there: %v, the volume: %v", image, volume)
	}
	if image, volume := there(unknown); !image || !volume {
		t.Errorf("of the kit gradus does not know the image is there: %v, the volume: %v", image, volume)
	}
}
