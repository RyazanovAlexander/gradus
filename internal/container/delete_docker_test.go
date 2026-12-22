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

// TestAKitOfTheLearnersOwnIsDeleted: a kit of the learner's own deleted while a container of its course
// runs leaves nothing: neither the container, nor its image, nor the volume of its cache, nor its folder
// and its mark; what Docker holds of a kit of the same id in another folder of courses stays, and so does
// the course, in which no command runs.
func TestAKitOfTheLearnersOwnIsDeleted(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	courses := filepath.Join(t.TempDir(), "courses")
	own := kits.OwnFolder(courses)
	kittest.PutOwn(t, own, "probe")
	at := filepath.Join(own, "probe", "kit.yaml")
	content, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(at, append(content, "container:\n  cache: /cache\n"...), 0o600); err != nil {
		t.Fatal(err)
	}
	registry := kits.NewRegistry(kits.Builtin, own)
	images := image.NewBuilders(t.Context(), image.Config{Docker: cli, UID: uid, GID: gid, Built: registry.Built})
	g := startGradusOn(t, courses, images, uid, gid, time.Minute)
	created, err := g.store.Create("Probe")
	if err != nil {
		t.Fatal(err)
	}
	chooseKitOf(t, g.store, created.ID, "own-probe")
	folder := g.store.Folder(created.ID)
	if err := os.MkdirAll(filepath.Join(course.WorkspacePath(folder), "lesson"), 0o700); err != nil {
		t.Fatal(err)
	}
	name := container.Name(uid, created.ID)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", "--volumes", name) })

	var shown struct{ Card kits.Card }
	if err := json.NewDecoder(g.request(t, http.MethodGet, "/api/kits/own-probe/confirmation", "", nil).Body).Decode(&shown); err != nil {
		t.Fatal(err)
	}
	g.request(t, http.MethodPost, "/api/kits/own-probe/confirm", `{"hash":"`+shown.Card.Hash+`"}`, nil)
	kit := registry.Now().Named("own-probe").Kit
	built, volume := images.Image(kit), image.CacheVolume(uid, kit)
	t.Cleanup(func() {
		_, _ = cli.Run(context.Background(), "image", "rm", built)
		_, _ = cli.Run(context.Background(), "volume", "rm", volume)
	})
	for deadline := time.Now().Add(10 * time.Minute); images.State(t.Context(), kit).State != image.Built; time.Sleep(200 * time.Millisecond) {
		if state := images.State(t.Context(), kit); state.State == image.Failed || time.Now().After(deadline) {
			t.Fatalf("the image is %s: %s\n%s", state.State, state.Error, strings.Join(state.Output, "\n"))
		}
	}
	if status, res := g.run(t, created.ID, "lesson", "abacus", "count", "."); status != http.StatusOK || res.Code != 0 {
		t.Fatalf("a command of the kit is %d, %+v", status, res)
	}
	if dockerOut(t, "volume", "ls", "--quiet", "--filter", "name="+volume) != volume {
		t.Fatalf("there is no volume %s", volume)
	}
	// The same image and volume, of a kit of this id in another folder of courses.
	elsewhere := kit
	elsewhere.Home = "00000000"
	theirVolume := image.CacheVolume(uid, elsewhere)
	theirImage := strings.Replace(built, kit.Home, elsewhere.Home, 1)
	dockerOut(t, "tag", built, theirImage)
	dockerOut(t, "volume", "create", theirVolume)
	t.Cleanup(func() {
		_, _ = cli.Run(context.Background(), "image", "rm", theirImage)
		_, _ = cli.Run(context.Background(), "volume", "rm", theirVolume)
	})

	if response := g.request(t, http.MethodDelete, "/api/kits/own-probe", "", nil); response.StatusCode != http.StatusNoContent {
		var left any
		_ = json.NewDecoder(response.Body).Decode(&left)
		t.Fatalf("the deletion is %d, %v", response.StatusCode, left)
	}
	if exists(t, name) {
		t.Error("the container of the course is there")
	}
	if there, err := cli.ImageExists(t.Context(), built); err != nil || there {
		t.Errorf("the image %s is there: %v, %v", built, there, err)
	}
	if there, err := cli.ImageExists(t.Context(), theirImage); err != nil || !there {
		t.Errorf("the image %s of another folder is there: %v, %v", theirImage, there, err)
	}
	if left := dockerOut(t, "volume", "ls", "--quiet", "--filter", "name=own-probe"); left != theirVolume {
		t.Errorf("the volumes left are %q, want %s alone", left, theirVolume)
	}
	if left, err := os.ReadDir(own); err != nil || len(left) != 0 {
		t.Errorf("the folder of the kits holds %v, %v", left, err)
	}
	if marks, err := os.ReadFile(filepath.Join(courses, kits.MarksFile)); err != nil || strings.Contains(string(marks), "own-probe") {
		t.Errorf("the marks are %s, %v", marks, err)
	}
	if status, _ := g.run(t, created.ID, "lesson", "abacus", "count", "."); status != http.StatusConflict || !g.store.Has(created.ID) || exists(t, name) {
		t.Errorf("a command of the kit deleted is %d", status)
	}
}
