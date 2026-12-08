package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// safeBuffer is the log of a proxy, written from its handlers and read by the test.
type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

var at = time.Date(2026, 12, 8, 17, 0, 0, 0, time.UTC)

func start(t *testing.T) (*proxy, *safeBuffer, *url.URL) {
	t.Helper()
	log := &safeBuffer{}
	p := newProxy(log)
	p.now = func() time.Time { return at }
	server := httptest.NewServer(p)
	t.Cleanup(server.Close)
	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return p, log, u
}

func TestATunnelReachesTheHostAndIsLogged(t *testing.T) {
	_, log, proxyURL := start(t)
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "hello")
	}))
	defer upstream.Close()

	transport := upstream.Client().Transport.(*http.Transport).Clone()
	transport.Proxy = http.ProxyURL(proxyURL)
	client := &http.Client{Transport: transport}
	resp, err := client.Get(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if string(body) != "hello" {
		t.Errorf("the body is %q", body)
	}
	host := strings.TrimPrefix(upstream.URL, "https://")
	if want := "2026-12-08T17:00:00Z CONNECT " + host + "\n"; log.String() != want {
		t.Errorf("the log is %q, want %q", log.String(), want)
	}
}

func TestPlainHTTPIsForwardedAndLogged(t *testing.T) {
	_, log, proxyURL := start(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Proxy-Connection") != "" || r.Header.Get("X-Hop") != "" {
			t.Error("a header of the hop was forwarded")
		}
		w.Header().Set("X-Upstream", "yes")
		w.Header().Set("Connection", "X-Back-Hop")
		w.Header().Set("X-Back-Hop", "1")
		w.WriteHeader(http.StatusTeapot)
		_, _ = io.WriteString(w, "plain")
	}))
	defer upstream.Close()

	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	req, _ := http.NewRequest(http.MethodGet, upstream.URL+"/path", nil)
	req.Header.Set("Proxy-Connection", "keep-alive")
	req.Header.Set("Connection", "X-Hop")
	req.Header.Set("X-Hop", "1")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusTeapot || string(body) != "plain" || resp.Header.Get("X-Upstream") != "yes" ||
		resp.Header.Get("X-Back-Hop") != "" {
		t.Errorf("the response is %d %q %v", resp.StatusCode, body, resp.Header)
	}
	host := strings.TrimPrefix(upstream.URL, "http://")
	if want := "2026-12-08T17:00:00Z GET " + host + "\n"; log.String() != want {
		t.Errorf("the log is %q, want %q", log.String(), want)
	}
}

func TestARequestNotToAProxyIsRefused(t *testing.T) {
	_, log, proxyURL := start(t)
	resp, err := http.Get(proxyURL.String() + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest || log.String() != "" {
		t.Errorf("the status is %d and the log %q", resp.StatusCode, log.String())
	}
}

func TestAHostThatCannotBeReachedIsABadGateway(t *testing.T) {
	p, log, proxyURL := start(t)
	p.dial = func(string, string) (net.Conn, error) { return nil, errors.New("refused") }
	p.transport = roundTripper(func(*http.Request) (*http.Response, error) { return nil, errors.New("refused") })

	conn, err := net.Dial("tcp", proxyURL.Host)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	_, _ = io.WriteString(conn, "CONNECT example.invalid:443 HTTP/1.1\r\nHost: example.invalid:443\r\n\r\n")
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Errorf("the CONNECT is answered %d", resp.StatusCode)
	}

	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	resp, err = client.Get("http://example.invalid/")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Errorf("the plain request is answered %d", resp.StatusCode)
	}
	if want := "2026-12-08T17:00:00Z CONNECT example.invalid:443\n2026-12-08T17:00:00Z GET example.invalid\n"; log.String() != want {
		t.Errorf("the log is %q, want %q", log.String(), want)
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestItListensOnlyOnALoopbackAddress(t *testing.T) {
	for addr, ok := range map[string]bool{
		"127.0.0.1:8159": true,
		"[::1]:8159":     true,
		"0.0.0.0:8159":   false,
		":8159":          false,
		"localhost:8159": false,
		"8159":           false,
	} {
		if err := listenable(addr); (err == nil) != ok {
			t.Errorf("listenable(%q) is %v", addr, err)
		}
	}
}

func TestRunServesOnTheAddressItIsGiven(t *testing.T) {
	var stderr bytes.Buffer
	var served string
	err := run([]string{"-addr", "127.0.0.1:9000"}, &stderr, func(s *http.Server) error {
		served = s.Addr
		return http.ErrServerClosed
	})
	if !errors.Is(err, http.ErrServerClosed) || served != "127.0.0.1:9000" ||
		!strings.Contains(stderr.String(), "HTTPS_PROXY") {
		t.Errorf("run is %v, served %q, said %q", err, served, stderr.String())
	}
}

func TestRunRefusesAnAddressOfAnotherMachineABadFlagAndAnArgument(t *testing.T) {
	serve := func(*http.Server) error {
		t.Error("served")
		return nil
	}
	if err := run([]string{"-addr", "0.0.0.0:8159"}, io.Discard, serve); err == nil {
		t.Error("an address of every interface is taken")
	}
	if err := run([]string{"-port", "1"}, io.Discard, serve); err == nil {
		t.Error("an unknown flag is taken")
	}
	if err := run([]string{"127.0.0.1:9000"}, io.Discard, serve); err == nil {
		t.Error("an argument is taken")
	}
}
