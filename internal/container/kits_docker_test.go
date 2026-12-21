//go:build docker

package container_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// TestEveryKitRunsItsExample proves that gradus knows a kit only by the contract of its folder
// (DECISIONS.md, entry 41), for each kit of the repository and for the kit of the tests, whose image
// has no shell, no timeout and no web interface: the kit's image builds through gradus's own
// Builder, a course's container of it starts as gradus starts one, and the kit's example, its folder
// a lesson's folder of the course's workspace/, passes its command, checked and run as gradus checks
// and runs a command of the model. A kit of no command has its example's folder, which shows what a
// task of it looks like, and no command of the example: its image built and its container started,
// the folder in its workspace, are its check.
//
// It checks the kits kittest.Chosen chooses: with kittest.Variable unset, the kit of the tests and
// the kit the tests of gradus's code run in, the check of gradus's code; set, the kit of the tests
// and the kits it names, whose folders a change touched. On CI, a kit of `ci: false` is skipped.
func TestEveryKitRunsItsExample(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	var all []kits.Kit
	for _, kit := range kittest.Examples(t) {
		if kittest.Chosen(t, kit) {
			all = append(all, kit)
		}
	}
	t.Logf("the kits checked: %v", kits.IDs(all))
	ctx, cancel := context.WithCancel(context.Background())
	images := image.NewBuilders(ctx, image.Config{Docker: cli, UID: uid, GID: gid}, all)
	manager := container.NewManager(ctx, container.Config{Docker: cli, UID: uid, GID: gid, Images: images})
	t.Cleanup(func() {
		cancel()
		stopped, done := context.WithTimeout(context.Background(), time.Minute)
		defer done()
		if err := manager.Wait(stopped); err != nil {
			t.Error(err)
		}
	})
	for _, kit := range all {
		t.Run(kit.ID, func(t *testing.T) {
			kittest.SkipOffCI(t, kit)
			build(t, ctx, images.Of(kit.ID))
			id := "example-" + kit.ID
			name := container.Name(uid, id)
			t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", name) })
			work := t.TempDir()
			if err := os.CopyFS(filepath.Join(work, "example"), kit.Example); err != nil {
				t.Fatal(err)
			}
			defer manager.Hold(id)()

			changed, unwatch := manager.Watch(id)
			defer unwatch()
			state, err := manager.Start(ctx, id, kit, work)
			deadline := time.After(3 * time.Minute)
			for err == nil && state.State != container.Running {
				if state.State != container.Starting {
					t.Fatalf("the container of %s is %s: %s\n%s", kit.ID, state.State, state.Error, strings.Join(state.Output, "\n"))
				}
				select {
				case <-changed:
				case <-deadline:
					t.Fatalf("the container of %s did not run in 3 minutes", kit.ID)
				}
				state = manager.State(ctx, id, kit)
			}
			if err != nil {
				t.Fatal(err)
			}

			if len(kit.Commands.Commands) == 0 {
				return
			}
			dir, err := workspace.CheckRun(work, kit.Commands, workspace.RunInput{Command: kit.Commands.Example, Dir: "example"})
			if err != nil {
				t.Fatalf("gradus refuses the example of %s: %v", kit.ID, err)
			}
			res, err := manager.Exec(ctx, id, kit, work, dir, kit.Commands.Example, kit.Commands.Limit)
			if err != nil || res.Code != 0 || res.TimedOut {
				t.Fatalf("the example of %s, %q, ended %+v, %v", kit.ID, kit.Commands.Example, res, err)
			}
			t.Logf("the example of %s, %q:\n%s", kit.ID, kit.Commands.Example, res.Output)
		})
	}
}
