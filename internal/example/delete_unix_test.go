//go:build unix

package example

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// built builds the image of the kit confirmed, and waits for its example.
func (b *bench) built() kits.Kit {
	b.t.Helper()
	kit := b.confirm("", "")
	b.env.Build(b.t.Context(), kit)
	b.ends(string(kits.Passed))
	// What the build removes of earlier versions is no part of these tests.
	if err := b.env.Builders.Wait(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
	b.drop("removals")
	return kit
}

// delete deletes the kit, and gives what is left in Docker.
func (b *bench) delete() *image.Left {
	b.t.Helper()
	left, err := b.env.Delete(ownID)
	if err != nil {
		b.t.Fatal(err)
	}
	return left
}

// removals are what Docker was asked to remove, in its order.
func (b *bench) removals() []string {
	b.t.Helper()
	content, _ := os.ReadFile(filepath.Join(b.docker, "removals"))
	return strings.FieldsFunc(string(content), func(r rune) bool { return r == '\n' })
}

// lies are the names in the folder of the learner's kits, and marked whether the kit has its mark.
func (b *bench) lies() (names []string, marked bool) {
	b.t.Helper()
	entries, err := os.ReadDir(kits.OwnFolder(b.courses))
	if err != nil {
		b.t.Fatal(err)
	}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	marks, _ := os.ReadFile(filepath.Join(b.courses, kits.MarksFile))
	return names, strings.Contains(string(marks), ownID)
}

// A kit deleted leaves the containers, then Docker, and then the disk: its mark and its files are there
// until its image and the volume of its cache are gone, and nothing of it after.
func TestAKitIsDeleted(t *testing.T) {
	b := newBench(t)
	kit := b.built()
	b.put("look", "echo $(grep -c "+ownID+" '"+b.courses+"/kits.json'; ls '"+b.courses+"/kits/.removed/haskell/kit.yaml')")
	b.containers.remove = func(context.Context) error {
		if b.registry.Now().Named(ownID).Standing != kits.Gone || len(b.removals()) != 0 {
			t.Error("the containers are removed before the kit is out of use, or after its image")
		}
		return nil
	}
	changed, stop := b.env.Watch(ownID)
	defer stop()
	for len(changed) > 0 {
		<-changed
	}
	if left := b.delete(); left != nil {
		t.Errorf("there is left %+v", left)
	}
	if len(changed) == 0 {
		t.Error("the page of the kit is not told")
	}
	// The mark is there as each is removed, and the files.
	there := " 1 " + b.courses + "/kits/.removed/haskell/kit.yaml"
	want := []string{"image rm " + b.env.Image(kit) + there, "volume rm " + image.CacheVolume(1000, kit) + there}
	if got := b.removals(); !slices.Equal(got, want) {
		t.Errorf("docker removed %q, want %q", got, want)
	}
	if !slices.Contains(b.containers.calls, "remove "+ownID) || !slices.Contains(b.containers.calls, "wake") {
		t.Errorf("the containers were asked %q", b.containers.calls)
	}
	if names, marked := b.lies(); len(names) != 0 || marked {
		t.Errorf("there is left %q, marked %v", names, marked)
	}
	if got := b.env.Example(kit); got != nil {
		t.Errorf("the example of the kit deleted is %+v", got)
	}
	if _, err := b.env.Delete(ownID); !errors.Is(err, kits.ErrNoOwn) {
		t.Errorf("deleted again: %v", err)
	}
	if _, err := b.env.Delete("abacus"); !errors.Is(err, kits.ErrNoOwn) {
		t.Errorf("a kit of the binary is deleted: %v", err)
	}
}

// Of a kit never confirmed a Docker that does not answer alarms nobody: the next start looks.
func TestAKitNeverConfirmedIsDeleted(t *testing.T) {
	b := newBench(t)
	b.put("silent", "")
	if left := b.delete(); left != nil || !slices.Contains(b.containers.calls, "wake") {
		t.Errorf("there is left %+v, and the containers were asked %q", left, b.containers.calls)
	}
	if names, _ := b.lies(); !slices.Equal(names, []string{".removed"}) {
		t.Errorf("with Docker silent, there is left %q", names)
	}
	b.drop("silent")
	b.next()
	if names, _ := b.lies(); len(names) != 0 {
		t.Errorf("there is left %q", names)
	}
}

// A kit without a mark may have been built all the same — its mark was lost, or went with the return of a
// version never confirmed —: what runs of it ends, and Docker is cleaned of it.
func TestAKitThatLostItsMarkIsDeleted(t *testing.T) {
	b := newBench(t)
	kit := b.built()
	if err := os.Remove(filepath.Join(b.courses, kits.MarksFile)); err != nil {
		t.Fatal(err)
	}
	if left := b.delete(); left != nil || !slices.Contains(b.containers.calls, "remove "+ownID) {
		t.Errorf("there is left %+v, and the containers were asked %q", left, b.containers.calls)
	}
	if got := b.removals(); len(got) != 2 || !strings.Contains(got[0], b.env.Image(kit)) {
		t.Errorf("docker removed %q", got)
	}
	if names, _ := b.lies(); len(names) != 0 {
		t.Errorf("there is left %q", names)
	}
}

// What runs of the kit ends with it: the build under way, whose image is not there then, and its example.
func TestWhatRunsOfAKitDeletedEnds(t *testing.T) {
	t.Run("a build", func(t *testing.T) {
		b := newBench(t)
		b.put("hold", "")
		kit := b.confirm("", "")
		if got := b.env.Build(t.Context(), kit); got.State != image.Building || !b.env.Building(ownID) {
			t.Fatalf("the build is %+v", got)
		}
		if left := b.delete(); left != nil || b.env.Building(ownID) {
			t.Errorf("there is left %+v", left)
		}
		if _, err := os.Stat(filepath.Join(b.docker, "images")); err == nil {
			t.Error("the build went on to its end")
		}
		if got := b.env.Build(t.Context(), kit); got.State != image.Failed || len(b.containers.all()) != 0 {
			t.Errorf("the kit deleted is built: %+v", got)
		}
	})
	t.Run("an example", func(t *testing.T) {
		b := newBench(t)
		answer, _ := held()
		b.containers.answers(answer)
		kit := b.confirm("", "")
		b.env.Build(t.Context(), kit)
		b.ends(Running)
		if left := b.delete(); left != nil {
			t.Errorf("there is left %+v", left)
		}
		if got := b.env.Example(kit); got != nil {
			t.Errorf("the example is %+v", got)
		}
		if _, runs := b.env.RunExample(t.Context(), kit); runs {
			t.Error("the example of the kit deleted runs")
		}
		if names, marked := b.lies(); len(names) != 0 || marked {
			t.Errorf("there is left %q, marked %v", names, marked)
		}
	})
}

// Where Docker does not answer, or refuses, the mark and the files go all the same; what is left is told,
// and removed when the deletion is asked for again, or by the next gradus.
func TestADeletionDockerDoesNotEnd(t *testing.T) {
	for _, how := range []string{"silent", "refuses"} {
		for _, then := range []string{"asked for again", "the next gradus"} {
			t.Run(how+", "+then, func(t *testing.T) {
				b := newBench(t)
				kit := b.built()
				tag := b.env.Image(kit)
				b.put(how, "volume or image is in use")
				b.containers.remove = func(context.Context) error { return errors.New("no answer") }
				left := b.delete()
				want := tag
				if how == "silent" {
					want = strings.TrimSuffix(tag, tag[len(tag)-12:]) + "*"
				}
				if left == nil || !slices.Equal(left.Images, []string{want}) || left.Volume != image.CacheVolume(1000, kit) || left.Error == "" || left.Silent != (how == "silent") {
					t.Fatalf("there is left %+v, want %s", left, want)
				}
				if names, marked := b.lies(); !slices.Equal(names, []string{".removed"}) || marked {
					t.Errorf("there is left %q, marked %v", names, marked)
				}
				if then == "the next gradus" {
					b.next()
					if names, _ := b.lies(); !slices.Equal(names, []string{".removed"}) {
						t.Errorf("with Docker so still, there is left %q", names)
					}
				}
				b.drop(how)
				if then == "the next gradus" {
					b.next()
				} else if left := b.delete(); left != nil {
					t.Errorf("asked for again, there is left %+v", left)
				}
				if content, _ := os.ReadFile(filepath.Join(b.docker, "images")); strings.Contains(string(content), tag) {
					t.Error("the image is in Docker still")
				}
				if names, _ := b.lies(); len(names) != 0 {
					t.Errorf("there is left %q", names)
				}
			})
		}
	}
}

// next stops gradus, starts another over the folder, and waits for the deletions it goes on with.
func (b *bench) next() {
	b.t.Helper()
	b.quit()
	b.wait(b.env)
	b.registry = kits.NewRegistry(nil, kits.OwnFolder(b.courses))
	b.registry.Recover()
	b.start()
	b.env.FinishDeletions()
	b.env.running.Wait()
}

// A kit confirmed anew in the place of one whose deletion is under way keeps its image and its mark.
func TestAKitConfirmedDuringTheDeletionStays(t *testing.T) {
	b := newBench(t)
	b.built()
	removing, let := make(chan struct{}), make(chan struct{})
	b.containers.remove = func(context.Context) error { close(removing); <-let; return nil }
	kept := filepath.Join(t.TempDir(), "haskell")
	if err := os.CopyFS(kept, os.DirFS(filepath.Join(kits.OwnFolder(b.courses), "haskell"))); err != nil {
		t.Fatal(err)
	}
	ended := make(chan *image.Left, 1)
	go func() {
		left, err := b.env.Delete(ownID)
		if err != nil {
			t.Error(err)
		}
		ended <- left
	}()
	<-removing
	if err := os.CopyFS(filepath.Join(kits.OwnFolder(b.courses), "haskell"), os.DirFS(kept)); err != nil {
		t.Fatal(err)
	}
	if b.registry.Now().Named(ownID).Standing != kits.Unconfirmed {
		t.Error("the old mark confirms the files put there")
	}
	b.confirm("", "")
	close(let)
	if left := <-ended; left != nil {
		t.Errorf("there is left %+v", left)
	}
	if len(b.removals()) != 0 {
		t.Errorf("docker removed %q", b.removals())
	}
	if names, marked := b.lies(); !slices.Equal(names, []string{"haskell"}) || !marked || !b.now().Usable() {
		t.Errorf("there is %q, marked %v", names, marked)
	}
}

// Two requests to delete a kit do it once, and both say that it is deleted, or that there is none.
func TestADeletionAskedForTwiceAtOnce(t *testing.T) {
	b := newBench(t)
	b.built()
	ends := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := b.env.Delete(ownID)
			ends <- err
		}()
	}
	gone := 0
	for range 2 {
		if err := <-ends; errors.Is(err, kits.ErrNoOwn) {
			gone++
		} else if err != nil {
			t.Error(err)
		}
	}
	if gone > 1 || len(b.removals()) == 0 {
		t.Errorf("%d found no kit, and docker removed %q", gone, b.removals())
	}
}

// Gradus's stop does not wait for a deletion to its end: the kit is erased, and the sign of the deletion
// left for the next gradus; and none begins after it.
func TestGradusStopsDuringADeletion(t *testing.T) {
	b := newBench(t)
	b.built()
	b.containers.remove = func(ctx context.Context) error { b.quit(); <-ctx.Done(); return ctx.Err() }
	if left := b.delete(); left == nil {
		t.Error("nothing is left in Docker, though gradus stopped")
	}
	if names, marked := b.lies(); !slices.Equal(names, []string{".removed"}) || marked {
		t.Errorf("there is left %q, marked %v", names, marked)
	}
	if _, err := b.env.Delete(ownID); !errors.Is(err, container.ErrStopping) {
		t.Errorf("once gradus stops, the deletion gives %v", err)
	}
	b.env.FinishDeletions()
	b.containers.remove = nil
	b.next()
	if names, _ := b.lies(); len(names) != 0 {
		t.Errorf("the next gradus leaves %q", names)
	}
}

// The deletion waits for what does not end no longer than its bound.
func TestADeletionWaitsNoLongerThanItsBound(t *testing.T) {
	was := endLimit
	endLimit = 50 * time.Millisecond
	defer func() { endLimit = was }()
	b := newBench(t)
	let := make(chan struct{})
	b.containers.answers(func(context.Context) (container.Result, error) { <-let; return container.Result{}, nil })
	b.containers.remove = func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
	b.env.Build(t.Context(), b.confirm("", ""))
	b.ends(Running)
	if left := b.delete(); left != nil {
		t.Errorf("there is left %+v", left)
	}
	close(let)
}
