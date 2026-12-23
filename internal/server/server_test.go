package server

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
	"github.com/RyazanovAlexander/gradus/web"
)

func TestListenOnLoopbackOnly(t *testing.T) {
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok || !addr.IP.Equal(net.IPv4(127, 0, 0, 1)) {
		t.Fatalf("listens on %v, want 127.0.0.1", listener.Addr())
	}

	// The same port at an address of this machine that is not loopback is closed.
	other := nonLoopbackIPv4(t)
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(other.String(), strconv.Itoa(addr.Port)), time.Second)
	if err == nil {
		_ = conn.Close()
		t.Fatalf("the port %d answers at %v, not only at 127.0.0.1", addr.Port, other)
	}
}

func nonLoopbackIPv4(t *testing.T) net.IP {
	t.Helper()
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return ipnet.IP
		}
	}
	t.Skip("this machine has no address but loopback to try the port at")
	return nil
}

func TestListenRefusesAPortOutOfRange(t *testing.T) {
	for _, port := range []int{-1, 65536} {
		if listener, err := Listen(port); err == nil {
			_ = listener.Close()
			t.Errorf("Listen(%d) opened %v", port, listener.Addr())
		}
	}
}

// get sends a request with the method to the path of the handler, at the host.
func get(t *testing.T, method, host, path string) *http.Response {
	t.Helper()
	return getFrom(t, testHandler(t), method, host, path)
}

func getFrom(t *testing.T, handler http.Handler, method, host, path string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	request.Host = host
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

// served checks that the answer is 200 with the type and the headers of every answer, and returns
// its body.
func served(t *testing.T, response *http.Response, contentType string) []byte {
	t.Helper()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("the answer is %d, want 200", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); got != contentType {
		t.Errorf("Content-Type is %q, want %q", got, contentType)
	}
	for name, want := range headers {
		if got := response.Header.Get(name); got != want {
			t.Errorf("%s is %q, want %q", name, got, want)
		}
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestThePageOfTheBuildIsServedAtTheRoot(t *testing.T) {
	want, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", "/"), "text/html; charset=utf-8")
	if !bytes.Equal(body, want) || !bytes.HasPrefix(bytes.ToLower(body), []byte("<!doctype html>")) {
		t.Errorf("the body is not the page of the build:\n%s", body)
	}
}

// The policy of the page: everything from this server alone, and an image also of an address
// data:, which holds what it draws and loads nothing — the picture of a block of SVG of the tutor's
// text —, and a frame the IDE of a course, on the origin of its own.
func TestThePolicyLoadsFromThisServerAndPicturesOfTheText(t *testing.T) {
	response := get(t, http.MethodGet, "127.0.0.1:8158", "/")
	want := "default-src 'self'; img-src 'self' data:; frame-src 'self' http://*.localhost:8158; frame-ancestors 'none'"
	if got := response.Header.Get("Content-Security-Policy"); got != want {
		t.Errorf("Content-Security-Policy is %q, want %q", got, want)
	}
	// The port is that the page was asked for at, which an editor may forward to gradus's.
	for host, frames := range map[string]string{
		"localhost:9000": "frame-src 'self' http://*.localhost:9000;", "[::1]:9000": "frame-src 'self' http://*.localhost:9000;",
		"127.0.0.1": "frame-src 'self' http://*.localhost;", "127.0.0.1:x;y": "frame-src 'self' http://*.localhost;",
	} {
		if got := get(t, http.MethodGet, host, "/").Header.Get("Content-Security-Policy"); !strings.Contains(got, frames) {
			t.Errorf("at host %q Content-Security-Policy is %q, want %q in it", host, got, frames)
		}
	}
}

// The addresses the page of the build loads, as Vite writes them: src="/assets/…" or
// href="/assets/…".
var assetLink = regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`)

func TestEveryFileThePageLoadsIsServed(t *testing.T) {
	page, err := fs.ReadFile(web.Dist(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	links := assetLink.FindAllSubmatch(page, -1)
	if len(links) == 0 {
		t.Fatalf("the page of the build loads nothing from /assets/:\n%s", page)
	}
	for _, link := range links {
		address := string(link[1])
		want, err := fs.ReadFile(web.Dist(), strings.TrimPrefix(address, "/"))
		if err != nil {
			t.Fatal(err)
		}
		body := served(t, get(t, http.MethodGet, "127.0.0.1:8158", address), contentTypes[path.Ext(address)])
		if !bytes.Equal(body, want) {
			t.Errorf("GET %s is not the file of the build", address)
		}
	}
}

// Each file of the build is one the server gives: index.html, or a file of a known type right in
// assets/. A build that grows a file of another kind fails here, not in the browser.
func TestEveryFileOfTheBuildCanBeServed(t *testing.T) {
	err := fs.WalkDir(web.Dist(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || name == "index.html" {
			return err
		}
		dir, file := path.Split(name)
		if _, known := contentTypes[path.Ext(file)]; dir != "assets/" || !known {
			t.Errorf("the build has %s, which the server does not give", name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestNothingButTheFilesOfAssetsIsServed(t *testing.T) {
	files := fstest.MapFS{
		"index.html":       {Data: []byte("<!doctype html>")},
		"assets/a.js":      {Data: []byte("a")},
		"assets/a.css":     {Data: []byte("a")},
		"assets/a.svg":     {Data: []byte("<svg/>")},
		"assets/notes.txt": {Data: []byte("notes")},
		"assets/sub/b.js":  {Data: []byte("b")},
		"secret.js":        {Data: []byte("secret")},
	}
	handler := bringing(handler(files, newTutor(t, context.Background(), &fake.Provider{}), testEnv(), testIDE(), testSettings(), testToken))
	for address, contentType := range map[string]string{
		"/assets/a.js":  "text/javascript; charset=utf-8",
		"/assets/a.css": "text/css; charset=utf-8",
		"/assets/a.svg": "image/svg+xml",
	} {
		_ = served(t, getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", address), contentType)
	}
	for _, address := range []string{
		"/assets/notes.txt",
		"/assets/missing.js",
		"/assets/",
		"/assets/sub/b.js",
		"/assets/sub%2Fb.js",
		"/assets/..%2Fsecret.js",
		"/assets/%2e%2e%2fsecret.js",
		"/secret.js",
	} {
		if response := getFrom(t, handler, http.MethodGet, "127.0.0.1:8158", address); response.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s is %d, want 404", address, response.StatusCode)
		}
	}
}

func TestABuildWithoutAPageIsNotFoundAtTheRoot(t *testing.T) {
	response := getFrom(t, bringing(handler(fstest.MapFS{}, newTutor(t, context.Background(), &fake.Provider{}), testEnv(), testIDE(), testSettings(), testToken)), http.MethodGet, "127.0.0.1:8158", "/")
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("GET / is %d, want 404", response.StatusCode)
	}
}

func TestHeadAnswersWithoutTheBody(t *testing.T) {
	// The server, not the handler, leaves the body out: the request goes over a connection.
	srv := httptest.NewServer(testHandler(t))
	t.Cleanup(srv.Close)
	response, err := http.Head(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	body, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusOK || len(body) != 0 {
		t.Fatalf("HEAD / is %d with %d bytes, want 200 and none", response.StatusCode, len(body))
	}
	if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type is %q", got)
	}
}

func TestAnUnknownPathIsNotFound(t *testing.T) {
	for _, path := range []string{"/index.html", "/favicon.ico", "/a/b", "/%2e%2e/go.mod"} {
		if response := get(t, http.MethodGet, "127.0.0.1:8158", path); response.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s is %d, want 404", path, response.StatusCode)
		}
	}
}

func TestAnotherMethodIsNotAllowed(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		if response := get(t, method, "127.0.0.1:8158", "/"); response.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s / is %d, want 405", method, response.StatusCode)
		}
	}
}

func TestOnlyALoopbackHostIsAnswered(t *testing.T) {
	cases := map[string]int{
		"127.0.0.1:8158":          http.StatusOK,
		"127.0.0.1":               http.StatusOK,
		"localhost:8158":          http.StatusOK,
		"localhost:9000":          http.StatusOK, // the editor forwarded the port to another one
		"LocalHost:8158":          http.StatusOK,
		"localhost.:8158":         http.StatusTemporaryRedirect, // to a name that may frame the IDE
		"[::1]:8158":              http.StatusTemporaryRedirect,
		"[::1]":                   http.StatusTemporaryRedirect,
		"127.1.2.3:8158":          http.StatusTemporaryRedirect,
		"127.0.0.1:x":             http.StatusOK, // the port is not read, as by the mockup's server
		"[::ffff:127.0.0.1]:8158": http.StatusTemporaryRedirect,
		"[::1%lo]:8158":           http.StatusMisdirectedRequest,
		"example.com:8158":        http.StatusMisdirectedRequest,
		"example.com":             http.StatusMisdirectedRequest,
		"localhost.evil":          http.StatusMisdirectedRequest,
		"evil.example.localhost":  http.StatusNotFound, // the origin of an IDE, of no course
		"127.0.0.1.localhost":     http.StatusNotFound,
		".localhost":              http.StatusNotFound,
		"192.168.1.10":            http.StatusMisdirectedRequest,
		"":                        http.StatusMisdirectedRequest,
	}
	for host, want := range cases {
		if got := get(t, http.MethodGet, host, "/").StatusCode; got != want {
			t.Errorf("GET / at host %q is %d, want %d", host, got, want)
		}
	}
}

// A page opened at another name of this machine is sent to localhost, on the port it was asked for
// at: only the pages at 127.0.0.1 and localhost may frame the IDE of a course, and a policy cannot
// name an address of IPv6. The API answers at every name of this machine, as before.
func TestAPageAtAnotherNameOfThisMachineIsSentToLocalhost(t *testing.T) {
	for host, want := range map[string]string{
		"[::1]:9000": "http://localhost:9000", "[::1]": "http://localhost", "localhost.:9000": "http://localhost:9000",
		"127.0.0.2:9000": "http://localhost:9000", "[::1]:99999": "http://localhost",
	} {
		for _, path := range []string{"/", "/settings", "/kits?category=languages", "/?request=a%20b%2Fc"} {
			response := get(t, http.MethodGet, host, path)
			if got := response.Header.Get("Location"); response.StatusCode != http.StatusTemporaryRedirect || got != want+path {
				t.Errorf("GET %s at host %q is %d to %q, want 307 to %q", path, host, response.StatusCode, got, want+path)
			}
		}
		if got := get(t, http.MethodGet, host, "/api/settings").StatusCode; got != http.StatusOK {
			t.Errorf("GET /api/settings at host %q is %d, want 200", host, got)
		}
	}
}

func TestServeStopsWhenTheContextIsDone(t *testing.T) {
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	url := "http://" + listener.Addr().String() + "/?token=" + testToken.Secret()

	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() {
		served <- Serve(ctx, listener, newTutor(t, ctx, &fake.Provider{}), testEnv(), testIDE(), testSettings(), testToken)
	}()

	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s is %d, want 200", url, response.StatusCode)
	}

	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve returned %v, want nil", err)
		}
	case <-time.After(shutdownTimeout + time.Second):
		t.Fatal("Serve did not return after the context was done")
	}
	if _, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second); err == nil {
		t.Fatal("the port still answers after the stop")
	}
}

// stopping starts serve with the handler on a free port and returns its address, the function
// that stops it, and where its result comes.
func stopping(t *testing.T, handler http.Handler) (string, context.CancelFunc, <-chan error) {
	t.Helper()
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	served := make(chan error, 1)
	go func() { served <- serve(ctx, listener, handler, nil) }()
	return listener.Addr().String(), cancel, served
}

func TestAStopDoesNotWaitForAConnectionThatSentNoRequest(t *testing.T) {
	addr, cancel, served := stopping(t, testHandler(t))

	// A browser opens a connection in advance and may send nothing on it, or not all of it.
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := conn.Write([]byte("GET / HTTP/1.1\r\nHost: 127.0.0.1\r\n")); err != nil {
		t.Fatal(err)
	}
	// The server takes connections one at a time, in the order they came, and counts each before
	// it takes the next: once a later one is answered, the stop knows of the first.
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	response, err := client.Get("http://" + addr + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()

	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve returned %v, want nil", err)
		}
	case <-time.After(shutdownTimeout / 2):
		t.Fatal("the stop waited for the connection that sent no whole request")
	}
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	if n, err := conn.Read(make([]byte, 1)); err == nil {
		t.Fatalf("the connection is still open: it read %d bytes", n)
	}
}

func TestServeCutsOffARequestThatDoesNotFinish(t *testing.T) {
	saved := shutdownTimeout
	shutdownTimeout = 50 * time.Millisecond
	t.Cleanup(func() { shutdownTimeout = saved })

	// A request under way that does not finish in time: its handler waits until the test ends.
	started, release := make(chan struct{}), make(chan struct{})
	t.Cleanup(func() { close(release) })
	addr, cancel, served := stopping(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(started)
		<-release
	}))
	go func() {
		if response, err := http.Get("http://" + addr + "/"); err == nil {
			_ = response.Body.Close()
		}
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the request did not reach the handler")
	}

	cancel()
	select {
	case err := <-served:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Serve returned %v, want the deadline of the stop", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after the deadline of the stop")
	}
}

func TestServeReturnsAFailureToServe(t *testing.T) {
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	_ = listener.Close()
	err = Serve(context.Background(), listener, newTutor(t, context.Background(), &fake.Provider{}), testEnv(), testIDE(), testSettings(), testToken)
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("Serve on a closed listener returned %v, want its failure", err)
	}
}

// testHandler is the handler of the embedded build over a folder of courses of the test's own.
func testHandler(t *testing.T) http.Handler {
	t.Helper()
	return signedIn(newTutor(t, context.Background(), &fake.Provider{}), testEnv(), testIDE(), testSettings())
}
