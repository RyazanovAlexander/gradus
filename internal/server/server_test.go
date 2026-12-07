package server

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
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
	request := httptest.NewRequest(method, path, nil)
	request.Host = host
	recorder := httptest.NewRecorder()
	Handler().ServeHTTP(recorder, request)
	return recorder.Result()
}

func TestThePageIsServedAtTheRoot(t *testing.T) {
	response := get(t, http.MethodGet, "127.0.0.1:8158", "/")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET / is %d, want 200", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type is %q", got)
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
	if !bytes.Equal(body, page) || !bytes.HasPrefix(body, []byte("<!doctype html>")) {
		t.Errorf("the body is not the embedded page:\n%s", body)
	}
}

func TestHeadAnswersWithoutTheBody(t *testing.T) {
	// The server, not the handler, leaves the body out: the request goes over a connection.
	srv := httptest.NewServer(Handler())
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
		"127.0.0.1:8158":   http.StatusOK,
		"127.0.0.1":        http.StatusOK,
		"localhost:8158":   http.StatusOK,
		"localhost:9000":   http.StatusOK, // the editor forwarded the port to another one
		"LocalHost:8158":   http.StatusOK,
		"localhost.:8158":  http.StatusOK,
		"[::1]:8158":       http.StatusOK,
		"[::1]":            http.StatusOK,
		"127.1.2.3:8158":   http.StatusOK,
		"example.com:8158": http.StatusMisdirectedRequest,
		"example.com":      http.StatusMisdirectedRequest,
		"localhost.evil":   http.StatusMisdirectedRequest,
		"192.168.1.10":     http.StatusMisdirectedRequest,
		"":                 http.StatusMisdirectedRequest,
	}
	for host, want := range cases {
		if got := get(t, http.MethodGet, host, "/").StatusCode; got != want {
			t.Errorf("GET / at host %q is %d, want %d", host, got, want)
		}
	}
}

func TestServeStopsWhenTheContextIsDone(t *testing.T) {
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	url := "http://" + listener.Addr().String() + "/"

	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, listener) }()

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
	go func() { served <- serve(ctx, listener, handler) }()
	return listener.Addr().String(), cancel, served
}

func TestAStopDoesNotWaitForAConnectionThatSentNoRequest(t *testing.T) {
	addr, cancel, served := stopping(t, Handler())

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
	err = Serve(context.Background(), listener)
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("Serve on a closed listener returned %v, want its failure", err)
	}
}
