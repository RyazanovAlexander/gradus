//go:build docker

package container_test

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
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
	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/internal/server"
	"github.com/RyazanovAlexander/gradus/internal/settings"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The test with Docker runs a course's container from the image gradus builds, behind gradus's own
// server, on a machine whose daemon answers — `just ci-image`, in the dev container and in the job
// "Course image" of CI —, and checks what entry 35 asks of it: the bridge, the checks of Host and
// Origin, a file of workspace/, the boundary inside, the learner's files, a crash, the grace, the
// stop with gradus, and the containers a gradus before left.

var cli = docker.CLI{}

// builtImage are the builders of the images of the kits of the binary for the learner, the image of
// the kit the tests run in (goKit) built, from BuildKit's cache if it has it.
func builtImage(t *testing.T, ctx context.Context, uid, gid int) *image.Builders {
	t.Helper()
	all := image.NewBuilders(ctx, image.Config{Docker: cli, UID: uid, GID: gid})
	build(t, ctx, all.Of(goKit(t)))
	return all
}

// build builds the image of the builder b unless it is built, from BuildKit's cache if it has it,
// and waits for the build: until a minute before the test's own deadline, go test's -timeout, so
// that the image of a kit that builds for hours, `ci: false`, is waited for as long as `just
// ci-image` gives it; 20 minutes with no deadline.
func build(t *testing.T, ctx context.Context, b *image.Builder) {
	t.Helper()
	if b.State(ctx).State == image.Built {
		return
	}
	if got := b.Build(ctx); got.State != image.Building {
		t.Fatalf("the build began as %+v", got)
	}
	changed, stop := b.Watch()
	defer stop()
	wait := 20 * time.Minute
	if end, ok := t.Deadline(); ok {
		wait = max(time.Until(end)-time.Minute, time.Minute)
	}
	deadline := time.After(wait)
	for {
		switch state := b.State(ctx); state.State {
		case image.Built:
			return
		case image.Building:
		default:
			t.Fatalf("the build ended %s: %s\n%s", state.State, state.Error, strings.Join(state.Output, "\n"))
		}
		select {
		case <-changed:
		case <-deadline:
			t.Fatalf("the build did not end in %v", wait.Round(time.Minute))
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
	token   token.Token
	store   *course.Store
	manager *container.Manager
	stop    context.CancelFunc
	served  chan error
}

func startGradus(t *testing.T, images *image.Builders, uid, gid int, grace time.Duration) *gradus {
	t.Helper()
	return startGradusOn(t, filepath.Join(t.TempDir(), "courses"), images, uid, gid, grace)
}

// startGradusOn is startGradus over the folder of courses, with the learner's own kits in it.
func startGradusOn(t *testing.T, courses string, images *image.Builders, uid, gid int, grace time.Duration) *gradus {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	registry := kits.NewRegistry(kits.Builtin, kits.OwnFolder(courses))
	manager := container.NewManager(ctx, container.Config{Docker: cli, UID: uid, GID: gid, Images: images, Grace: grace,
		Named: func(id string) kits.Named { return registry.Now().Named(id) }})
	store := course.NewStore(courses)
	tu := tutor.New(ctx, store, &fake.Provider{}, registry)
	tu.Execute(manager, "")
	env := example.New(ctx, images, registry, courses)
	env.Execute(manager)
	key, err := token.Load(courses, t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := server.Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	g := &gradus{addr: listener.Addr().String(), token: key, store: store, manager: manager, stop: cancel, served: make(chan error, 1)}
	go func() {
		g.served <- server.Serve(ctx, listener, tu, env, manager, settings.NewKeeper(t.TempDir(), settings.Settings{Provider: "fake"}, settings.Settings{}, func(settings.Settings) bool { return false }, nil, nil), key)
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-g.served; err != nil {
			t.Log(err)
		}
	})
	return g
}

// request sends a request to gradus with the headers and, but at another host, its token, and gives the
// answer.
func (g *gradus) request(t *testing.T, method, path, body string, header map[string]string) *http.Response {
	t.Helper()
	request, err := http.NewRequest(method, "http://"+g.addr+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if header["Host"] == "" {
		g.token.Authorize(request.Header)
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

// ideHost is the host of the origin of the course's IDE.
func (g *gradus) ideHost(id string) string {
	return id + ".localhost" + g.addr[strings.LastIndex(g.addr, ":"):]
}

// idePath is the path of the course's IDE on that origin, with its key.
func (g *gradus) idePath(id string) string {
	return "/ide/" + id + "/" + g.token.Key("ide:"+id) + "/"
}

// upgrade asks gradus for a WebSocket of code-server, at the host of the course's IDE unless the
// headers name another, with the headers, and gives the status.
func (g *gradus) upgrade(t *testing.T, id string, header map[string]string) int {
	t.Helper()
	conn, err := net.Dial("tcp", g.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	host := g.ideHost(id)
	if h, ok := header["Host"]; ok {
		host = h
	}
	// The key of the handshake, base64 of 16 bytes, made here: written out, gitleaks takes it for a
	// key of an API.
	key := base64.StdEncoding.EncodeToString([]byte("the sample nonce"))
	request := "GET " + g.idePath(id) + "?reconnectionToken=" + strconv.FormatInt(time.Now().UnixNano(), 10) +
		"&reconnection=false&skipWebSocketFrames=false HTTP/1.1\r\nHost: " + host +
		"\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + key + "\r\n"
	for _, name := range []string{"Origin", "Authorization"} {
		if value, ok := header[name]; ok {
			request += name + ": " + value + "\r\n"
		}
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
	dockerOut(t, "image", "inspect", images.Image(goKit(t)))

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
			"--network", "none", "--entrypoint", "true", images.Image(goKit(t)))
		t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", name) })
	}

	g := startGradus(t, images, uid, gid, 2*time.Second)
	created, err := g.store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	chooseKit(t, g.store, id)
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
	ofIDE := map[string]string{"Host": g.ideHost(id)}
	if got := g.request(t, http.MethodGet, g.idePath(id), "", ofIDE).StatusCode; got != http.StatusServiceUnavailable || exists(t, name) {
		t.Errorf("the bridge before a start is %d, and a container is there: %v", got, exists(t, name))
	}

	closePage := g.page(t, id)
	if got := g.request(t, http.MethodPost, "/api/courses/"+id+"/ide", "{}", nil).StatusCode; got != http.StatusAccepted {
		t.Fatalf("the start is %d, want 202", got)
	}
	running := g.until(t, id, container.Running, 2*time.Minute)
	if running["address"] != "http://"+g.ideHost(id)+g.idePath(id) {
		t.Errorf("the running IDE is %v, want its address", running)
	}

	// The workbench of code-server through the bridge, with its own headers, not gradus's.
	workbench := g.request(t, http.MethodGet, g.idePath(id)+"?folder=/workspace", "", ofIDE)
	body, _ := io.ReadAll(workbench.Body)
	if workbench.StatusCode != http.StatusOK || !strings.Contains(string(body), "workbench") {
		t.Errorf("the workbench is %d:\n%.300s", workbench.StatusCode, body)
	}
	// code-server's policy as it gave it, and only the bridge's two beside it.
	_, port, _ := net.SplitHostPort(g.addr)
	if policies := workbench.Header.Values("Content-Security-Policy"); len(policies) != 3 || !strings.Contains(policies[0], "script-src") ||
		policies[1] != "frame-ancestors 'self' http://127.0.0.1:"+port+" http://localhost:"+port || !strings.HasPrefix(policies[2], "default-src 'self' ") {
		t.Errorf("the workbench's policies are %q", policies)
	}
	// It is on the origin of the IDE alone.
	if got := g.request(t, http.MethodGet, g.idePath(id), "", nil).StatusCode; got != http.StatusNotFound {
		t.Errorf("the bridge on gradus's own origin is %d, want 404", got)
	}

	// The key of the IDE, which its terminal has not in its environment.
	if got := g.request(t, http.MethodGet, "/ide/"+id+"/", "", ofIDE).StatusCode; got != http.StatusForbidden {
		t.Errorf("the IDE without its key is %d, want 403", got)
	}
	if !strings.Contains(string(body), "\"proxyEndpointTemplate\":\"/proxy/{{port}}/\"") && !strings.Contains(string(body), "&quot;proxyEndpointTemplate&quot;:&quot;/proxy/{{port}}/&quot;") {
		t.Error("the workbench makes the address of its proxy of ports of its own, with the key in it")
	}

	// Host and Origin.
	if got := g.request(t, http.MethodGet, g.idePath(id), "", map[string]string{"Host": "evil.example:" + strings.Split(g.addr, ":")[1]}).StatusCode; got != http.StatusMisdirectedRequest {
		t.Errorf("the bridge at a foreign Host is %d, want 421", got)
	}
	if got := g.upgrade(t, id, map[string]string{"Origin": "http://" + g.ideHost(id)}); got != http.StatusSwitchingProtocols {
		t.Errorf("a WebSocket of the IDE's own page is %d, want 101", got)
	}
	if got := g.upgrade(t, id, map[string]string{"Host": g.addr, "Origin": "http://" + g.addr}); got != http.StatusUnauthorized {
		t.Errorf("a WebSocket on gradus's own origin with no token is %d, want 401", got)
	}
	if got := g.upgrade(t, id, map[string]string{"Host": g.addr, "Origin": "http://" + g.addr, "Authorization": "Bearer " + g.token.Secret()}); got != http.StatusNotFound {
		t.Errorf("a WebSocket on gradus's own origin is %d, want 404", got)
	}
	for _, header := range []map[string]string{{}, {"Origin": "null"}, {"Origin": "http://" + g.addr}, {"Origin": "http://127.0.0.1:1"}, {"Origin": "https://evil.example"}} {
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
	file := g.request(t, http.MethodGet, g.idePath(id)+"vscode-remote-resource?path=/workspace/x.html", "", ofIDE)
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
	// The limits of entry 44, as the container's own cgroup holds them: 4,096 processes, three
	// quarters of the memory Docker has, in mebibytes, and no swap.
	total, err := strconv.ParseInt(dockerOut(t, "info", "--format", "{{.MemTotal}}"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	limits := fmt.Sprintf("4096\n%d\n0", total/4*3/(1<<20)*(1<<20))
	if got := inside(t, name, "cat /sys/fs/cgroup/pids.max /sys/fs/cgroup/memory.max /sys/fs/cgroup/memory.swap.max"); got != limits {
		t.Errorf("inside, the limits of processes, memory and swap are\n%s\nwant\n%s", got, limits)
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

	// The debugger stops at a breakpoint in a lesson's test, with the race detector too, as the
	// profiles of the IDE ask: Delve traces the test it starts, a child of the learner's uid, with
	// no capability and no new privileges (DECISIONS.md, entry 35, the IDE ready to debug). The IDE
	// reaches it as `dlv dap` on the container's loopback, the only network it has.
	if got := inside(t, name, "timeout -s INT 3 dlv dap --listen 127.0.0.1:0 2>&1 || true"); !strings.Contains(got, "DAP server listening at: 127.0.0.1:") {
		t.Errorf("dlv dap did not listen on the loopback:\n%s", got)
	}
	inside(t, name, "mkdir -p /workspace/debug && cd /workspace/debug && printf 'module debug\\n\\ngo 1.27\\n' > go.mod && "+
		"printf 'package debug\\n\\nimport \"testing\"\\n\\nfunc TestSum(t *testing.T) {\\n\\ttotal := 0\\n\\tfor _, x := range []int{1, 2, 3} {\\n\\t\\ttotal += x\\n\\t}\\n\\tif total != 6 {\\n\\t\\tt.Fatal(total)\\n\\t}\\n}\\n' > debug_test.go")
	for _, flags := range []string{"", "--build-flags=-race"} {
		got := inside(t, name, "cd /workspace/debug && printf 'break debug_test.go:8\\ncontinue\\nprint x\\nexit\\n' | "+
			"dlv test "+flags+" --allow-non-terminal-interactive=true . 2>&1")
		if !strings.Contains(got, "[Breakpoint 1] debug.TestSum()") || !strings.Contains(got, "(dlv) 1\n") {
			t.Errorf("dlv test %s did not stop at the breakpoint with x 1:\n%s", flags, got)
		}
	}
	if got := inside(t, name, "ls -A /workspace/debug"); got != "debug_test.go\ngo.mod" {
		t.Errorf("the debugger left in the lesson's folder:\n%s", got)
	}

	// A container that ends by itself has crashed, with its code and its log; it is started again.
	dockerOut(t, "kill", name)
	crashed := g.until(t, id, container.Crashed, 30*time.Second)
	if crashed["exitCode"] != float64(137) || crashed["address"] != "http://"+g.ideHost(id)+g.idePath(id) || crashed["output"] == nil {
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

// The files of a lesson the model's commands run on in the container: a test that passes, one with
// a race, one that writes a file and a folder into the lesson's folder, one that reaches for the
// network, and one that never ends.
var lessonFiles = map[string]string{
	"go.mod":            "module lesson\n\ngo 1.27\n",
	"safe/a_test.go":    "package safe\n\nimport (\n\t\"sync\"\n\t\"testing\"\n)\n\nfunc TestCounter(t *testing.T) {\n\tvar mu sync.Mutex\n\tn := 0\n\tvar wg sync.WaitGroup\n\tfor range 8 {\n\t\twg.Go(func() { mu.Lock(); n++; mu.Unlock() })\n\t}\n\twg.Wait()\n\tif n != 8 {\n\t\tt.Fatal(n)\n\t}\n}\n",
	"racy/a_test.go":    "package racy\n\nimport (\n\t\"sync\"\n\t\"testing\"\n)\n\nfunc TestCounter(t *testing.T) {\n\tn := 0\n\tvar wg sync.WaitGroup\n\tfor range 8 {\n\t\twg.Go(func() { n++ })\n\t}\n\twg.Wait()\n}\n",
	"writes/a_test.go":  "package writes\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestWrite(t *testing.T) {\n\tif err := os.WriteFile(\"../made.txt\", []byte(\"made\"), 0o666); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif err := os.Mkdir(\"../made\", 0o777); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	"network/a_test.go": "package network\n\nimport (\n\t\"net\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestNoNetwork(t *testing.T) {\n\tif conn, err := net.DialTimeout(\"tcp\", \"1.1.1.1:80\", 3*time.Second); err == nil {\n\t\tconn.Close()\n\t\tt.Fatal(\"1.1.1.1:80 was reached\")\n\t} else {\n\t\tt.Log(\"dial:\", err)\n\t}\n\tif _, err := net.LookupHost(\"proxy.golang.org\"); err == nil {\n\t\tt.Fatal(\"a name was resolved\")\n\t}\n}\n",
	"forever/a_test.go": "package forever\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestForever(t *testing.T) { time.Sleep(time.Hour) }\n",
}

// run asks gradus to run the command in the folder of the course's workspace, as gradus mcp asks
// it, and gives the status and the result.
func (g *gradus) run(t *testing.T, id, dir string, command ...string) (int, container.Result) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"command": command, "dir": dir})
	response := g.request(t, http.MethodPost, "/api/courses/"+id+"/run", string(body), nil)
	var res container.Result
	if response.StatusCode == http.StatusOK {
		if err := json.NewDecoder(response.Body).Decode(&res); err != nil {
			t.Fatal(err)
		}
	}
	return response.StatusCode, res
}

// TestTheModelsCommandsRunInTheContainer: the model's commands, sent to gradus as gradus mcp sends
// them, run in the course's container, which they start: a command off the list is refused; go test
// -race passes and catches a race; the files a command writes are the learner's, 0644 and 0755; a
// command reaches no network; one past its limit is killed inside the container, with what it
// started; and with no page open the container stops after its grace.
func TestTheModelsCommandsRunInTheContainer(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	images := builtImage(t, context.Background(), uid, gid)
	g := startGradus(t, images, uid, gid, 2*time.Second)
	created, err := g.store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	chooseKit(t, g.store, id)
	name := container.Name(uid, id)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", name) })
	work := course.WorkspacePath(g.store.Folder(id))
	for path, content := range lessonFiles {
		path = filepath.Join(work, "lesson", path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if status, _ := g.run(t, id, "lesson", "sh", "-c", "id"); status != http.StatusBadRequest || exists(t, name) {
		t.Errorf("a command off the list is %d, and a container is there: %v", status, exists(t, name))
	}
	// The first command starts the container.
	status, res := g.run(t, id, "lesson", "go", "test", "-race", "-count=1", "./safe")
	if status != http.StatusOK || res.Code != 0 || res.TimedOut || !strings.Contains(res.Output, "ok  \tlesson/safe") {
		t.Fatalf("go test -race of a correct solution: %d, %+v", status, res)
	}
	if strings.Contains(res.Output, "telemetry") {
		t.Errorf("the run speaks of telemetry: %s", res.Output)
	}
	status, res = g.run(t, id, "lesson", "go", "test", "-race", "-count=1", "./racy")
	if status != http.StatusOK || res.Code == 0 || !strings.Contains(res.Output, "WARNING: DATA RACE") {
		t.Errorf("go test -race of a race: %d, %+v", status, res)
	}
	status, res = g.run(t, id, "lesson", "go", "test", "-count=1", "./writes")
	if status != http.StatusOK || res.Code != 0 {
		t.Errorf("the test that writes: %d, %+v", status, res)
	}
	for made, mode := range map[string]os.FileMode{"made.txt": 0o644, "made": 0o755 | os.ModeDir} {
		info, err := os.Stat(filepath.Join(work, "lesson", made))
		if err != nil {
			t.Fatal(err)
		}
		if owner := info.Sys().(*syscall.Stat_t); int(owner.Uid) != uid || int(owner.Gid) != gid || info.Mode() != mode {
			t.Errorf("%s is %d:%d's, %v, want the learner's, %v", made, owner.Uid, owner.Gid, info.Mode(), mode)
		}
	}
	status, res = g.run(t, id, "lesson", "go", "test", "-v", "-count=1", "./network")
	if status != http.StatusOK || res.Code != 0 {
		t.Errorf("the test of the network: %d, %+v", status, res)
	}

	// Past its limit, the command is killed inside the container, with the test binary it started.
	closePage := g.page(t, id)
	if _, err := g.manager.Exec(context.Background(), id, goKit(t), work, "lesson", []string{"go", "test", "-count=1", "-run=None", "./forever"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	res, err = g.manager.Exec(context.Background(), id, goKit(t), work, "lesson", []string{"go", "test", "-count=1", "-timeout=1h", "./forever"}, 8*time.Second)
	if took := time.Since(began); err != nil || !res.TimedOut || res.Code != 137 || took < 8*time.Second || took > 15*time.Second {
		t.Errorf("a command past its limit: %+v, %v, after %v", res, err, took)
	}
	if left := inside(t, name, "ps -eo comm= | grep -cE '^(timeout|go|forever.test)$' || true"); left != "0" {
		t.Errorf("inside, %s processes of the command are left", left)
	}
	closePage()

	// No page open and no command running, the container stops after its grace.
	deadline := time.Now().Add(30 * time.Second)
	for exists(t, name) && time.Now().Before(deadline) {
		time.Sleep(200 * time.Millisecond)
	}
	if exists(t, name) {
		t.Error("the container is there after its grace with no page open and no command running")
	}
}

// windowScript is a window of the IDE as the CLI of code-server sees it: a socket in /tmp, of the
// name an extension host gives its own, that takes what the CLI sends and writes it down.
const windowScript = `const fs = require("fs");
require("http").createServer((q, s) => {
	let body = "";
	q.on("data", (d) => (body += d));
	q.on("end", () => {
		fs.writeFileSync("/tmp/shown.json", body);
		s.writeHead(200, { "Content-Type": "application/json" });
		s.end("null");
	});
}).listen("/tmp/vscode-ipc-test.sock");`

// TestAFileIsShownThroughTheCLIOfCodeServer: gradus shows a file of the lesson through the CLI of
// code-server in the course's container, as the learner's own terminal would open it — no browser
// loads the IDE here, so a window of the test's own takes what the CLI sends: an open of the file in
// /workspace, in the window that is there. A folder, which the CLI would open as the window's
// workspace, is refused by gradus, and by the script in the container too.
func TestAFileIsShownThroughTheCLIOfCodeServer(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	images := builtImage(t, context.Background(), uid, gid)
	g := startGradus(t, images, uid, gid, 2*time.Second)
	created, err := g.store.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID
	chooseKit(t, g.store, id)
	name := container.Name(uid, id)
	t.Cleanup(func() { _, _ = cli.Run(context.Background(), "rm", "--force", name) })
	work := course.WorkspacePath(g.store.Folder(id))
	if err := os.MkdirAll(filepath.Join(work, "lesson"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "lesson", "NOTES.md"), []byte("# Notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer g.page(t, id)()
	if response := g.request(t, http.MethodPost, "/api/courses/"+id+"/show", `{"path":"lesson/NOTES.md"}`, nil); response.StatusCode != http.StatusConflict {
		t.Errorf("a show with no container is %d, want 409", response.StatusCode)
	}
	if response := g.request(t, http.MethodPost, "/api/courses/"+id+"/ide", `{}`, nil); response.StatusCode != http.StatusAccepted {
		t.Fatalf("the start is %d", response.StatusCode)
	}
	g.until(t, id, container.Running, 2*time.Minute)

	cmd, err := cli.Command(context.Background(), nil, "exec", "--detach", "--user", strconv.Itoa(uid)+":"+strconv.Itoa(gid), name,
		"/usr/lib/code-server/lib/node", "-e", windowScript)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the window: %v\n%s", err, out)
	}
	inside(t, name, "for i in $(seq 50); do [ -S /tmp/vscode-ipc-test.sock ] && exit 0; sleep 0.1; done; exit 1")

	if response := g.request(t, http.MethodPost, "/api/courses/"+id+"/show", `{"path":"lesson"}`, nil); response.StatusCode != http.StatusBadRequest {
		t.Errorf("a show of a folder is %d, want 400", response.StatusCode)
	}
	if _, err := g.manager.Show(context.Background(), id, "lesson"); !errors.Is(err, container.ErrNotFile) {
		t.Errorf("a folder past gradus's check: %v", err)
	}
	response := g.request(t, http.MethodPost, "/api/courses/"+id+"/show", `{"path":"lesson/NOTES.md"}`, nil)
	var shown map[string]string
	if err := json.NewDecoder(response.Body).Decode(&shown); err != nil || response.StatusCode != http.StatusOK || shown["area"] != container.AreaIDE {
		t.Fatalf("the show is %d, %v, %v", response.StatusCode, shown, err)
	}
	var sent struct {
		Type             string   `json:"type"`
		FileURIs         []string `json:"fileURIs"`
		FolderURIs       []string `json:"folderURIs"`
		ForceReuseWindow bool     `json:"forceReuseWindow"`
	}
	if err := json.Unmarshal([]byte(inside(t, name, "cat /tmp/shown.json")), &sent); err != nil {
		t.Fatal(err)
	}
	if sent.Type != "open" || len(sent.FileURIs) != 1 || !strings.HasSuffix(sent.FileURIs[0], "/workspace/lesson/NOTES.md") ||
		len(sent.FolderURIs) != 0 || !sent.ForceReuseWindow {
		t.Errorf("the CLI sent %+v", sent)
	}
}

// goKit is the kit the tests run in, kittest.Reference: the first of the binary whose commands run
// go test, which the tests run, and whose image runs code-server, which the bridge and the show of a
// file reach. A test of it is skipped where the tests with Docker do not check it: on CI's job of
// another kit (kittest.Variable).
func goKit(t *testing.T) kits.Kit {
	t.Helper()
	kit := kittest.Reference(t)
	kittest.SkipUnlessChosen(t, kit)
	return kit
}

// chooseKit confirms in the course's journal a goal that names the kit the tests run in (goKit): a
// course runs only the commands of its kit, in the container of its kit's image (DECISIONS.md, entry
// 41).
func chooseKit(t *testing.T, store *course.Store, id string) {
	t.Helper()
	chooseKitOf(t, store, id, goKit(t).ID)
}

// chooseKitOf is chooseKit with the kit of the id.
func chooseKitOf(t *testing.T, store *course.Store, id, kit string) {
	t.Helper()
	draft, _ := json.Marshal(map[string]any{"subject": "S", "why": "W", "term": "T", "finish": []string{"F"}, "kit": kit})
	tool, err := store.Append(id, journal.Model, widget.TypeTool, widget.ToolCall{Call: 1, Name: widget.Goal, Input: draft})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(id, journal.Gradus, widget.TypeResult, widget.Result{Call: 1, Tool: tool.Seq, Text: "shown"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Append(id, journal.Learner, widget.TypeConfirmed, widget.Confirmed{Tool: tool.Seq}); err != nil {
		t.Fatal(err)
	}
}
