//go:build unix

package container

import (
	"context"
	"errors"
	"io"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
)

// openTestRelay opens a relay through the fake docker, whose exec runs the script given, and gives
// it with a channel closed once its process has ended.
func openTestRelay(t *testing.T, f *fakeDocker, exec string) (*relayConn, <-chan struct{}) {
	t.Helper()
	f.write("exec.sh", exec)
	ended := make(chan struct{})
	conn, err := openRelay(context.Background(), f.cli, "gradus-course-1000-x", func() { close(ended) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, ended
}

func TestARelayIsAConnectionThroughDockerExec(t *testing.T) {
	f := newFakeDocker(t)
	// The relay of the fake echoes what it is given, as a socket that answers in kind.
	conn, ended := openTestRelay(t, f, `printf '%s\n' "$@" > "$dir/exec-args"; exec cat`)
	if _, err := conn.Write([]byte("GET /healthz\n")); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len("GET /healthz\n"))
	if _, err := io.ReadFull(conn, got); err != nil || string(got) != "GET /healthz\n" {
		t.Fatalf("the relay gave %q, %v", got, err)
	}
	want := []string{"exec", "--interactive", "gradus-course-1000-x", "/usr/lib/code-server/lib/node", "-e", relayScript, "/run/ide/ide.sock"}
	if args := f.lines("exec-args"); !slices.Equal(args, want) {
		t.Errorf("docker was run with\n%q\nwant\n%q", args, want)
	}
	if conn.RemoteAddr().String() != "gradus-course-1000-x:/run/ide/ide.sock" || conn.LocalAddr().Network() != "docker-exec" {
		t.Errorf("the relay's ends are %v and %v", conn.LocalAddr(), conn.RemoteAddr())
	}

	// A deadline holds.
	if err := conn.SetReadDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	var timeout net.Error
	if _, err := conn.Read(got); !errors.As(err, &timeout) || !timeout.Timeout() {
		t.Errorf("a read past its deadline gave %v, want a timeout", err)
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}
	if err := conn.SetWriteDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}

	// Closed, its input ends, and so does the relay.
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the relay did not end once its connection was closed")
	}
	if err := conn.Close(); !errors.Is(err, net.ErrClosed) {
		t.Errorf("a second close gave %v", err)
	}
}

func TestARelayThatDoesNotEndIsInterrupted(t *testing.T) {
	saved := closeGrace
	closeGrace = 100 * time.Millisecond
	t.Cleanup(func() { closeGrace = saved })

	f := newFakeDocker(t)
	// A relay that does not read its input, and so does not see it end.
	conn, ended := openTestRelay(t, f, `exec sleep 30`)
	began := time.Now()
	_ = conn.Close()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the relay was not interrupted")
	}
	if elapsed := time.Since(began); elapsed < closeGrace {
		t.Errorf("the relay was interrupted after %v, before its grace", elapsed)
	}
}

func TestARelayThatEndsIsReadToItsEnd(t *testing.T) {
	f := newFakeDocker(t)
	conn, _ := openTestRelay(t, f, `echo "connect ENOENT /run/ide/ide.sock" >&2; exit 1`)
	if got, err := io.ReadAll(conn); err != nil || len(got) != 0 {
		t.Errorf("a relay that failed gave %q, %v, want the end of its output", got, err)
	}
}

func TestNoRelayWithNoDockerOrToAContainerThatStops(t *testing.T) {
	if _, err := openRelay(context.Background(), docker.CLI{Binary: filepath.Join(t.TempDir(), "docker")}, "x", func() {}); err == nil {
		t.Error("a relay started with no docker")
	}
	m := manager(t, time.Minute)
	m.docker.write("exec.sh", "exec cat")
	b := &box{name: "x", ctx: context.Background(), stopping: true}
	if _, err := m.relay(context.Background(), b); !errors.Is(err, errStopped) {
		t.Errorf("a relay to a container that stops gave %v", err)
	}
	b.stopping = false
	conn, err := m.relay(context.Background(), b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("x\n")); err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadFull(conn, make([]byte, 2)); err != nil || got != 2 {
		t.Fatalf("the relay gave %d bytes, %v", got, err)
	}
	_ = conn.Close()
	if !strings.Contains(strings.Join(m.docker.lines("calls"), "\n"), "exec --interactive x") {
		t.Errorf("the relay did not run docker exec: %q", m.docker.lines("calls"))
	}
}
