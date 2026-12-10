//go:build docker

package container_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/server"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
)

// The test with Docker runs a course's container from the image gradus builds, behind gradus's own
// server, on a machine whose daemon answers — `just ci-image`, in the dev container and in the job
// "Course image" of CI —, and checks what entry 35 asks of it: the bridge, the checks of Host and
// Origin, a file of workspace/, the boundary inside, the learner's files, a crash, the grace, the
// stop with gradus, and the containers a gradus before left.

var cli = docker.CLI{}

// builtImage is the builder of the image for the learner, the image built, from BuildKit's cache if
// it has it.
func builtImage(t *testing.T, ctx context.Context, uid, gid int) *image.Builder {
	t.Helper()
	b := image.NewBuilder(ctx, image.Config{Docker: cli, UID: uid, GID: gid})
	if b.State(ctx).State == image.Built {
		return b
	}
	if got := b.Build(ctx); got.State != image.Building {
		t.Fatalf("the build began as %+v", got)
	}
	changed, stop := b.Watch()
	defer stop()
	deadline := time.After(20 * time.Minute)
	for {
		switch state := b.State(ctx); state.State {
		case image.Built:
			return b
		case image.Building:
		default:
			t.Fatalf("the build ended %s: %s\n%s", state.State, state.Error, strings.Join(state.Output, "\n"))
		}
		select {
		case <-changed:
		case <-deadline:
			t.Fatal("the build did not end in 20 minutes")
		}
	}
}

// dockerOut runs docker and gives its stdout, trimmed.
func dockerOut(t *testing.T, args ...string) string {
	t.Helper()
	out, err := cli.Run(context.Background(), args...)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// inside runs the shell's command in the container, as its user, and gives what it wrote.
func inside(t *testing.T, name, command string) string {
	t.Helper()
	cmd, err := cli.Command(context.Background(), nil, "exec", name, "sh", "-c", command)
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", command, err, out)
	}
	return strings.TrimSpace(string(out))
}

// exists says whether a container of the name is there, running or not.
func exists(t *testing.T, name string) bool {
	t.Helper()
	return dockerOut(t, "ps", "--all", "--quiet", "--filter", "name=^"+name+"$") != ""
}

// gradus is a gradus of the test's own: its address, its folder of courses, its stop, and where
// Serve's result comes.
type gradus struct {
	addr    string
	store   *course.Store
	manager *container.Manager
	stop    context.CancelFunc
	served  chan error
}

func startGradus(t *testing.T, images *image.Builder, uid, gid int, grace time.Duration) *gradus {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	manager := container.NewManager(ctx, container.Config{Docker: cli, UID: uid, GID: gid, Images: images, Grace: grace})
	store := course.NewStore(filepath.Join(t.TempDir(), "courses"))
	tu := tutor.New(ctx, store, &fake.Provider{})
	listener, err := server.Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	g := &gradus{addr: listener.Addr().String(), store: store, manager: manager, stop: cancel, served: make(chan error, 1)}
	go func() { g.served <- server.Serve(ctx, listener, tu, images, manager) }()
	t.Cleanup(func() {
		cancel()
		if err := <-g.served; err != nil {
			t.Log(err)
		}
	})
	return g
}

// request sends a request to gradus with the headers, and gives the answer.
func (g *gradus) request(t *testing.T, method, path, body string, header map[string]string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, "http://"+g.addr+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	for name, value := range header {
		if name == "Host" {
			request.Host = value
		} else {
			request.Header.Set(name, value)
		}
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response
}

// ide is the state of the course's IDE.
func (g *gradus) ide(t *testing.T, id string) map[string]any {
	t.Helper()
	var state map[string]any
	if err := json.NewDecoder(g.request(t, http.MethodGet, "/api/courses/"+id+"/ide", "", nil).Body).Decode(&state); err != nil {
		t.Fatal(err)
	}
	return state
}

// until waits for the course's IDE to be in the state, and gives it.
func (g *gradus) until(t *testing.T, id, want string, within time.Duration) map[string]any {
	t.Helper()
	deadline := time.Now().Add(within)
	for {
		state := g.ide(t, id)
		if state["state"] == want {
			return state
		}
		if time.Now().After(deadline) {
			t.Fatalf("the IDE is %v, want %s", state, want)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// page opens the stream of the course's events, a page of the course, and gives its close.
func (g *gradus) page(t *testing.T, id string) func() {
	t.Helper()
	response := g.request(t, http.MethodGet, "/api/courses/"+id+"/events", "", nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("the stream of the course is %d", response.StatusCode)
	}
	return func() { _ = response.Body.Close() }
}

// upgrade asks gradus for a WebSocket of code-server with the headers, and gives the status.
func (g *gradus) upgrade(t *testing.T, id string, header map[string]string) int {
	t.Helper()
	conn, err := net.Dial("tcp", g.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	host := g.addr
	if h, ok := header["Host"]; ok {
		host = h
	}
	request := "GET /ide/" + id + "/?reconnectionToken=" + strconv.FormatInt(time.Now().UnixNano(), 10) +
		"&reconnection=false&skipWebSocketFrames=false HTTP/1.1\r\nHost: " + host +
		"\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n"
	if origin, ok := header["Origin"]; ok {
		request += "Origin: " + origin + "\r\n"
	}
	if _, err := io.WriteString(conn, request+"\r\n"); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	response, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode
}

func TestTheContainerOfACourseThroughGradus(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	// Variables of an engine and of a key in gradus's environment: none reaches the container. The
	// values are dummies.
	for _, name := range []string{"ANTHROPIC_API_KEY", "GRADUS_API_KEY", "OPENAI_API_KEY", "CLAUDE_CONFIG_DIR", "CODEX_HOME"} {
		t.Setenv(name, "dummy-of-the-test")
	}
	images := builtImage(t, context.Background(), uid, gid)
	dockerOut(t, "image", "inspect", images.Image())

	// Containers a gradus before left: of this uid and a gradus that has ended, removed when gradus
	// starts; of this uid and a gradus that runs — a process of the test's own —, or of another uid,
	// kept.
	livingGradus := exec.Command("sleep", "300")
	if err := livingGradus.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = livingGradus.Process.Kill()
		_ = livingGradus.Wait()
	})
	ended := exec.Command("true")
	if err := ended.Run(); err != nil {
		t.Fatal(err)
	}
	suffix := strconv.FormatInt(time.Now().UnixNano(), 36)
	ours, live, theirs := "gradus-test-left-"+suffix, "gradus-test-live-"+suffix, "gradus-test-other-"+suffix
	for name, labels := range map[string][2]int{ours: {uid, ended.Process.Pid}, live: {uid, livingGradus.Process.Pid}, theirs: {uid + 1, ended.Process.Pid}} {
		dockerOut(t, "create", "--name", name, "--label", container.Label,
			"--label", container.UIDLabel+"="+strconv.Itoa(labels[0]), "--label", container.PIDLabel+"="+strconv.Itoa(labels[1]),
			"--network", "none", "--entrypoint", "true", images.Image())
		t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", name) })
	}

	g := startGradus(t, images, uid, gid, 2*time.Second)
	created, err := g.store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	name := container.Name(uid, id)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", name) })

	deadline := time.Now().Add(30 * time.Second)
	for exists(t, ours) && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	if exists(t, ours) || !exists(t, live) || !exists(t, theirs) {
		t.Errorf("at gradus's start the container of a gradus ended is there: %v; of a gradus that runs: %v; of another uid: %v, want gone, kept and kept", exists(t, ours), exists(t, live), exists(t, theirs))
	}

	// Before a start, the IDE is the image built; the bridge starts nothing.
	if state := g.ide(t, id); state["state"] != image.Built || state["address"] != nil {
		t.Errorf("before a start the IDE is %v", state)
	}
	if got := g.request(t, http.MethodGet, "/ide/"+id+"/", "", nil).StatusCode; got != http.StatusServiceUnavailable || exists(t, name) {
		t.Errorf("the bridge before a start is %d, and a container is there: %v", got, exists(t, name))
	}

	closePage := g.page(t, id)
	if got := g.request(t, http.MethodPost, "/api/courses/"+id+"/ide", "{}", nil).StatusCode; got != http.StatusAccepted {
		t.Fatalf("the start is %d, want 202", got)
	}
	running := g.until(t, id, container.Running, 2*time.Minute)
	if running["address"] != "/ide/"+id+"/" {
		t.Errorf("the running IDE is %v, want its address", running)
	}

	// The workbench of code-server through the bridge, with its own headers, not gradus's.
	workbench := g.request(t, http.MethodGet, "/ide/"+id+"/?folder=/workspace", "", nil)
	body, _ := io.ReadAll(workbench.Body)
	if workbench.StatusCode != http.StatusOK || !strings.Contains(string(body), "workbench") {
		t.Errorf("the workbench is %d:\n%.300s", workbench.StatusCode, body)
	}
	// code-server's policy as it gave it, and only the bridge's frame-ancestors beside it.
	if policies := workbench.Header.Values("Content-Security-Policy"); len(policies) != 2 || !strings.Contains(policies[0], "script-src") ||
		policies[1] != "frame-ancestors 'self'" || workbench.Header.Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Errorf("the workbench's policies are %q, and X-Frame-Options %q", policies, workbench.Header.Get("X-Frame-Options"))
	}

	// Host and Origin.
	if got := g.request(t, http.MethodGet, "/ide/"+id+"/", "", map[string]string{"Host": "evil.example:" + strings.Split(g.addr, ":")[1]}).StatusCode; got != http.StatusMisdirectedRequest {
		t.Errorf("the bridge at a foreign Host is %d, want 421", got)
	}
	if got := g.upgrade(t, id, map[string]string{"Origin": "http://" + g.addr}); got != http.StatusSwitchingProtocols {
		t.Errorf("a WebSocket of gradus's own page is %d, want 101", got)
	}
	_, port, _ := net.SplitHostPort(g.addr)
	if got := g.upgrade(t, id, map[string]string{"Host": "localhost:" + port, "Origin": "http://localhost:" + port}); got != http.StatusSwitchingProtocols {
		t.Errorf("a WebSocket of gradus's own page at localhost is %d, want 101", got)
	}
	for _, header := range []map[string]string{{}, {"Origin": "null"}, {"Origin": "http://127.0.0.1:1"}, {"Origin": "https://evil.example"}} {
		if got := g.upgrade(t, id, header); got != http.StatusForbidden {
			t.Errorf("a WebSocket with %v is %d, want 403", header, got)
		}
	}
	if got := g.upgrade(t, id, map[string]string{"Host": "evil.example:" + port, "Origin": "http://evil.example:" + port}); got != http.StatusMisdirectedRequest {
		t.Errorf("a WebSocket of DNS rebinding is %d, want 421", got)
	}

	// A file of workspace/ comes in an opaque origin, with no script.
	workspace := course.WorkspacePath(g.store.Folder(id))
	if err := os.WriteFile(filepath.Join(workspace, "x.html"), []byte("<script>alert(1)</script>"), 0o644); err != nil {
		t.Fatal(err)
	}
	file := g.request(t, http.MethodGet, "/ide/"+id+"/vscode-remote-resource?path=/workspace/x.html", "", nil)
	if policy := file.Header.Get("Content-Security-Policy"); file.StatusCode != http.StatusOK || !strings.Contains(policy, "sandbox") ||
		file.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("a file of workspace/ is %d with %q and %q", file.StatusCode, policy, file.Header.Get("X-Content-Type-Options"))
	}

	// Inside: the learner's uid, no capability, a read-only root, no network but lo, nothing of the
	// learner's home or of an engine.
	if got := inside(t, name, "id -u; id -g"); got != strconv.Itoa(uid)+"\n"+strconv.Itoa(gid) {
		t.Errorf("inside, the user is %q", got)
	}
	// Docker's init is the first process, and code-server its child: neither has a capability.
	const codeServer = "$(pgrep -o -f /usr/lib/code-server/lib/node)"
	if got := inside(t, name, "cat /proc/1/comm"); got != "docker-init" {
		t.Errorf("inside, the first process is %q, want Docker's init", got)
	}
	for _, process := range []string{"1", codeServer} {
		if got := inside(t, name, "grep -E '^(CapEff|CapBnd|NoNewPrivs)' /proc/"+process+"/status | tr -s '\t' ' '"); got != "CapEff: 0000000000000000\nCapBnd: 0000000000000000\nNoNewPrivs: 1" {
			t.Errorf("inside, %s has\n%s", process, got)
		}
	}
	// A process a shell leaves behind is reaped once it ends, by the init: no zombie stays.
	if got := inside(t, name, "sh -c 'sleep 1 &'; sleep 2; ps -eo stat= | grep -c '^Z' || true"); got != "0" {
		t.Errorf("inside, %s zombies are left", got)
	}
	if got := inside(t, name, "awk '$2 == \"/\" {print $4}' /proc/mounts | cut -d, -f1; ls /sys/class/net"); got != "ro\nlo" {
		t.Errorf("inside, the root and the network are %q, want ro and lo", got)
	}
	home, _ := os.UserHomeDir()
	inside(t, name, fmt.Sprintf("test ! -e %q && test ! -e \"$HOME/.claude\" && test ! -e \"$HOME/.codex\" && test ! -e /var/run/docker.sock", home))
	for _, process := range []string{"self", "1", codeServer} {
		if got := inside(t, name, "tr '\\0' '\\n' < /proc/"+process+"/environ | cut -d= -f1 | grep -E 'ANTHROPIC|CLAUDE|CODEX|OPENAI|GRADUS|SSH_AUTH_SOCK' || true"); got != "" {
			t.Errorf("inside, %s has the variables %q", process, got)
		}
	}

	// A file written in the container, as its terminal writes it, is the learner's.
	inside(t, name, "echo made > /workspace/from-inside && mkdir /workspace/folder-inside")
	for _, made := range []string{"from-inside", "folder-inside"} {
		info, err := os.Stat(filepath.Join(workspace, made))
		if err != nil {
			t.Fatal(err)
		}
		if owner := info.Sys().(*syscall.Stat_t); int(owner.Uid) != uid || int(owner.Gid) != gid {
			t.Errorf("%s is %d:%d's, want the learner's", made, owner.Uid, owner.Gid)
		}
	}

	// A container that ends by itself has crashed, with its code and its log; it is started again.
	dockerOut(t, "kill", name)
	crashed := g.until(t, id, container.Crashed, 30*time.Second)
	if crashed["exitCode"] != float64(137) || crashed["address"] != "/ide/"+id+"/" || crashed["output"] == nil {
		t.Errorf("the crash is %v", crashed)
	}
	if got := g.request(t, http.MethodPost, "/api/courses/"+id+"/ide", "{}", nil).StatusCode; got != http.StatusAccepted {
		t.Fatalf("the start again is %d, want 202", got)
	}
	g.until(t, id, container.Running, 2*time.Minute)

	// The last page gone, the container stops after its grace.
	closePage()
	deadline = time.Now().Add(30 * time.Second)
	for exists(t, name) && time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	if exists(t, name) {
		t.Fatal("the container is there after its grace with no page open")
	}
	if state := g.ide(t, id); state["state"] != image.Built {
		t.Errorf("after the stop the IDE is %v", state)
	}

	// Started again, it stops with gradus, and leaves no relay.
	g.page(t, id)
	if got := g.request(t, http.MethodPost, "/api/courses/"+id+"/ide", "{}", nil).StatusCode; got != http.StatusAccepted {
		t.Fatalf("the third start is %d, want 202", got)
	}
	g.until(t, id, container.Running, 2*time.Minute)
	g.stop()
	select {
	case err := <-g.served:
		g.served <- err
		if err != nil {
			t.Errorf("the stop says %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("gradus did not stop")
	}
	if exists(t, name) {
		t.Error("the container is there after gradus stopped")
	}
}
