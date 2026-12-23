// Package server is the HTTP server of gradus: it listens on 127.0.0.1 alone and serves the
// interface from the binary itself, the build that package web embeds, so the page takes nothing
// from the network; and it answers the interface on the learner's courses, which a tutor.Tutor
// keeps and calls the model in.
package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/web"
)

// DefaultPort is the port gradus listens on without a flag. It is not that of `just mockup`, 8157,
// so that the two run side by side.
const DefaultPort = 8158

// The timeouts of a connection. A request reads its headers and a body of maxBody, 128 KiB, at most,
// and a page is written at once; the stream of a course's events sets the write deadline anew for
// each of its writes. Once a request is read, net/http clears its read deadline itself, so the
// stream needs no more of it.
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	idleTimeout       = 60 * time.Second
)

// writeTimeout is a variable, so that a test of the stream need not wait as long.
var writeTimeout = 10 * time.Second

// shutdownTimeout is how long a stop waits for the requests under way before it closes them, and
// for the calls of the model, the build of the image and the removal of the courses' containers:
// longer than docker.StopDelay, after which a build is killed, and than a removal with it. A variable, so that a test need not wait as long.
var shutdownTimeout = 5 * time.Second

// The types of the files of the build, by their extension; a file of another type is not served.
// A table of its own rather than package mime, which adds what the system's files say.
var contentTypes = map[string]string{
	".css": "text/css; charset=utf-8",
	".js":  "text/javascript; charset=utf-8",
	".svg": "image/svg+xml",
}

// The headers of every answer of gradus's own, but its policy (ownPolicy).
var headers = map[string]string{
	"Cache-Control":          "no-cache",
	"X-Content-Type-Options": "nosniff",
}

// Listen opens the port on 127.0.0.1 and on no other address; 0 leaves the choice of a free port
// to the system, and the listener's address says which one it got.
func Listen(port int) (net.Listener, error) {
	if port < 0 || port > 65535 {
		return nil, errors.New("the port is a number from 0 to 65535, not " + strconv.Itoa(port))
	}
	return net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
}

// Handler answers the requests from the build of the interface embedded in the binary — its page
// at /, at the list of courses, /courses, at the page of each course, /courses/{id}, at its chat,
// /courses/{id}/chat, at its lesson, /courses/{id}/lesson, at the page of the kits, /kits, and at
// the page of each kit, /kits/{id}, at the page of the settings, /settings, the files the page loads
// at /assets/ — and those of the interface on the courses, at /api/courses, on the environment
// of each kit, at /api/environment/{kit}, on the kits a course may take, at /api/kits, where the learner
// confirms one of their own, and on
// the learner's settings, at /api/settings; the pages the tutor wrote for its lessons, each at
// /pages/{id}/{seq} with a policy of its own that sandboxes it; and gradus mcp's request to run a
// command of the model in a course's container, at /api/courses/{id}/run; 404 at any other path. The
// IDE of each course, code-server in its container, is at /ide/{id}/{key}/ of an origin of its
// own, with a key of its own (bridge). All the rest is given only to who brings the token, key (gate).
func Handler(tu *tutor.Tutor, env Environment, ide IDE, set Settings, key token.Token) http.Handler {
	return handler(web.Dist(), tu, env, ide, set, key)
}

// handler answers from the files of a build, index.html and assets/, from the courses and from the
// course's environment, and by the IDE of a course on the origin of the IDE.
//
// A page of another site, open in the learner's browser, can send a request to 127.0.0.1 too. It
// cannot read the answer, but a request that changes something would be done: a course created or
// a message sent, and the learner's quota spent on the call. CrossOriginProtection refuses, 403, a
// request but GET, HEAD and OPTIONS that the browser marks as another site's, by Sec-Fetch-Site or
// by an Origin that is not the Host. A program of another user of this machine sends what it likes in
// both, and has no token (gate).
//
// The origin of a course's IDE (ideCourse) has the bridge alone, and gradus's own names all the rest,
// where there is no /ide/ (DECISIONS.md, entry 45). To gradus's API the IDE is another site as any
// is. The bridge is checked as the rest — its Host, and the site of a request but GET —, and its
// WebSockets besides (bridge); but its answers are code-server's, with their headers as they are,
// not gradus's: the policy of gradus's own pages would refuse the workbench its frame and replace
// the one code-server gives a file of workspace/.
func handler(files fs.FS, tu *tutor.Tutor, env Environment, ide IDE, set Settings, key token.Token) http.Handler {
	mux := http.NewServeMux()
	page := pageOf(files, set.Language, set.Theme)
	// GET takes HEAD too; another method is answered 405 by the mux.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page(w, r)
	})
	// One segment, so no file outside assets/ is reached: the mux decodes it, and a name with a
	// slash in it, sent as %2F, is refused here.
	mux.HandleFunc("GET /assets/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		contentType, known := contentTypes[path.Ext(name)]
		if !known || strings.Contains(name, "/") {
			http.NotFound(w, r)
			return
		}
		serveFile(w, r, files, "assets/"+name, contentType)
	})
	routeCourses(mux, page, tu, ide, env, key, set.Language)
	registry := tu.Registry()
	routeEnvironment(mux, env, registry.Now, set.Language)
	routeKits(mux, page, registry.Now, set.Language)
	routeConfirmation(mux, registry, env, ide, set.Language)
	routeKitDeletion(mux, tu, env)
	routeSettings(mux, page, set, ide)
	routeIDE(mux, tu, ide, env, key, set.Language)
	routeRun(mux, tu)
	routeShow(mux, tu, ide, env, key, set.Language)
	routePages(mux, tu, key)
	protection := http.NewCrossOriginProtection()
	pages := withHeaders(loopbackHost(protection.Handler(gate(key, set, mux))))
	bridged := protection.Handler(bridge(tu, ide, set, key))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ofIDE := ideCourse(r.Host); ofIDE {
			bridged.ServeHTTP(w, r)
			return
		}
		pages.ServeHTTP(w, r)
	})
}

// serveFile writes the file of the build with its type, or 404 if the build has no such file.
func serveFile(w http.ResponseWriter, r *http.Request, files fs.FS, name, contentType string) {
	body, err := fs.ReadFile(files, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(body)
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name, value := range headers {
			w.Header().Set(name, value)
		}
		w.Header().Set("Content-Security-Policy", ownPolicy(r.Host))
		next.ServeHTTP(w, r)
	})
}

// loopbackHost answers only a request addressed to this machine by its name: localhost — a name
// under it is an IDE's (ideCourse) — or a loopback address, with any port, since the editor may
// forward the port to another one. A page of another site whose name an attacker points at 127.0.0.1
// sends its own name, and gets 421.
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
// way, the calls of the model, the build of the image and the stop of the courses' containers have
// five seconds to finish; the streams of events end with ctx, and the calls, whose context is the
// tutor's, the build, whose context is the builder's, and the containers, whose context is their
// manager's, with gradus. Requests that have not finished are cut off, and Serve says so, as it says
// of calls, of a build and of containers that have not ended. A WebSocket of the bridge, which a
// stop does not wait for, ends with its container. A failure to serve is returned as it is.
func Serve(ctx context.Context, listener net.Listener, tu *tutor.Tutor, env Environment, ide IDE, set Settings, key token.Token) error {
	return serve(ctx, listener, Handler(tu, env, ide, set, key), waitFor(tu, env, ide))
}

// waitFor waits for the calls of the model, the build of the image and the stop of the containers.
func waitFor(tu *tutor.Tutor, env Environment, ide IDE) func(context.Context) error {
	return func(ctx context.Context) error {
		return errors.Join(tu.Wait(ctx), env.Wait(ctx), ide.Wait(ctx))
	}
}

// serve answers with the handler on the listener until ctx is done, then stops, and waits for what
// wait waits for, if anything.
func serve(ctx context.Context, listener net.Listener, handler http.Handler, wait func(context.Context) error) error {
	srv := newServer(handler)
	// A request's context is done once gradus stops, so that a stream of events ends with it, and
	// the stop does not wait for it.
	srv.BaseContext = func(net.Listener) context.Context { return ctx }
	served := make(chan error, 1)
	go func() { served <- srv.Serve(listener) }()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}

	stopping, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	var cutOff error
	if err := srv.Shutdown(stopping); err != nil {
		_ = srv.Close()
		cutOff = fmt.Errorf("the requests under way did not finish in %v and were cut off: %w", shutdownTimeout, err)
	}
	if wait == nil {
		return cutOff
	}
	return errors.Join(cutOff, wait(stopping))
}

// page writes the page of the interface, index.html of the build, whatever the path the interface
// draws.
type page func(w http.ResponseWriter, r *http.Request)

// htmlLang opens index.html of the build, in English and dark, the language and the theme of the
// interface with none chosen (DECISIONS.md, entry 24).
const htmlLang = `<html lang="en" data-theme="dark">`

// pageOf is the page of the build of files in the language and the theme of the settings, which the
// interface reads from <html lang> and <html data-theme> at its start, before it draws a word or a
// colour: lang gives "en" or "ru", and theme "dark" or "light", which the settings alone hold, so
// nothing but those is written into the page. A build that does not open as htmlLang is answered as
// it is, in English and dark.
func pageOf(files fs.FS, lang, theme func() string) page {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := fs.ReadFile(files, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		body = bytes.Replace(body, []byte(htmlLang), []byte(`<html lang="`+lang()+`" data-theme="`+theme()+`">`), 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}
}
