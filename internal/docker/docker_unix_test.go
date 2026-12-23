//go:build unix

package docker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// What follows runs a fake docker: a shell script that does what the test says, with no daemon.

// fake writes a docker whose body is the script's, and returns the CLI that runs it and a folder
// the script may write in, $OUT.
func fake(t *testing.T, body string) (CLI, string) {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	script := fmt.Sprintf("#!/bin/sh\nOUT='%s'\n%s\n", out, body)
	binary := filepath.Join(dir, "docker")
	if err := os.WriteFile(binary, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return CLI{Binary: binary, Environ: func() []string { return []string{"PATH=" + os.Getenv("PATH"), "DOCKER_HOST=unix:///learner.sock"} }}, out
}

// What `docker version --format '{{json .}}'` gave on 2026-12-23, cut short: Docker's program and daemon,
// Podman's program — 4.9.3, of Ubuntu's podman-docker, and 6.2.1 —, and Docker's program that reaches
// Podman's service.
const (
	dockers     = `{"Client":{"Platform":{"Name":"Docker Engine - Community"},"Version":"29.10.1","ApiVersion":"1.57","BuildTime":"Tue Nov 24 19:47:54 2026","Context":"default"},"Server":{"Platform":{"Name":"Docker Engine - Community"},"Version":"29.10.1","Components":[{"Name":"Engine","Version":"29.10.1","Details":{"ApiVersion":"1.57"}},{"Name":"containerd","Version":"v2.4.2"},{"Name":"runc","Version":"1.5.3"}]}}`
	podman4     = `{"Client":{"APIVersion":"4.9.3","Version":"4.9.3","GoVersion":"go1.22.2","GitCommit":"","BuiltTime":"Thu Jan  1 00:00:00 1970","Built":0,"OsArch":"linux/amd64","Os":"linux"}}`
	podman6     = `{"Client":{"APIVersion":"6.2.1","Version":"6.2.1","GoVersion":"go1.27.4-X:nodwarf5","GitCommit":"3471162efb28760529d852706c493c29245def6d","BuiltTime":"Tue Nov 24 00:00:00 2026","Built":1795478400,"BuildOrigin":"Fedora Project","OsArch":"linux/amd64","Os":"linux"}}`
	podmansSock = `{"Client":{"Platform":{"Name":"Docker Engine - Community"},"Version":"29.10.1","ApiVersion":"1.41","BuildTime":"Tue Nov 24 19:47:54 2026","Context":"default"},"Server":{"Platform":{"Name":"linux/amd64/ubuntu-24.04"},"Version":"4.9.3","Components":[{"Name":"Podman Engine","Version":"4.9.3","Details":{"APIVersion":"4.9.3"}},{"Name":"Conmon","Version":"conmon version 2.1.10, commit: unknown"}]}}`
)

// Podman answers as Docker does, and is told by its answer: its own program by the name docker, whose
// package says on stderr that it is not Docker's, and its service behind Docker's program.
func TestPodmanInDockersPlaceIsUnsupported(t *testing.T) {
	for name, said := range map[string]string{"4.9.3": podman4, "6.2.1": podman6, "its service": podmansSock} {
		cli, _ := fake(t, `echo 'Emulate Docker CLI using podman. Create /etc/containers/nodocker to quiet msg.' >&2; echo '`+said+`'`)
		if got := cli.Probe(context.Background()); got.Status != Unsupported || got.Cause != CausePodman || !strings.Contains(got.Detail, "Podman") {
			t.Errorf("%s: the probe found %+v", name, got)
		}
	}
}

func TestARootlessDockerIsAskedFor(t *testing.T) {
	for body, want := range map[string]bool{
		`[ "$*" = "info --format {{json .SecurityOptions}}" ] && echo '["name=seccomp,profile=builtin","name=rootless","name=cgroupns"]'`: true,
		`echo '["name=seccomp,profile=builtin","name=cgroupns"]'`:                                                                         false,
		`echo null`:                        false,
		`echo what`:                        false,
		`echo '["name=rootless"]'; exit 1`: false,
	} {
		cli, _ := fake(t, body)
		if got := cli.Rootless(context.Background()); got != want {
			t.Errorf("%s: rootless is %v", body, got)
		}
	}
}

func TestAProbeTellsTheStateOfDocker(t *testing.T) {
	cases := []struct {
		body   string
		status Status
		detail string
	}{
		{`[ "$*" = "version --format {{json .}}" ] && echo '` + dockers + `'`, OK, ""},
		{`echo 29.10.1`, OK, ""},
		{`echo 'permission denied while trying to connect to the docker API at unix:///var/run/docker.sock' >&2; exit 1`, NoAccess, "permission denied while trying"},
		{`echo 'Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?' >&2; exit 1`, NoDocker, "Cannot connect to the Docker daemon"},
	}
	for _, c := range cases {
		cli, _ := fake(t, c.body)
		got := cli.Probe(context.Background())
		if got.Status != c.status || !strings.Contains(got.Detail, c.detail) {
			t.Errorf("%s: the probe found %+v, want %s and %q", c.body, got, c.status, c.detail)
		}
	}
}

func TestADaemonThatDoesNotAnswerIsNoDocker(t *testing.T) {
	saved := Timeout
	Timeout = 200 * time.Millisecond
	t.Cleanup(func() { Timeout = saved })

	cli, _ := fake(t, `exec sleep 30`)
	began := time.Now()
	got := cli.Probe(context.Background())
	if got.Status != NoDocker || !strings.Contains(got.Detail, "did not answer in 200ms") {
		t.Errorf("the probe found %+v, want no Docker that did not answer", got)
	}
	if elapsed := time.Since(began); elapsed > 5*time.Second {
		t.Errorf("the probe took %v", elapsed)
	}
}

func TestNoDockerInPathIsNoDocker(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	got := CLI{}.Probe(context.Background())
	if got.Status != NoDocker || got.Detail != ErrNotFound.Error() {
		t.Errorf("the probe found %+v, want no Docker, %q", got, ErrNotFound)
	}
	if _, err := (CLI{}).ImageExists(context.Background(), "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an image looked for with no docker gives %v", err)
	}
}

func TestDockerInPathIsFound(t *testing.T) {
	cli, _ := fake(t, `echo 29.10.1`)
	t.Setenv("PATH", filepath.Dir(cli.Binary))
	if got := (CLI{}).Probe(context.Background()); got.Status != OK {
		t.Errorf("the probe of docker in PATH found %+v", got)
	}
}

func TestAnImageIsLookedFor(t *testing.T) {
	cases := []struct {
		body   string
		exists bool
		err    string
	}{
		{`[ "$*" = "image inspect --format {{.Id}} gradus-course:1" ] && echo sha256:0123`, true, ""},
		{`echo 'Error response from daemon: No such image: gradus-course:1' >&2; exit 1`, false, ""},
		{`echo 'Cannot connect to the Docker daemon' >&2; exit 1`, false, "docker image inspect --format {{.Id}} gradus-course:1 exited with 1: Cannot connect to the Docker daemon"},
	}
	for _, c := range cases {
		cli, _ := fake(t, c.body)
		exists, err := cli.ImageExists(context.Background(), "gradus-course:1")
		if exists != c.exists || (err == nil) != (c.err == "") || (err != nil && err.Error() != c.err) {
			t.Errorf("%s: %v, %v; want %v, %q", c.body, exists, err, c.exists, c.err)
		}
	}
}

func TestACommandRunsInTheLearnersEnvironmentWithWhatIsAdded(t *testing.T) {
	cli, out := fake(t, `env > "$OUT/env"; printf '%s\n' "$@" > "$OUT/args"`)
	cmd, err := cli.Command(context.Background(), []string{"DOCKER_BUILDKIT=1"}, "build", "-")
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	env, _ := os.ReadFile(filepath.Join(out, "env"))
	lines := strings.Split(string(env), "\n")
	for _, want := range []string{"DOCKER_HOST=unix:///learner.sock", "DOCKER_BUILDKIT=1"} {
		if !slices.Contains(lines, want) {
			t.Errorf("the environment of docker has no %s: %s", want, env)
		}
	}
	if args, _ := os.ReadFile(filepath.Join(out, "args")); string(args) != "build\n-\n" {
		t.Errorf("the arguments are %q", args)
	}
}

func TestAFailedCommandSaysWhatDockerSaid(t *testing.T) {
	cli, _ := fake(t, `echo out; echo '  it broke  ' >&2; exit 3`)
	_, err := cli.Run(context.Background(), "info")
	failed := new(Error)
	if !errors.As(err, &failed) || failed.ExitCode != 3 || failed.Stderr != "it broke" {
		t.Fatalf("the error is %#v", err)
	}
	if err.Error() != "docker info exited with 3: it broke" {
		t.Errorf("the error says %q", err)
	}
	cli.Binary = filepath.Join(t.TempDir(), "none")
	if _, err := cli.Run(context.Background(), "info"); err == nil || errors.As(err, &failed) && failed.ExitCode == 3 {
		t.Errorf("a docker that cannot start gives %v", err)
	}
}

func TestACancelledCommandIsInterruptedWithWhatItStarted(t *testing.T) {
	// docker runs a build by its plugin, a child in the foreground: both are interrupted, as by
	// Ctrl+C in a terminal.
	cli, out := fake(t, `trap 'echo interrupted > "$OUT/signal"; exit 130' INT
sh -c 'trap "echo interrupted > \"$OUT/child\"; exit 130" INT; echo > "$OUT/ready"; while :; do sleep 0.05; done'`)
	ctx, cancel := context.WithCancel(context.Background())
	cmd, err := cli.Command(ctx, []string{"OUT=" + out}, "build")
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); ; {
		if _, err := os.Stat(filepath.Join(out, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the script did not start its child")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	_ = cmd.Wait()
	for _, name := range []string{"signal", "child"} {
		if signal, _ := os.ReadFile(filepath.Join(out, name)); string(signal) != "interrupted\n" {
			t.Errorf("%s: not interrupted, %q", name, signal)
		}
	}
}

func TestACommandThatIgnoresTheInterruptIsKilledWithItsGroup(t *testing.T) {
	saved := stopDelay
	stopDelay = 300 * time.Millisecond
	t.Cleanup(func() { stopDelay = saved })

	// docker and its plugin both ignore the interrupt: the whole group is killed after stopDelay.
	cli, out := fake(t, `trap '' INT
sh -c 'trap "" INT; echo $$ > "$OUT/child"; while :; do sleep 0.05; done' &
wait`)
	ctx, cancel := context.WithCancel(context.Background())
	cmd, err := cli.Command(ctx, []string{"OUT=" + out}, "build")
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var child int
	for deadline := time.Now().Add(5 * time.Second); child == 0; {
		content, _ := os.ReadFile(filepath.Join(out, "child"))
		_, _ = fmt.Sscanf(string(content), "%d", &child)
		if time.Now().After(deadline) {
			t.Fatal("the script did not start its child")
		}
		time.Sleep(10 * time.Millisecond)
	}
	began := time.Now()
	cancel()
	_ = cmd.Wait()
	for deadline := time.Now().Add(3 * time.Second); syscall.Kill(child, 0) == nil; {
		if time.Now().After(deadline) {
			t.Fatalf("the child of docker outlived the cancel by %v", time.Since(began))
		}
		time.Sleep(10 * time.Millisecond)
	}
	if elapsed := time.Since(began); elapsed > 2*time.Second {
		t.Errorf("the group was killed %v after the cancel, want about %v", elapsed, stopDelay)
	}
}

func TestAProbeStoppedByItsCallerSaysSo(t *testing.T) {
	cli, _ := fake(t, `exec sleep 30`)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	got := cli.Probe(ctx)
	if got.Status != NoDocker || !strings.HasPrefix(got.Detail, "the probe of Docker was stopped: ") {
		t.Errorf("a probe whose caller stopped found %+v, want that it was stopped", got)
	}
}

func TestADaemonThatAnswersWithAnErrorSaysWhat(t *testing.T) {
	say := "Error response from daemon: client version 1.58 is too new. Maximum supported API version is 1.57"
	cli, _ := fake(t, `echo '`+say+`' >&2; exit 1`)
	if got := cli.Probe(context.Background()); got.Status != NoDocker || got.Detail != say {
		t.Errorf("the probe found %+v, want what the daemon said", got)
	}
	cli, _ = fake(t, `exit 1`)
	if got := cli.Probe(context.Background()); got.Status != NoDocker || got.Detail != "docker version --format {{json .}} exited with 1" {
		t.Errorf("a docker that said nothing: %+v", got)
	}
}

func TestALookForAnImageHasItsTimeout(t *testing.T) {
	saved := Timeout
	Timeout = 200 * time.Millisecond
	t.Cleanup(func() { Timeout = saved })

	cli, _ := fake(t, `exec sleep 30`)
	began := time.Now()
	exists, err := cli.ImageExists(context.Background(), "gradus-course:1")
	if exists || err == nil || err.Error() != "the daemon did not answer in 200ms whether it holds gradus-course:1" {
		t.Errorf("a daemon that does not answer: %v, %v", exists, err)
	}
	if elapsed := time.Since(began); elapsed > 5*time.Second {
		t.Errorf("the look took %v", elapsed)
	}
}
