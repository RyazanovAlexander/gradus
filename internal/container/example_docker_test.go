//go:build docker

package container_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// TestTheExampleOfAKitOfTheLearnersOwn: confirmed, a kit of the learner's own is built and its example
// run in a container of the kit; one whose sum is wrong fails with the code of its command, one whose
// limit is too short is stopped, and one whose container ends at once is told from both, with what the
// container wrote; a kit of no command has its container started. The learner asks for it again, and
// after each no container, no volume and no folder is left.
func TestTheExampleOfAKitOfTheLearnersOwn(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	courses := filepath.Join(t.TempDir(), "courses")
	own := kits.OwnFolder(courses)
	kittest.PutOwn(t, own, "probe")
	registry := kits.NewRegistry(kits.Builtin, own)
	images := image.NewBuilders(t.Context(), image.Config{Docker: cli, UID: uid, GID: gid, Built: registry.Built})
	g := startGradusOn(t, courses, images, uid, gid, time.Minute)

	was := map[string]string{}
	// change puts the file as the kit of the tests has it, with each of the changes made.
	change := func(path string, changes ...string) {
		t.Helper()
		at := filepath.Join(own, "probe", filepath.FromSlash(path))
		if _, found := was[path]; !found {
			content, err := os.ReadFile(at)
			if err != nil {
				t.Fatal(err)
			}
			was[path] = string(content)
		}
		now := strings.NewReplacer(changes...).Replace(was[path])
		if len(changes) > 0 && now == was[path] {
			t.Fatalf("%s has none of %q", path, changes)
		}
		if err := os.WriteFile(at, []byte(now), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	type environment struct {
		image.State
		Example *example.State
	}
	// ended is the environment of the kit once neither a build nor its example runs.
	ended := func() environment {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Minute); ; time.Sleep(200 * time.Millisecond) {
			var state environment
			if err := json.NewDecoder(g.request(t, http.MethodGet, "/api/environment/own-probe", "", nil).Body).Decode(&state); err != nil {
				t.Fatal(err)
			}
			if state.State.State != image.Building && (state.Example == nil || state.Example.State != example.Running) || time.Now().After(deadline) {
				return state
			}
		}
	}
	nothingLeft := func(what string) {
		t.Helper()
		if left := dockerOut(t, "ps", "--all", "--quiet", "--filter", "name=kit-example-own-probe-"); left != "" {
			t.Errorf("%s, the containers %s are left", what, left)
		}
		if left := dockerOut(t, "volume", "ls", "--quiet", "--filter", "name=own-probe"); left != "" {
			t.Errorf("%s, the volumes %s are left", what, left)
		}
		if left, err := os.ReadDir(filepath.Join(courses, ".examples")); err == nil && len(left) > 0 {
			t.Errorf("%s, the folders %v are left", what, left)
		}
	}
	// check confirms the kit as it is, and gives how its example ended.
	check := func(what string) example.State {
		t.Helper()
		var shown struct{ Card kits.Card }
		if err := json.NewDecoder(g.request(t, http.MethodGet, "/api/kits/own-probe/confirmation", "", nil).Body).Decode(&shown); err != nil {
			t.Fatal(err)
		}
		if response := g.request(t, http.MethodPost, "/api/kits/own-probe/confirm", `{"hash":"`+shown.Card.Hash+`"}`, nil); response.StatusCode >= http.StatusMultipleChoices {
			t.Fatalf("%s, the confirmation is %d", what, response.StatusCode)
		}
		state := ended()
		if state.State.State != image.Built || state.Example == nil {
			t.Fatalf("%s, the environment is %+v: %s", what, state, strings.Join(state.Output, "\n"))
		}
		t.Cleanup(func() { _, _ = cli.Run(context.Background(), "image", "rm", state.Image) })
		nothingLeft(what)
		if marked := registry.Now().Named("own-probe").Kit.Checked; marked == nil || string(marked.Outcome) != state.Example.State {
			t.Errorf("%s, the mark is %+v", what, marked)
		}
		return *state.Example
	}

	if got := check("as it is"); got.State != string(kits.Passed) {
		t.Errorf("the example ended %+v", got)
	}

	change("example/sums.txt", "= ooooo", "= oooo")
	failed := check("with a wrong sum")
	if failed.State != string(kits.ExampleFailed) || failed.Code == nil || *failed.Code != 1 || len(failed.Output) == 0 {
		t.Errorf("with a wrong sum the example ended %+v", failed)
	}
	response := g.request(t, http.MethodPost, "/api/environment/own-probe/example", "{}", nil)
	if again := ended(); response.StatusCode != http.StatusAccepted || again.Example == nil || again.Example.State != failed.State || again.Example.At.Equal(*failed.At) {
		t.Errorf("asked for again, %d, the example ended %+v", response.StatusCode, again.Example)
	}
	nothingLeft("asked for again")
	change("example/sums.txt")

	change("teacher.yaml", "limit: 30s", "limit: 1ms")
	if got := check("with a limit too short"); got.State != string(kits.TimedOut) {
		t.Errorf("with a limit too short the example ended %+v", got)
	}
	if err := os.WriteFile(filepath.Join(own, "probe", "teacher.yaml"), []byte("commands: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := check("of no command"); got.State != string(kits.Passed) {
		t.Errorf("of no command the example ended %+v", got)
	}
	change("teacher.yaml")

	change("image/Dockerfile", `CMD ["abacus"]`, `CMD ["abacus", "nope"]`)
	if got := check("with a container that ends"); got.State != string(kits.NotStarted) || got.Code == nil || *got.Code == 0 || !slices.ContainsFunc(got.Output, func(line string) bool { return line != "" }) {
		t.Errorf("with a container that ends at once the example ended %+v", got)
	}
}
