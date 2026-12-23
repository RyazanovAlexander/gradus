//go:build unix

package example

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/disk"
	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// dockerScript is a docker with no daemon: it holds the images whose tags the file images lists, and a
// build adds its own there, once the file hold is gone; or fails, while fail is there. It does not answer
// while the file silent is there. A removal writes itself into the file removals, with what the file look,
// a script, says as it is asked for, and fails with what the file refuses holds.
const dockerScript = `dir='%s'
[ -f "$dir/silent" ] && { echo "Cannot connect to the Docker daemon" >&2; exit 1; }
case "$1 $2" in
"image rm"|"volume rm")
    echo "$* $(. "$dir/look" 2>/dev/null)" >> "$dir/removals"
    [ -f "$dir/refuses" ] && { cat "$dir/refuses" >&2; exit 1; }
    [ "$1" = image ] && { grep -vxF "$3" "$dir/images" > "$dir/rest"; mv "$dir/rest" "$dir/images"; } ;;
"version "*) echo 1 ;;
"image inspect") grep -qxF "$5" "$dir/images" 2>/dev/null || { echo "Error: No such image: $5" >&2; exit 1; } ;;
"image ls") cat "$dir/images" 2>/dev/null ;;
"build "*)
    cat > /dev/null
    while [ -f "$dir/hold" ]; do sleep 0.02; done
    [ -f "$dir/fail" ] && exit 1
    prev=; for a in "$@"; do [ "$prev" = --tag ] && echo "$a" >> "$dir/images"; prev="$a"; done ;;
esac
exit 0
`

// ran is an example the containers were asked to run, and what they answer.
type ran struct {
	kit       kits.Kit
	workspace string
	dir       string
	argv      []string
	limit     time.Duration
	files     map[string]string
}

// containers answer an example as answer says, or, with none, that it passed; and keep what they ran.
type containers struct {
	t      *testing.T
	answer func(ctx context.Context) (container.Result, error)

	mu  sync.Mutex
	ran []ran
	// calls are the removals and the wakes asked for, in their order, and remove answers a removal.
	calls  []string
	remove func(ctx context.Context) error
}

func (c *containers) Example(ctx context.Context, kit kits.Kit, workspace, dir string, argv []string, limit time.Duration) (container.Result, error) {
	r := ran{kit: kit, workspace: workspace, dir: dir, argv: argv, limit: limit, files: map[string]string{}}
	err := filepath.WalkDir(workspace, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		at, _ := filepath.Rel(workspace, path)
		r.files[fmt.Sprintf("%s %o", filepath.ToSlash(at), info.Mode().Perm())] = string(content)
		return err
	})
	if err != nil {
		c.t.Error(err)
	}
	c.mu.Lock()
	c.ran = append(c.ran, r)
	answer := c.answer
	c.mu.Unlock()
	if answer == nil {
		return container.Result{Output: "ok\n"}, nil
	}
	return answer(ctx)
}

func (c *containers) RemoveKit(ctx context.Context, id string) error {
	c.mu.Lock()
	c.calls = append(c.calls, "remove "+id)
	remove := c.remove
	c.mu.Unlock()
	if remove == nil {
		return nil
	}
	return remove(ctx)
}

func (c *containers) Wake() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, "wake")
}

func (c *containers) answers(answer func(ctx context.Context) (container.Result, error)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.answer = answer
}

func (c *containers) all() []ran {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.ran)
}

// bench is a gradus with a kit of the learner's own, own-haskell, confirmed.
type bench struct {
	t          *testing.T
	courses    string
	docker     string
	registry   *kits.Registry
	env        *Environment
	containers *containers
	quit       context.CancelFunc
}

const ownID = "own-haskell"

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, courses: filepath.Join(t.TempDir(), "courses"), docker: t.TempDir(), containers: &containers{t: t}}
	kittest.PutOwn(t, kits.OwnFolder(b.courses), "haskell")
	b.put("docker", "#!/bin/sh\nexec sh '"+b.docker+"/docker.sh' \"$@\"\n")
	b.put("docker.sh", fmt.Sprintf(dockerScript, b.docker))
	b.registry = kits.NewRegistry(kittest.Kits(t), kits.OwnFolder(b.courses))
	b.start()
	return b
}

// start starts a gradus over the folder of courses.
func (b *bench) start() {
	b.t.Helper()
	ctx, quit := context.WithCancel(context.Background())
	b.quit = quit
	cli := docker.CLI{Binary: filepath.Join(b.docker, "docker"), Environ: func() []string { return []string{"PATH=" + os.Getenv("PATH")} }}
	images := image.NewBuilders(ctx, image.Config{Docker: cli, UID: 1000, GID: 1000, Built: b.registry.Built,
		Gone: func(kit kits.Kit) bool { return b.registry.Now().Named(kit.ID).Standing == kits.Gone }})
	b.env = New(ctx, images, b.registry, b.courses)
	b.env.Execute(b.containers)
	env := b.env
	b.t.Cleanup(func() {
		quit()
		b.wait(env)
		if _, err := os.Stat(filepath.Join(b.courses, examplesFolder)); !errors.Is(err, fs.ErrNotExist) {
			b.t.Errorf("the folder of the examples is left: %v", err)
		}
	})
}

func (b *bench) wait(env *Environment) {
	b.t.Helper()
	ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
	defer done()
	if err := env.Wait(ctx); err != nil {
		b.t.Error(err)
	}
}

func (b *bench) put(name, content string) {
	b.t.Helper()
	if err := os.WriteFile(filepath.Join(b.docker, name), []byte(content), 0o700); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) drop(name string) {
	b.t.Helper()
	if err := os.Remove(filepath.Join(b.docker, name)); err != nil {
		b.t.Fatal(err)
	}
}

// confirm confirms the kit as its files are, after the line is added to the file at path, if one is.
func (b *bench) confirm(path, line string) kits.Kit {
	b.t.Helper()
	if path != "" {
		at := filepath.Join(kits.OwnFolder(b.courses), "haskell", path)
		content, err := os.ReadFile(at)
		if err != nil {
			b.t.Fatal(err)
		}
		if err := os.WriteFile(at, append(content, line+"\n"...), 0o600); err != nil {
			b.t.Fatal(err)
		}
	}
	own, _ := b.registry.Now().OwnKit(ownID)
	kit, err := b.registry.Confirm(ownID, own.Hash)
	if err != nil {
		b.t.Fatal(err)
	}
	return kit
}

// now is the kit as the registry gives it.
func (b *bench) now() kits.Kit { return b.registry.Now().Named(ownID).Kit }

// until waits, as a page does, until the example of the kit is what the test says, and gives it.
func (b *bench) until(what string, is func(*State) bool) *State {
	b.t.Helper()
	changed, stop := b.env.Watch(ownID)
	defer stop()
	deadline := time.After(10 * time.Second)
	for {
		state := b.env.Example(b.now())
		if is(state) {
			return state
		}
		select {
		case <-changed:
		case <-time.After(100 * time.Millisecond):
		case <-deadline:
			b.t.Fatalf("the example is %+v, want %s", state, what)
		}
	}
}

func (b *bench) ends(as string) *State {
	b.t.Helper()
	return b.until(as, func(s *State) bool { return s != nil && s.State == as })
}

// held is an answer that waits until it is let go, or the example is given up.
func held() (answer func(ctx context.Context) (container.Result, error), let func()) {
	hold := make(chan struct{})
	return func(ctx context.Context) (container.Result, error) {
		select {
		case <-hold:
			return container.Result{Output: "held\n"}, nil
		case <-ctx.Done():
			return container.Result{}, ctx.Err()
		}
	}, sync.OnceFunc(func() { close(hold) })
}

// Once the image is built the example runs, its files executable in a lesson's folder of a folder that
// goes with it, and whoever sees the image built sees the example run or ended; how it ended is kept in
// the mark, and what it wrote while gradus runs. The kit asked for again, nothing runs again.
func TestTheExampleRunsOnceTheImageIsBuilt(t *testing.T) {
	b := newBench(t)
	kit := b.confirm("", "")
	if got := b.env.Example(kit); got != nil {
		t.Fatalf("before the build the example is %+v", got)
	}
	answer, let := held()
	b.containers.answers(answer)
	if got := b.env.Build(t.Context(), kit); got.State != image.Building {
		t.Fatalf("the build began as %+v", got)
	}
	for b.env.State(t.Context(), kit).State != image.Built {
		time.Sleep(10 * time.Millisecond)
	}
	if got := b.env.Example(b.now()); got == nil || got.State != Running || got.StartedAt == nil {
		t.Fatalf("with the image built the example is %+v", got)
	}
	if _, runs := b.env.RunExample(t.Context(), b.now()); !runs {
		t.Error("an example under way does not run")
	}
	let()
	got := b.ends(string(kits.Passed))
	if !slices.Equal(got.Output, []string{"held"}) || got.At == nil || got.Code != nil {
		t.Errorf("the example ended %+v", got)
	}
	marked := b.now().Checked
	if marked == nil || marked.Outcome != kits.Passed || !marked.At.Equal(*got.At) {
		t.Errorf("the mark is %+v", marked)
	}

	all := b.containers.all()
	if len(all) != 1 {
		t.Fatalf("%d examples ran", len(all))
	}
	r := all[0]
	if !r.kit.Is(kit) || r.dir != "example" || !slices.Equal(r.argv, kit.Commands.Example) || r.limit != kit.Commands.Limit || !filepath.IsAbs(r.workspace) ||
		filepath.Dir(r.workspace) != filepath.Join(b.courses, ".examples") || len(r.files) != 1 || !strings.Contains(r.files["example/sums.txt 755"], "=") {
		t.Errorf("what ran is %+v", r)
	}

	// The image there and the example run, a build asked for again runs nothing.
	b.env.Build(t.Context(), b.now())
	b.quit()
	b.wait(b.env)
	if len(b.containers.all()) != 1 {
		t.Error("the example ran again")
	}
	// Another gradus knows how it ended, not what it wrote.
	b.start()
	if got := b.env.Example(b.now()); got == nil || got.State != string(kits.Passed) || got.Output != nil || !got.At.Equal(marked.At) {
		t.Errorf("another gradus says %+v", got)
	}
}

func TestHowTheExampleOfAKitEnds(t *testing.T) {
	crash := func(state image.State) error { return &container.NotReadyError{State: state} }
	seven := 7
	for name, c := range map[string]struct {
		res   container.Result
		err   error
		want  State
		quiet bool
	}{
		"another code":    {res: container.Result{Code: 3, Output: "a\n\nb \xff\r\n"}, want: State{State: "failed", Output: []string{"a", "b �"}}},
		"the limit":       {res: container.Result{Code: -1, TimedOut: true, Output: "slow"}, want: State{State: "timeout", Output: []string{"slow"}}},
		"a crash":         {err: crash(image.State{State: container.Crashed, ExitCode: &seven, Error: "it ended", Output: []string{"", "log"}}), want: State{State: "no-start", Code: &seven, Error: "it ended", Output: []string{"log"}}},
		"no Docker":       {err: crash(image.State{State: image.NoDocker, Error: "no daemon"}), want: State{State: Unknown, Error: "no daemon"}, quiet: true},
		"a rootless one":  {err: crash(image.State{State: image.Unsupported, Error: "Docker here is rootless", Cause: docker.CauseRootless}), want: State{State: Unknown, Error: "Docker here is rootless"}, quiet: true},
		"no limits":       {err: crash(image.State{State: container.NoLimits, Error: "Docker cannot limit", Lacks: []string{"memory"}}), want: State{State: Unknown, Error: "Docker cannot limit"}, quiet: true},
		"Docker refused":  {err: errors.New("docker exec did not run"), want: State{State: Unknown, Error: "docker exec did not run"}, quiet: true},
		"nothing written": {want: State{State: "passed", Output: []string{}}},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			kit := b.confirm("", "")
			b.containers.answers(func(context.Context) (container.Result, error) { return c.res, c.err })
			b.env.Build(t.Context(), kit)
			got := b.ends(c.want.State)
			if c.want.State == "failed" {
				c.want.Code = &c.res.Code
			}
			if !slices.Equal(got.Output, c.want.Output) || !c.quiet && got.Output == nil || got.Error != c.want.Error || (got.Code == nil) != (c.want.Code == nil) || got.Code != nil && *got.Code != *c.want.Code {
				t.Errorf("it ended %+v, want %+v", got, c.want)
			}
			if marked := b.now().Checked; (marked == nil) != c.quiet || marked != nil && string(marked.Outcome) != c.want.State {
				t.Errorf("the mark is %+v", marked)
			}
			// Asked for again, it runs again.
			b.containers.answers(nil)
			if _, runs := b.env.RunExample(t.Context(), b.now()); !runs {
				t.Error("it does not run again")
			}
			b.until("passed again", func(s *State) bool { return s != nil && s.State == "passed" && slices.Equal(s.Output, []string{"ok"}) })
		})
	}
}

// A version confirmed while the example of another runs gives that one up, which is told of nobody, and
// has its own run once its image is there; also a version whose image is the one before's, and one put
// back whose example had not run.
func TestAnotherVersionConfirmedWhileTheExampleRuns(t *testing.T) {
	for name, path := range map[string]string{"another image": "image/Dockerfile", "the same image": "prompt.md"} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			first := b.confirm("", "")
			answer, _ := held()
			b.containers.answers(answer)
			b.env.Build(t.Context(), first)
			for len(b.containers.all()) != 1 {
				time.Sleep(10 * time.Millisecond)
			}
			second := b.confirm(path, "# more")
			b.containers.answers(nil)
			b.env.Build(t.Context(), second)
			b.ends(string(kits.Passed))
			all := b.containers.all()
			if len(all) != 2 || !all[1].kit.Is(second) {
				t.Fatalf("what ran is %+v", all)
			}
			if got := b.env.Example(first); got != nil {
				t.Errorf("the example of the version before is %+v", got)
			}
		})
	}
}

// Whoever asks with a version taken before another was confirmed neither runs it nor ends the run of the
// other.
func TestARequestOfAVersionNoMoreConfirmed(t *testing.T) {
	b := newBench(t)
	b.env.Build(t.Context(), b.confirm("", ""))
	b.ends(string(kits.Passed))
	first := b.now()
	second := b.confirm("prompt.md", "More.")
	answer, let := held()
	b.containers.answers(answer)
	b.env.Build(t.Context(), second)
	b.ends(Running)
	if _, runs := b.env.RunExample(t.Context(), first); runs {
		t.Error("the example of the version before runs")
	}
	b.env.Build(t.Context(), first)
	let()
	if got := b.ends(string(kits.Passed)); !slices.Equal(got.Output, []string{"held"}) {
		t.Errorf("the example of the version confirmed ended %+v", got)
	}
	if all := b.containers.all(); len(all) != 2 || !all[1].kit.Is(second) {
		t.Errorf("what ran is %+v", all)
	}
}

// Whoever watches the kit is told when its example begins, not only when it ends.
func TestThoseWhoWatchAreToldThatTheExampleBegins(t *testing.T) {
	b := newBench(t)
	b.env.Build(t.Context(), b.confirm("", ""))
	b.ends(string(kits.Passed))
	b.quit()
	b.wait(b.env)
	b.start()
	answer, _ := held()
	b.containers.answers(answer)
	changed, stop := b.env.Watch(ownID)
	defer stop()
	if _, runs := b.env.RunExample(t.Context(), b.now()); !runs {
		t.Fatal("the example does not run")
	}
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Fatal("nobody is told that the example began")
	}
	if got := b.env.Example(b.now()); got == nil || got.State != Running {
		t.Errorf("the example is %+v", got)
	}
}

// The builder of an image two versions share runs the example of the one the learner confirmed last.
func TestTheVersionConfirmedWhileItsImageIsBuilt(t *testing.T) {
	b := newBench(t)
	first := b.confirm("", "")
	b.put("hold", "")
	b.env.Build(t.Context(), first)
	second := b.confirm("prompt.md", "More.")
	if got := b.env.Build(t.Context(), second); got.State != image.Building {
		t.Fatalf("the build is %+v", got)
	}
	b.drop("hold")
	b.ends(string(kits.Passed))
	if all := b.containers.all(); len(all) != 1 || !all[0].kit.Is(second) {
		t.Errorf("what ran is %+v", all)
	}
}

// Nothing runs of a kit of the binary, of one not confirmed, with no image, or whose build failed.
func TestWhereNoExampleRuns(t *testing.T) {
	b := newBench(t)
	binary := kittest.Kits(t)[0]
	b.env.Build(t.Context(), binary)
	for b.env.State(t.Context(), binary).State != image.Built {
		time.Sleep(10 * time.Millisecond)
	}
	if _, runs := b.env.RunExample(t.Context(), binary); runs || b.env.Example(binary) != nil {
		t.Error("the example of a kit of the binary runs")
	}
	kit := b.confirm("", "")
	if state, runs := b.env.RunExample(t.Context(), kit); runs || state.State != image.NotBuilt {
		t.Errorf("with no image the example runs: %+v", state)
	}
	b.put("fail", "")
	b.env.Build(t.Context(), kit)
	for b.env.State(t.Context(), kit).State == image.Building {
		time.Sleep(10 * time.Millisecond)
	}
	b.drop("fail")
	b.put("hold", "")
	b.env.Build(t.Context(), kit)
	// A file changed meanwhile: the kit is no more one that may run.
	at := filepath.Join(kits.OwnFolder(b.courses), "haskell", "prompt.md")
	if err := os.WriteFile(at, []byte("Another.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.drop("hold")
	for b.env.State(t.Context(), kit).State != image.Built {
		time.Sleep(10 * time.Millisecond)
	}
	unconfirmed := kit
	unconfirmed.Confirmed = ""
	if _, runs := b.env.RunExample(t.Context(), unconfirmed); runs {
		t.Error("the example of a kit not confirmed runs")
	}
	b.quit()
	b.wait(b.env)
	if _, runs := b.env.RunExample(t.Context(), kit); runs || len(b.containers.all()) != 0 {
		t.Errorf("what ran is %+v", b.containers.all())
	}
}

// gradus stopped, the example is given up, its folder goes, and nothing is written of it.
func TestGradusStopsWhileTheExampleRuns(t *testing.T) {
	b := newBench(t)
	kit := b.confirm("", "")
	answer, _ := held()
	b.containers.answers(answer)
	b.env.Build(t.Context(), kit)
	for len(b.containers.all()) != 1 {
		time.Sleep(10 * time.Millisecond)
	}
	b.quit()
	b.wait(b.env)
	if b.now().Checked != nil || b.env.Example(b.now()) != nil {
		t.Errorf("the example given up is %+v", b.env.Example(b.now()))
	}
	// An example that does not end is said so.
	stuck := &Environment{Builders: b.env.Builders, byKit: map[string]*run{}}
	stuck.running.Add(1)
	defer stuck.running.Done()
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if err := stuck.Wait(ended); err == nil || !strings.Contains(err.Error(), "the examples of the kits did not end") {
		t.Errorf("a wait that ends before: %v", err)
	}
}

// The mark cannot be written: the example has ended all the same, for this gradus.
func TestAnOutcomeThatCannotBeKept(t *testing.T) {
	b := newBench(t)
	kit := b.confirm("", "")
	var logged string
	b.env.logf = func(format string, args ...any) { logged += fmt.Sprintf(format, args...) }
	b.containers.answers(func(context.Context) (container.Result, error) {
		return container.Result{}, os.WriteFile(filepath.Join(b.courses, kits.MarksFile), []byte("{"), 0o600)
	})
	b.env.Build(t.Context(), kit)
	b.quit = func() {}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if s := b.env.Example(kit); s != nil && s.State != Running {
			break
		}
	}
	if s := b.env.Example(kit); s == nil || s.State != "passed" || !strings.Contains(logged, "how the example of the kit own-haskell ended is not kept") {
		t.Errorf("the example is %+v, the log %q", s, logged)
	}
}

// What another gradus over the folder wrote since is the later.
func TestAnotherGradusRanTheExampleLater(t *testing.T) {
	b := newBench(t)
	b.env.Build(t.Context(), b.confirm("", ""))
	b.ends("passed")
	if err := b.registry.Checked(b.now(), kits.Checked{Outcome: kits.TimedOut, At: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if got := b.env.Example(b.now()); got.State != "timeout" || got.Output != nil {
		t.Errorf("the example is %+v", got)
	}
}

// A gradus removes the folders of the runs of one that was killed, never those of one that lives.
func TestTheFoldersAGradusKilledLeft(t *testing.T) {
	b := newBench(t)
	of := place{courses: b.courses}
	folder, remove, err := of.put([]kits.File{{Path: "example/deep/er/x", Content: []byte("x")}, {Path: "kit.yaml", Content: []byte("y")}})
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Dir(folder)); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("the folder of the examples is %v, %v", info.Mode(), err)
	}
	dead := filepath.Join(b.courses, examplesFolder, "DEAD", "example")
	if err := os.MkdirAll(dead, 0o700); err != nil {
		t.Fatal(err)
	}
	// Its command made a folder nobody may write in.
	if err := os.WriteFile(filepath.Join(dead, "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dead, 0o500); err != nil {
		t.Fatal(err)
	}
	b.start()
	if _, err := os.Stat(filepath.Dir(dead)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder of a gradus killed is left: %v", err)
	}
	if content, err := os.ReadFile(filepath.Join(folder, "example", "deep", "er", "x")); err != nil || string(content) != "x" {
		t.Errorf("the folder of a gradus that lives: %q, %v", content, err)
	}
	if _, err := os.Stat(filepath.Join(folder, "kit.yaml")); !errors.Is(err, fs.ErrNotExist) {
		t.Error("a file of the kit beside its example is in the folder")
	}
	if err := remove(); err != nil {
		t.Error(err)
	}
	if listed, err := course.NewStore(b.courses).List(); err != nil || len(listed) != 0 {
		t.Errorf("the courses are %v, %v", listed, err)
	}
	unlock, free := disk.LockFolder(b.courses, false)
	unlock()
	if !free {
		t.Error("the folder of courses is held")
	}
	if err := (place{courses: filepath.Join(b.courses, "none")}).sweep(); err != nil {
		t.Error(err)
	}
	if _, _, err := (place{courses: filepath.Join(b.courses, "none")}).put(nil); err == nil {
		t.Error("a folder is made where there are no courses")
	}
}

// A path that leads out of the folder is written nowhere, though no kit read has one.
func TestAnExampleIsWrittenInItsFolderAlone(t *testing.T) {
	b := newBench(t)
	of := place{courses: b.courses}
	for _, path := range []string{"example/../../../out", "example/x/../../../../out"} {
		if _, _, err := of.put([]kits.File{{Path: path}}); err == nil {
			t.Errorf("%s is written", path)
		}
	}
	if _, _, err := of.put([]kits.File{{Path: "example/x"}, {Path: "example/x"}}); err == nil {
		t.Error("a file is written over")
	}
	for _, at := range []string{b.courses, filepath.Dir(b.courses)} {
		if _, err := os.Stat(filepath.Join(at, "out")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a file is out of the folder: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(b.courses, examplesFolder), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	b.env.Build(t.Context(), b.confirm("", ""))
	if got := b.ends(Unknown); !strings.HasPrefix(got.Error, "the files of the example could not be written: ") {
		t.Errorf("with no folder to write in the example is %+v", got)
	}
	if err := os.Remove(filepath.Join(b.courses, examplesFolder)); err != nil {
		t.Fatal(err)
	}
}

func TestTheBoundsOfAnOutput(t *testing.T) {
	var many []string
	for i := range 300 {
		many = append(many, fmt.Sprint(i))
	}
	if got := lastOf(many); len(got) != maxLines || got[maxLines-1] != "299" {
		t.Errorf("of many lines %d are kept, to %s", len(got), got[len(got)-1])
	}
	long := strings.Repeat("ы", maxBytes)
	if got := lastOf([]string{"first", long}); len(got) != 1 || len(got[0]) > maxBytes || len(got[0]) < maxBytes-1 || strings.Trim(got[0], "ы") != "" {
		t.Errorf("of a long line %d are kept", len(got))
	}
	if got := lastOf([]string{long, "last"}); !slices.Equal(got, []string{"last"}) {
		t.Errorf("before the last line %d are kept", len(got))
	}
	if got := cut("x" + long); len(got) > maxBytes || strings.Trim(got, "ы") != "" {
		t.Errorf("of an error %d bytes are kept", len(got))
	}
}

// The version a confirmation replaced can be put back at once while its image is in Docker: not once the
// new version is built, nor when Docker does not say, nor when the version is another by now.
func TestTheVersionThatCanBePutBack(t *testing.T) {
	b := newBench(t)
	first := b.confirm("", "")
	b.env.Build(t.Context(), first)
	b.ends("passed")
	if previous := b.env.Previous(t.Context(), first); previous != nil {
		t.Errorf("of the first version there is an earlier one, %+v", previous)
	}
	course, err := course.NewStore(b.courses).Create("Haskell")
	if err != nil {
		t.Fatal(err)
	}
	replace := func(line string) kits.Kit {
		t.Helper()
		now := b.registry.Now()
		folder := filepath.Join(b.courses, course.ID)
		dockerfile, err := os.ReadFile(filepath.Join(kits.OwnFolder(b.courses), "haskell", "image", "Dockerfile"))
		if err != nil {
			t.Fatal(err)
		}
		written, err := kits.NewDrafts(folder, now).Write(ownID, kits.Change{Files: []kits.File{{Path: "image/Dockerfile", Content: append(dockerfile, line...)}}})
		if err != nil {
			t.Fatal(err)
		}
		kit, err := b.registry.ConfirmDraft(folder, ownID, written.Draft.Hash, b.now().Confirmed)
		if err != nil {
			t.Fatal(err)
		}
		return kit
	}
	second := replace("# second\n")
	b.put("fail", "")
	b.env.Build(t.Context(), second)
	if previous := b.env.Previous(t.Context(), second); previous == nil || *previous != (kits.Previous{Hash: first.Confirmed, Standing: kits.Ready}) {
		t.Errorf("the version that can be put back is %+v", previous)
	}
	if previous := b.env.Previous(t.Context(), first); previous != nil {
		t.Errorf("beside a version replaced there is %+v", previous)
	}
	// Of two replaced before a build the first is kept, the one that did build.
	third := replace("# third\n")
	if previous := b.env.Previous(t.Context(), third); previous == nil || previous.Hash != first.Confirmed {
		t.Errorf("replaced twice, the version that can be put back is %+v", previous)
	}
	images, err := os.ReadFile(filepath.Join(b.docker, "images"))
	if err != nil {
		t.Fatal(err)
	}
	b.drop("images")
	if previous := b.env.Previous(t.Context(), third); previous != nil {
		t.Errorf("with no image of it there is %+v", previous)
	}
	b.put("images", string(images))
	script, _ := os.ReadFile(filepath.Join(b.docker, "docker.sh"))
	b.put("docker.sh", "echo no daemon >&2; exit 1\n")
	if previous := b.env.Previous(t.Context(), third); previous != nil {
		t.Errorf("with a Docker that does not say there is %+v", previous)
	}
	b.put("docker.sh", string(script))
}
