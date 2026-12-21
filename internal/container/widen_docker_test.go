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
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// TestAKitWidensItsBoundary starts, as gradus starts them, three containers of the kit of the tests
// that widens its boundary by namespaces, tun and aslr (testdata/tunnel, DECISIONS.md, entry 44):
// one of the kit as it is, one of the same kit and image with no widening, one with aslr alone.
// With none, the learner's uid can neither make a user namespace nor turn off the randomization
// of its addresses, Docker's own profile of seccomp refusing both, and the container has no
// /dev/net/tun. With aslr alone, a process turns the randomization off, and makes no namespace.
// With all three, the container runs with gradus's profile and the device, a process turns the
// randomization off and no other flag of personality on, and,
// unless the machine's AppArmor keeps user namespaces from a container — measured and said in the
// log, the rest skipped —, the kit's example makes a network of its own there, with veth and TUN.
func TestAKitWidensItsBoundary(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	read, err := kits.Read(os.DirFS("testdata"))
	if err != nil {
		t.Fatal(err)
	}
	kit, found := kits.Find(read, "tunnel")
	if !found || !kit.Container.Widens(kits.Namespaces) || !kit.Container.Widens(kits.TUN) || !kit.Container.Widens(kits.ASLR) {
		t.Fatalf("the kit of the tests that widens its boundary is %+v, %v", kit.Container, found)
	}
	narrow := kit
	narrow.Container.Widen = nil
	aslr := kit
	aslr.Container.Widen = []kits.Widening{kits.ASLR}

	ctx, cancel := context.WithCancel(context.Background())
	images := image.NewBuilders(ctx, image.Config{Docker: cli, UID: uid, GID: gid}, []kits.Kit{kit})
	manager := container.NewManager(ctx, container.Config{Docker: cli, UID: uid, GID: gid, Images: images})
	t.Cleanup(func() {
		cancel()
		stopped, done := context.WithTimeout(context.Background(), time.Minute)
		defer done()
		if err := manager.Wait(stopped); err != nil {
			t.Error(err)
		}
	})
	build(t, ctx, images.Of(kit.ID))

	// start starts the container of the course of the id, of the kit, on the folder work, and waits
	// for it to run.
	start := func(id string, kit kits.Kit, work string) string {
		t.Helper()
		name := container.Name(uid, id)
		t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", name) })
		t.Cleanup(manager.Hold(id))
		changed, unwatch := manager.Watch(id)
		defer unwatch()
		state, err := manager.Start(ctx, id, kit, work)
		deadline := time.After(time.Minute)
		for err == nil && state.State != container.Running {
			if state.State != container.Starting {
				t.Fatalf("the container of %s is %s: %s\n%s", id, state.State, state.Error, strings.Join(state.Output, "\n"))
			}
			select {
			case <-changed:
			case <-deadline:
				t.Fatalf("the container of %s did not run in a minute", id)
			}
			state = manager.State(ctx, id, kit)
		}
		if err != nil {
			t.Fatal(err)
		}
		return name
	}

	work := t.TempDir()
	if err := os.CopyFS(filepath.Join(work, "example"), kit.Example); err != nil {
		t.Fatal(err)
	}
	wide := start("widen-tunnel", kit, work)
	closed := start("narrow-tunnel", narrow, t.TempDir())
	randomized := start("aslr-tunnel", aslr, t.TempDir())

	// The flags: gradus's profile, with its rules, and the device, beside the boundary of before.
	flags := dockerOut(t, "inspect", "--format", "{{json .HostConfig.SecurityOpt}} {{json .HostConfig.Devices}} {{.HostConfig.NetworkMode}} {{.HostConfig.ReadonlyRootfs}} {{json .HostConfig.CapDrop}}", wide)
	for _, want := range []string{"no-new-privileges", "seccomp=", `[\"clone\",\"setns\",\"unshare\"]`, `\"value\":262144`, "/dev/net/tun", " none true ", `["ALL"]`} {
		if !strings.Contains(flags, want) {
			t.Errorf("the widened container has no %s: %.300s…", want, flags)
		}
	}
	if flags := dockerOut(t, "inspect", "--format", "{{json .HostConfig.SecurityOpt}} {{json .HostConfig.Devices}}", closed); strings.Contains(flags, "seccomp=") || strings.Contains(flags, "tun") {
		t.Errorf("the container of no widening has %s", flags)
	}

	// With no widening, the boundary of entries 35 and 41: no namespace, no device.
	if out, err := probe(closed, "unshare -Urn true"); err == nil {
		t.Errorf("unshare -Urn works in a container of no widening: %s", out)
	} else {
		t.Logf("with no widening, unshare -Urn is refused: %s", out)
	}
	if out, err := probe(closed, "setarch -R true"); err == nil {
		t.Errorf("a process turns off its randomization in a container of no widening: %s", out)
	}
	if out, err := probe(closed, "test -e /dev/net/tun"); err == nil {
		t.Errorf("a container of no widening has /dev/net/tun: %s", out)
	}

	// With aslr, alone or not, a process turns the randomization of its addresses off, for itself and
	// its children, and no other flag of personality on: READ_IMPLIES_EXEC, ADDR_COMPAT_LAYOUT,
	// MMAP_PAGE_ZERO. With aslr alone, no namespace.
	for _, name := range []string{wide, randomized} {
		if out, err := probe(name, "setarch -R sh -c 'cat /proc/self/personality'"); err != nil || out != "00040000" {
			t.Errorf("in %s, a process with its randomization off has the personality %q, %v", name, out, err)
		}
		for _, flag := range []string{"-X", "-L", "-Z", "-RX"} {
			if out, err := probe(name, "setarch "+flag+" true"); err == nil {
				t.Errorf("in %s, setarch %s works: %s", name, flag, out)
			}
		}
	}
	if out, err := probe(randomized, "unshare -Urn true"); err == nil {
		t.Errorf("unshare -Urn works in a container widened by aslr alone: %s", out)
	}

	// With namespaces, the learner's uid makes a user namespace — unless the machine's AppArmor refuses it,
	// which entry 44 leaves to this measure.
	if out, err := probe(wide, "unshare -Urn true"); err != nil {
		restricted, _ := probe(wide, "cat /proc/sys/kernel/apparmor_restrict_unprivileged_userns")
		security := dockerOut(t, "info", "--format", "{{json .SecurityOptions}}")
		if restricted == "1" && strings.Contains(security, "apparmor") {
			t.Logf("entry 44, measured: AppArmor of this machine keeps user namespaces from a container, "+
				"kernel.apparmor_restrict_unprivileged_userns = 1, Docker's security options %s; unshare -Urn as the learner's uid: %s", security, out)
			t.Skip("the machine's AppArmor refuses a container's user namespace: the network of the learner's own is not checked here")
		}
		t.Fatalf("unshare -Urn is refused in a container widened by namespaces: %s; AppArmor's restriction %q, Docker's security options %s", out, restricted, security)
	}
	t.Log("entry 44, measured: the learner's uid makes a user namespace in a container widened by namespaces")

	dir, err := workspace.CheckRun(work, kit.Commands, workspace.RunInput{Command: kit.Commands.Example, Dir: "example"})
	if err != nil {
		t.Fatalf("gradus refuses the example of %s: %v", kit.ID, err)
	}
	res, err := manager.Exec(ctx, "widen-tunnel", kit, work, dir, kit.Commands.Example, kit.Commands.Limit)
	if err != nil || res.Code != 0 || res.TimedOut {
		t.Fatalf("the example of %s, %q, ended %+v, %v", kit.ID, kit.Commands.Example, res, err)
	}
	t.Logf("the example of %s, %q:\n%s", kit.ID, kit.Commands.Example, res.Output)
}

// probe runs the shell's command in the container as its user, and gives what it wrote, trimmed,
// and whether it failed.
func probe(name, command string) (string, error) {
	cmd, err := cli.Command(context.Background(), nil, "exec", name, "sh", "-c", command)
	if err != nil {
		return "", err
	}
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
