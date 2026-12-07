// Package server is the HTTP server of gradus: it listens on 127.0.0.1 alone and serves the
// interface's page from the binary itself, so the page takes nothing from the network.
package server

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultPort is the port gradus listens on without a flag. It is not that of `just mockup`, 8157,
// so that the two run side by side.
const DefaultPort = 8158

// The timeouts of a connection. A request reads only its headers and no body, and a page is
// written at once; a stream of updates, when the server has one, sets its own write deadline.
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
)

// shutdownTimeout is how long a stop waits for the requests under way before it closes them. A
// variable, so that a test need not wait as long.
var shutdownTimeout = 5 * time.Second

// The page the server answers / with: a stub until the build of the interface takes its place.
//
//go:embed index.html
var page []byte

// The headers of every answer. The policy lets the page load only from this server, so a page
// that asks the network for anything is refused by the browser, not only left unwritten.
var headers = map[string]string{
	"Cache-Control":           "no-cache",
	"Content-Security-Policy": "default-src 'self'; frame-ancestors 'none'",
	"X-Content-Type-Options":  "nosniff",
}

// Listen opens the port on 127.0.0.1 and on no other address; 0 leaves the choice of a free port
// to the system, and the listener's address says which one it got.
func Listen(port int) (net.Listener, error) {
	if port < 0 || port > 65535 {
		return nil, errors.New("the port is a number from 0 to 65535, not " + strconv.Itoa(port))
	}
	return net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
}

// Handler answers the requests: the page at / and 404 at any other path.
func Handler() http.Handler {
	mux := http.NewServeMux()
	// GET takes HEAD too; another method at / is answered 405 by the mux.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	return withHeaders(loopbackHost(mux))
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name, value := range headers {
			w.Header().Set(name, value)
		}
		next.ServeHTTP(w, r)
	})
}

// loopbackHost answers only a request addressed to this machine by its name: localhost or a
// loopback address, with any port, since the editor may forward the port to another one. A page
// of another site whose name an attacker points at 127.0.0.1 sends its own name, and gets 421.
func loopbackHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "this server answers only at 127.0.0.1 or localhost", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackHost(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	} else if len(host) > 1 && host[0] == '[' && host[len(host)-1] == ']' {
		host = host[1 : len(host)-1]
	}
	// A name is the same in any case and with the dot of the root at its end.
	if strings.EqualFold(strings.TrimSuffix(host, "."), "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// newServer is the server of the handler, with the timeouts of a connection. A stop closes at once
// the connections that have not sent a whole first request: a browser opens such a connection in
// advance and may never use it, and the stop would otherwise wait for it to time out.
func newServer(handler http.Handler) *http.Server {
	var (
		mu    sync.Mutex
		fresh = map[net.Conn]struct{}{}
	)
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ConnState: func(conn net.Conn, state http.ConnState) {
			mu.Lock()
			defer mu.Unlock()
			if state == http.StateNew {
				fresh[conn] = struct{}{}
			} else {
				delete(fresh, conn)
			}
		},
	}
	// Shutdown calls this once it has closed the listener, so no new connection comes after it.
	srv.RegisterOnShutdown(func() {
		mu.Lock()
		defer mu.Unlock()
		for conn := range fresh {
			_ = conn.Close()
		}
	})
	return srv
}

// Serve answers on the listener until ctx is done, then stops and returns nil. The requests under
// way have five seconds to finish; those that have not are cut off, and Serve says so. A failure
// to serve is returned as it is.
func Serve(ctx context.Context, listener net.Listener) error {
	return serve(ctx, listener, Handler())
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	srv := newServer(handler)
	served := make(chan error, 1)
	go func() { served <- srv.Serve(listener) }()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}

	stopping, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(stopping); err != nil {
		_ = srv.Close()
		return fmt.Errorf("the requests under way did not finish in %v and were cut off: %w", shutdownTimeout, err)
	}
	return nil
}
