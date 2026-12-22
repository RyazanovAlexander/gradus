//go:build docker

package container_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// TestAKitOfTheLearnersOwnInDocker: a kit of the learner's own is built once the learner confirms it,
// and its commands run in a container of its image; a file of it changed, no command runs, and the
// container that runs goes on; another version confirmed, the next command runs in a container of that
// version, and the volume with no name of the one before, of the VOLUME of its Dockerfile, is gone. A
// draft of a course confirmed in its place, whose build fails, gives way to the version before it, put
// back with no build.
func TestAKitOfTheLearnersOwnInDocker(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	courses := filepath.Join(t.TempDir(), "courses")
	own := kits.OwnFolder(courses)
	kittest.PutOwn(t, own, "probe")
	add := func(path, line string) {
		t.Helper()
		at := filepath.Join(own, "probe", filepath.FromSlash(path))
		content, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, append(content, line+"\n"...), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	add("image/Dockerfile", "VOLUME /data")
	registry := kits.NewRegistry(kits.Builtin, own)
	images := image.NewBuilders(t.Context(), image.Config{Docker: cli, UID: uid, GID: gid, Built: registry.Built})
	g := startGradusOn(t, courses, images, uid, gid, time.Minute)
	created, err := g.store.Create("Probe")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	chooseKitOf(t, g.store, id, "own-probe")
	work := filepath.Join(course.WorkspacePath(g.store.Folder(id)), "lesson")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatal(err)
	}
	name := container.Name(uid, id)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", "--volumes", name) })

	// settled is the state of the kit's image once no build of it runs.
	settled := func() image.State {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Minute); ; time.Sleep(200 * time.Millisecond) {
			var state image.State
			if err := json.NewDecoder(g.request(t, http.MethodGet, "/api/environment/own-probe", "", nil).Body).Decode(&state); err != nil {
				t.Fatal(err)
			}
			if state.State != image.Building || time.Now().After(deadline) {
				return state
			}
		}
	}
	// confirm confirms the kit as it is, and waits for its image, which it gives.
	confirm := func() string {
		t.Helper()
		var shown struct{ Card kits.Card }
		if err := json.NewDecoder(g.request(t, http.MethodGet, "/api/kits/own-probe/confirmation", "", nil).Body).Decode(&shown); err != nil {
			t.Fatal(err)
		}
		if response := g.request(t, http.MethodPost, "/api/kits/own-probe/confirm", `{"hash":"`+shown.Card.Hash+`"}`, nil); response.StatusCode >= http.StatusMultipleChoices {
			t.Fatalf("the confirmation is %d", response.StatusCode)
		}
		state := settled()
		if state.State != image.Built {
			t.Fatalf("the image is %s: %s\n%s", state.State, state.Error, strings.Join(state.Output, "\n"))
		}
		t.Cleanup(func() { _, _ = cli.Run(context.Background(), "image", "rm", state.Image) })
		return state.Image
	}
	volumes := func() string {
		t.Helper()
		return dockerOut(t, "inspect", "--format", `{{range .Mounts}}{{if eq .Type "volume"}}{{.Name}}{{end}}{{end}}`, name)
	}

	if status, _ := g.run(t, id, "lesson", "abacus", "count", "."); status != http.StatusConflict || exists(t, name) {
		t.Fatalf("before it is confirmed a command of the kit is %d", status)
	}
	first := confirm()
	if status, res := g.run(t, id, "lesson", "abacus", "count", "."); status != http.StatusOK || res.Code != 0 {
		t.Fatalf("a command of the kit is %d, %+v", status, res)
	}
	was, volume := dockerOut(t, "inspect", "--format", "{{.Id}}", name), volumes()
	if len(volume) != 64 {
		t.Fatalf("the container's volumes are %q, want one with no name", volume)
	}

	add("teacher.yaml", "# more")
	if status, _ := g.run(t, id, "lesson", "abacus", "count", "."); status != http.StatusConflict {
		t.Errorf("of a kit changed a command is %d", status)
	}
	if state := g.ide(t, id); state["state"] != container.Running || state["why"] != "unconfirmed" {
		t.Errorf("of a kit changed the course's container is %v", state)
	}
	if now := dockerOut(t, "inspect", "--format", "{{.Id}} {{.State.Running}}", name); now != was+" true" {
		t.Errorf("the container is %s, want %s", now, was)
	}

	if second := confirm(); second != first {
		t.Errorf("the commands alone changed, and the image is %s, not %s", second, first)
	}
	if status, res := g.run(t, id, "lesson", "abacus", "count", "."); status != http.StatusOK || res.Code != 0 {
		t.Errorf("a command of the version confirmed is %d, %+v", status, res)
	}
	if now := dockerOut(t, "inspect", "--format", "{{.Id}}", name); now == was {
		t.Error("the version confirmed runs in the container of the one before")
	}

	confirmed, _ := registry.Now().OwnKit("own-probe")
	folder := g.store.Folder(id)
	if err := os.CopyFS(filepath.Join(folder, "kits", "probe"), os.DirFS(filepath.Join(own, "probe"))); err != nil {
		t.Fatal(err)
	}
	own = filepath.Join(folder, "kits")
	add("image/Dockerfile", `RUN ["/none"]`)
	draft, err := registry.ReadDraft(folder, "own-probe")
	if err != nil || draft.Err != nil {
		t.Fatal(err, draft.Err)
	}
	if _, err := registry.ConfirmDraft(folder, "own-probe", draft.Hash, confirmed.Hash); err != nil {
		t.Fatal(err)
	}
	g.request(t, http.MethodPost, "/api/environment/own-probe/build", "{}", nil)
	if state := settled(); state.State != image.Failed {
		t.Fatalf("the draft's image is %+v", state)
	}
	response := g.request(t, http.MethodPost, "/api/kits/own-probe/previous", `{"hash":"`+confirmed.Hash+`","replaces":"`+draft.Hash+`"}`, nil)
	var back image.State
	if err := json.NewDecoder(response.Body).Decode(&back); err != nil || response.StatusCode != http.StatusOK || back.State != image.Built || back.Image != first {
		t.Fatalf("put back, the image is %+v, %d, %v; want %s built", back, response.StatusCode, err, first)
	}
	if status, res := g.run(t, id, "lesson", "abacus", "count", "."); status != http.StatusOK || res.Code != 0 {
		t.Errorf("a command of the version put back is %d, %+v", status, res)
	}
	last := volumes()
	g.stop()
	stopped, done := context.WithTimeout(context.Background(), time.Minute)
	defer done()
	if err := g.manager.Wait(stopped); err != nil {
		t.Error(err)
	}
	for _, name := range []string{volume, last} {
		if left := dockerOut(t, "volume", "ls", "--quiet", "--filter", "name="+name); left != "" {
			t.Errorf("the volume %s is left", left)
		}
	}
}
