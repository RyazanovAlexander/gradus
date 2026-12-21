//go:build docker

package container_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// TestAKitWidensItsBoundary starts, as gradus starts them, four containers of the kit of the tests
// that widens its boundary by namespaces, tun, aslr and perf (testdata/tunnel, DECISIONS.md, entry
// 44): one of the kit as it is, one of the same kit and image with no widening, one with aslr alone
// and one with perf alone. With none, the learner's uid can neither make a user namespace, nor
// turn off the randomization of its addresses, nor open a counter of its own process, Docker's own
// profile of seccomp refusing all three, and the container has no /dev/net/tun. With aslr alone, a
// process turns the randomization off, and makes no namespace and opens no counter. With perf
// alone, a process counts its own events, and those of another process of the container, and is
// refused by EACCES those of a CPU and of a cgroup, and turns no randomization off. With all four,
// the container runs with gradus's profile and the device, a process turns the randomization off
// and no other flag of personality on, counts its events as with perf alone, and,
// unless the machine's AppArmor keeps user namespaces from a container — measured and said in the
// log, the rest skipped —, the kit's example makes a network of its own there, with veth and TUN.
func TestAKitWidensItsBoundary(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	read, err := kits.Read(os.DirFS("testdata"))
	if err != nil {
		t.Fatal(err)
	}
	kit, found := kits.Find(read, "tunnel")
	if !found || !kit.Container.Widens(kits.Namespaces) || !kit.Container.Widens(kits.TUN) || !kit.Container.Widens(kits.ASLR) || !kit.Container.Widens(kits.Perf) {
		t.Fatalf("the kit of the tests that widens its boundary is %+v, %v", kit.Container, found)
	}
	narrow := kit
	narrow.Container.Widen = nil
	aslr := kit
	aslr.Container.Widen = []kits.Widening{kits.ASLR}
	perf := kit
	perf.Container.Widen = []kits.Widening{kits.Perf}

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
	counted := start("perf-tunnel", perf, t.TempDir())

	// The flags: gradus's profile, with its rules, and the device, beside the boundary of before.
	flags := dockerOut(t, "inspect", "--format", "{{json .HostConfig.SecurityOpt}} {{json .HostConfig.Devices}} {{.HostConfig.NetworkMode}} {{.HostConfig.ReadonlyRootfs}} {{json .HostConfig.CapDrop}}", wide)
	for _, want := range []string{"no-new-privileges", "seccomp=", `[\"clone\",\"setns\",\"unshare\"]`, `\"value\":262144`, `\"perf_event_open\"`, `\"errnoRet\":13`, "/dev/net/tun", " none true ", `["ALL"]`} {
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

	// With no perf, Docker's profile refuses perf_event_open by EPERM, aslr or not. With perf, alone
	// or not, a process opens the software clock of its own task, and of another process of the
	// container, pid 1; a counter of every process of a CPU, or of a cgroup, is refused by gradus's
	// rules, EACCES, where the kernel would have said EINVAL of a CPU it has not and EBADF of a
	// descriptor not open. The kernel has the last word on the rest: a machine whose
	// perf_event_paranoid refuses every event to a process with no capability, as Debian's patch of
	// 3 does, says EACCES to the first, which the test takes for the kernel's at 3 and above alone;
	// a machine with no counters of its hardware, a virtual one, says ENOENT or EOPNOTSUPP of the
	// cycles, and one whose counter of the core does not run the process counts 0: the test writes
	// each in its log as the measure of entry 44.
	call := perfCall(t, closed)
	for _, name := range []string{closed, randomized} {
		if out := count(t, name, call, softwareClock, "0", "-1", "8"); out != "refused 1" {
			t.Errorf("in %s, a process opens its own clock: %s", name, out)
		}
	}
	setting, _ := probe(counted, "cat /proc/sys/kernel/perf_event_paranoid")
	paranoid, err := strconv.Atoi(setting)
	if err != nil {
		t.Fatalf("perf_event_paranoid is %q: %v", setting, err)
	}
	for _, name := range []string{wide, counted} {
		switch out := count(t, name, call, softwareClock, "0", "-1", "8"); {
		case strings.HasPrefix(out, "opened "):
			if out := count(t, name, call, softwareClock, "1", "-1", "0"); !strings.HasPrefix(out, "opened ") {
				t.Errorf("in %s, a process does not open the clock of pid 1 of its container: %s", name, out)
			}
			switch out := count(t, name, call, hardwareCycles, "0", "-1", "8"); out {
			case "refused 2", "refused 95":
				t.Logf("entry 44, measured: this machine gives a container no counter of its hardware, the cycles %s", out)
			case "opened 0":
				t.Logf("entry 44, measured: the cycles of a process in %s counted 0, the counter of its core not running it", name)
			default:
				if !strings.HasPrefix(out, "opened ") {
					t.Errorf("in %s, a process counts its own cycles: %s", name, out)
				}
			}
		case out == "refused 13" && paranoid >= 3:
			t.Logf("entry 44, measured: this machine's kernel refuses every event to a process with no capability, "+
				"perf_event_paranoid %d; its own clock: %s", paranoid, out)
		default:
			t.Errorf("in %s, a process opens its own clock: %s; perf_event_paranoid %d", name, out, paranoid)
		}
		if out := count(t, name, call, softwareClock, "-1", "1000000", "0"); out != "refused 13" {
			t.Errorf("in %s, a counter of every process of a CPU: %s, want gradus's EACCES", name, out)
		}
		if out := count(t, name, call, softwareClock, "9999", "0", "4"); out != "refused 13" {
			t.Errorf("in %s, a counter of a cgroup: %s, want gradus's EACCES", name, out)
		}
	}
	if out, err := probe(counted, "setarch -R true"); err == nil {
		t.Errorf("a process turns off its randomization in a container widened by perf alone: %s", out)
	}
	if out, err := probe(counted, "unshare -Urn true"); err == nil {
		t.Errorf("unshare -Urn works in a container widened by perf alone: %s", out)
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

// The events the test opens, by perf_event_attr's type and config: the software clock of a task,
// which every kernel of perf has, and the cycles of the CPU, which a machine with no counters of
// its hardware has not.
const (
	softwareClock  = "1 1" // PERF_TYPE_SOFTWARE, PERF_COUNT_SW_TASK_CLOCK
	hardwareCycles = "0 0" // PERF_TYPE_HARDWARE, PERF_COUNT_HW_CPU_CYCLES
)

// counter is a program of Perl, which the image has as Debian's base does: it opens, by the call
// of its first argument, perf_event_open, an event of the type and the config of the next two, of
// the user's mode alone, for the pid on the cpu with the flags of the last three, counts a loop of
// its own and says "opened" and the count, or "refused" and the errno.
const counter = `my ($call, $type, $config, $pid, $cpu, $flags) = map { $_ + 0 } @ARGV;
my $attr = pack("LLQQQQQLLQ", $type, 64, $config, 0, 0, 0, 0x60, 0, 0, 0);
my $fd = syscall($call, $attr, $pid, $cpu, -1, $flags);
if ($fd < 0) { printf "refused %d\n", $! + 0; exit 0 }
my $sum = 0; $sum += $_ for 1 .. 3000000;
open(my $event, "<&=", $fd) or die "$!";
sysread($event, my $count, 8) == 8 or die "$!";
printf "opened %d\n", unpack("Q", $count);
`

// perfCall is the number of perf_event_open on the machine of the container.
func perfCall(t *testing.T, name string) string {
	t.Helper()
	machine, err := probe(name, "uname -m")
	switch {
	case err != nil:
		t.Fatalf("uname -m: %s, %v", machine, err)
	case machine == "x86_64":
		return "298"
	case machine == "aarch64":
		return "241"
	}
	t.Fatalf("the test does not know the number of perf_event_open on %s", machine)
	return ""
}

// count runs counter in the container as its user, for the event, the pid, the cpu and the flags.
func count(t *testing.T, name, call, event, pid, cpu, flags string) string {
	t.Helper()
	args := append([]string{"exec", name, "perl", "-e", counter, call}, strings.Fields(event)...)
	cmd, err := cli.Command(context.Background(), nil, append(args, pid, cpu, flags)...)
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the counter in %s: %s, %v", name, out, err)
	}
	return strings.TrimSpace(string(out))
}
