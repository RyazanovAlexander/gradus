// Command hostlog is a proxy for the check by hand of what an engine reaches (DECISIONS.md, entry
// 27): gradus is started with HTTPS_PROXY and HTTP_PROXY pointing at it, passes them to the engine
// unchanged, and hostlog writes a line for each host the engine asks for. It does not decrypt TLS:
// a CONNECT is a tunnel, and its line names the host and port the engine asked for. A request of
// plain HTTP is forwarded and its line names its method and host. Anything else is refused.
//
// It listens only on this machine: `just proxy`, or `just proxy -addr 127.0.0.1:N`. The engine is
// given NO_PROXY and ALL_PROXY as well, in both cases, and a host NO_PROXY names goes past the
// proxy with no line: they are unset for the check.
package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stderr, serve); err != nil {
		fmt.Fprintln(os.Stderr, "hostlog:", err)
		os.Exit(2)
	}
}

// run takes the flags, and serves the proxy on the address they give until serving fails.
func run(args []string, stderr io.Writer, serve func(*http.Server) error) error {
	flags := flag.NewFlagSet("hostlog", flag.ContinueOnError)
	flags.SetOutput(stderr)
	addr := flags.String("addr", "127.0.0.1:8159", "the address to listen on, on this machine")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("hostlog takes no arguments, only flags: %q", flags.Args())
	}
	if err := listenable(*addr); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stderr, "hostlog listens on %s: set HTTPS_PROXY and HTTP_PROXY to http://%s\n", *addr, *addr)
	return serve(&http.Server{Addr: *addr, Handler: newProxy(os.Stdout), ReadHeaderTimeout: 10 * time.Second})
}

func serve(server *http.Server) error {
	return server.ListenAndServe()
}

// listenable refuses an address that is not of a loopback interface: the proxy forwards to any
// host, and must not do so for another machine.
func listenable(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("hostlog listens only on a loopback address, not on %q", host)
	}
	return nil
}

// proxy writes a line for each request to out, and tunnels or forwards it.
type proxy struct {
	mu        sync.Mutex
	out       io.Writer
	now       func() time.Time
	dial      func(network, addr string) (net.Conn, error)
	transport http.RoundTripper
}

func newProxy(out io.Writer) *proxy {
	return &proxy{
		out:  out,
		now:  time.Now,
		dial: (&net.Dialer{Timeout: 10 * time.Second}).Dial,
		// No proxy of its own: the proxy of the environment is this one.
		transport: &http.Transport{Proxy: nil, ResponseHeaderTimeout: time.Minute},
	}
}

func (p *proxy) line(method, host string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, _ = fmt.Fprintf(p.out, "%s %s %s\n", p.now().UTC().Format(time.RFC3339), method, host)
}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodConnect:
		p.tunnel(w, r)
	case r.URL.IsAbs() && r.URL.Scheme == "http":
		p.forward(w, r)
	default:
		http.Error(w, "hostlog takes only CONNECT and requests of plain HTTP to a proxy", http.StatusBadRequest)
	}
}

func (p *proxy) tunnel(w http.ResponseWriter, r *http.Request) {
	p.line(r.Method, r.Host)
	upstream, err := p.dial("tcp", r.Host)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = upstream.Close() }()
	client, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() { _ = client.Close() }()
	if _, err := rw.WriteString("HTTP/1.1 200 Connection established\r\n\r\n"); err != nil {
		return
	}
	if err := rw.Flush(); err != nil {
		return
	}
	done := make(chan struct{}, 2)
	go func() {
		// What the client sent with the CONNECT is buffered in rw.
		_, _ = io.Copy(upstream, rw)
		closeWrite(upstream)
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(client, upstream)
		closeWrite(client)
		done <- struct{}{}
	}()
	<-done
	<-done
}

// closeWrite tells the other side that nothing more comes, where the connection can say so.
func closeWrite(c net.Conn) {
	if half, ok := c.(interface{ CloseWrite() error }); ok {
		_ = half.CloseWrite()
	}
}

// hopHeaders are of one connection, and are not forwarded (RFC 9110, 7.6.1).
var hopHeaders = []string{"Connection", "Proxy-Connection", "Keep-Alive", "Proxy-Authenticate",
	"Proxy-Authorization", "Te", "Trailer", "Transfer-Encoding", "Upgrade"}

// dropHop removes the headers of one connection: those of hopHeaders, and those the Connection
// header names.
func dropHop(h http.Header) {
	for _, v := range h.Values("Connection") {
		for _, name := range strings.Split(v, ",") {
			if name = strings.TrimSpace(name); name != "" {
				h.Del(name)
			}
		}
	}
	for _, name := range hopHeaders {
		h.Del(name)
	}
}

func (p *proxy) forward(w http.ResponseWriter, r *http.Request) {
	p.line(r.Method, r.URL.Host)
	out := r.Clone(r.Context())
	out.RequestURI = ""
	dropHop(out.Header)
	resp, err := p.transport.RoundTrip(out)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	dropHop(resp.Header)
	for k, vs := range resp.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
