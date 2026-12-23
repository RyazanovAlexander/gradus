package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
)

// IDE is the IDE of a course's lessons (DECISIONS.md, entries 35 and 41): the web interface of the
// course's kit in the course's container, which the bridge of /ide/ reaches by the kit's relay. *container.Manager is it.
type IDE interface {
	// State is the state of the course's container, or, while it has none, the image's of its kit,
	// or, with no kit, container.NoKit.
	State(ctx context.Context, id string, kit kits.Kit) image.State
	// Start starts the course's container from the image of its kit on its folder of the workspace,
	// unless one starts or runs, and gives the state it leaves; with no image built, the image's, and
	// nothing starts, nor with no kit.
	Start(ctx context.Context, id string, kit kits.Kit, workspace string) (image.State, error)
	// Watch gives a channel that has a value when the state of the course's IDE changes, and its
	// stop.
	Watch(id string) (<-chan struct{}, func())
	// Hold says that a page of the course is open, and gives what says it has gone.
	Hold(id string) (release func())
	// Rekit says that the course's goal, confirmed, names the kit, by its id: a container of another
	// kit's image stops at once, and the course's page is told its new state.
	Rekit(id, kit string)
	// Living is the state of the course's container that starts or runs from a version of the kit with
	// the id, whichever, and that version; false if there is none.
	Living(id, kit string) (image.State, kits.Kit, bool)
	// Wake tells the page of every course to take its state again: a kit was confirmed.
	Wake()
	// Remove removes the course's container now, the course being deleted, and starts none for it
	// again; it waits for the removal until ctx ends.
	Remove(ctx context.Context, id string) error
	// Transport is the transport of the bridge to the kit's web interface in the course's container,
	// nil while it neither starts nor runs, or the kit has none.
	Transport(id string) http.RoundTripper
	// Wait stops the containers, once gradus stops, and waits for them until ctx ends.
	Wait(ctx context.Context) error
	// Shower shows a path of the course's workspace in the course's environment, the IDE (show.go).
	Shower
	// Painter writes the theme of the interface into the IDE of every course whose container runs.
	Painter
}

// idePrefix begins the path of the bridge, on the origin of the course's IDE (ideCourse):
// /ide/{id}/{key}/ is the kit's web interface in the container of the course (idePath).
const idePrefix = "/ide/"

// ideState is the state of the course's IDE as the screen takes it: that of its container —
// starting, running, crashed —, with the address of its bridge, on the origin of the course's IDE,
// which a kit with no web interface does not frame; or no-limits, with those Docker cannot hold, for one
// not started for want of them (entry 44), or unsupported, with its cause, for one not started on a rootless
// Docker (entry 35); or, with no container, the image's of the course's kit, as GET /api/environment/{kit} gives it — Docker missing, refusing or unsupported, the image not
// built, building with its step and its output, failed, or built, when a start would start the
// container —; or no-kit, for a course whose goal names no kit gradus may run, which has no IDE (DECISIONS.md, entry
// 41), with why beside the kit it names: gone, or, of the learner's own, unconfirmed or unreadable
// (entry 45). A container of such a kit that runs already has its own state, and why beside it. The name of its step in the language
// of the interface; the course's kit, whose image the lesson's page builds; the kind of its web
// interface — code-server, another, or none, whose lessons show the IDE's area only while the
// learner has something to do there —; and, while the image is not built, the hosts its build
// reaches, absent for a kit that says nothing of them and none for one that says it downloads
// nothing, and the kit's facts of it, which the card of the build lists, in that language too, and
// the names of gradus's short list that widen the boundary of the kit's container (DECISIONS.md,
// entry 44), in gradus's order, which the card says in gradus's own words beside the boundary,
// absent for none.
type ideState struct {
	image.State
	Address   string          `json:"address,omitempty"`
	Kit       string          `json:"kit,omitempty"`
	Interface string          `json:"interface,omitempty"`
	Hosts     []hostView      `json:"hosts,omitzero"`
	Build     *buildView      `json:"build,omitempty"`
	Widen     []kits.Widening `json:"widen,omitempty"`
	Why       kits.Standing   `json:"why,omitempty"`
	// Example and Previous are of a kit of the learner's own (entry 45): how its example ended, beside a
	// container that crashed, and the version that can be put back, beside a build that failed.
	Example  *example.State `json:"example,omitempty"`
	Previous *kits.Previous `json:"previous,omitempty"`
}

// hostView is what a kit's build fetches and from which hosts, as the card of a build lists them.
type hostView struct {
	What  string   `json:"what"`
	Hosts []string `json:"hosts"`
}

// buildView are the kit's facts of its build, in the language of the interface, as the card of a
// build lists them: what the environment holds, how long the build takes, how much it downloads and
// how much it takes on the disk; each absent where the kit says nothing of it.
type buildView struct {
	Contents string `json:"contents,omitempty"`
	Time     string `json:"time,omitempty"`
	Download string `json:"download,omitempty"`
	Disk     string `json:"disk,omitempty"`
}

// stateOfIDE is the state of the IDE of a course, whose address (ideAddress) it gives once a container
// has it, env giving what stands beside a failure.
func stateOfIDE(ctx context.Context, env Environment, address string, state image.State, kit kits.Kit, lang string) ideState {
	s := ideState{State: stateIn(state, kit, lang), Kit: kit.ID, Interface: kit.Container.Interface()}
	switch state.State {
	case image.Failed:
		s.Previous = previousOf(ctx, env, kit)
	case container.Crashed:
		s.Example = env.Example(kit)
	}
	switch state.State {
	case container.Starting, container.Running, container.Crashed:
		s.Address = address
	case image.NotBuilt:
		if kit.Hosts != nil {
			s.Hosts = make([]hostView, 0, len(kit.Hosts))
		}
		for _, host := range kit.Hosts {
			s.Hosts = append(s.Hosts, hostView{What: host.What.In(lang), Hosts: host.Hosts})
		}
		facts := buildView{
			Contents: kit.Build.Contents.In(lang),
			Time:     kit.Build.Time.In(lang),
			Download: kit.Build.Download.In(lang),
			Disk:     kit.Build.Disk.In(lang),
		}
		if facts != (buildView{}) {
			s.Build = &facts
		}
		if widened := kit.Container.Widened(); len(widened) > 0 {
			s.Widen = widened
		}
	}
	return s
}

// ideOf is the state of the IDE of the course whose goal names the kit, as stateOfIDE gives it: of a
// kit that is ready, or of none, as the containers say; of one gradus may not run now, that of its
// container if it lives — started from files the learner confirmed, it goes on to its ordinary end —,
// and else no-kit, Docker not asked (DECISIONS.md, entry 45).
func ideOf(ctx context.Context, ide IDE, env Environment, address, id string, named kits.Named, lang string) ideState {
	if named.Standing == kits.Ready || named.Standing == kits.NoKit {
		return stateOfIDE(ctx, env, address, ide.State(ctx, id, named.Kit), named.Kit, lang)
	}
	s := ideState{State: image.State{State: container.NoKit}, Kit: named.ID}
	if state, kit, lives := ide.Living(id, named.ID); lives {
		s = stateOfIDE(ctx, env, address, state, kit, lang)
	}
	s.Why = named.Standing
	return s
}

// routeIDE adds what the screen asks of a course's IDE: its state, and its start, in the language of
// the interface, lang.
func routeIDE(mux *http.ServeMux, tu *tutor.Tutor, ide IDE, env Environment, key token.Token, lang func() string) {
	mux.HandleFunc("GET /api/courses/{id}/ide", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !tu.Store().Has(id) {
			fail(w, course.ErrNotFound)
			return
		}
		named, err := tu.Kit(id)
		if err != nil {
			fail(w, err)
			return
		}
		waitForDocker(w)
		writeJSON(w, http.StatusOK, ideOf(r.Context(), ide, env, ideAddress(id, r.Host, key), id, named, lang()))
	})
	mux.HandleFunc("POST /api/courses/{id}/ide", func(w http.ResponseWriter, r *http.Request) {
		startIDE(w, r, tu, ide, env, key, lang())
	})
}

// startIDE takes {}, the lesson's page that opens, or the button that restarts the IDE whose
// container crashed, and starts the course's container from the image of its kit unless one starts
// or runs: 202 and starting, the container started or starting already; 200 and running; 409 with
// the image's state when there is no image to start it from — Docker missing or refusing, the image
// not built, building or failed —, and the page asks again once it is built, or with no-kit, for a
// course whose goal names no kit gradus may run, whose container, if one lives, goes on; 503 once
// gradus stops. The body is JSON though it says nothing, as
// for the request of the next lesson (askLesson): a page of another site cannot send JSON without
// a preflight.
func startIDE(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, ide IDE, env Environment, key token.Token, lang string) {
	var body struct{}
	if !readJSON(w, r, &body, `{}`, errLongBody) {
		return
	}
	id := r.PathValue("id")
	if !tu.Store().Has(id) {
		fail(w, course.ErrNotFound)
		return
	}
	waitForDocker(w)
	var state ideState
	for tries := 1; ; tries++ {
		named, err := tu.Kit(id)
		if err != nil {
			fail(w, err)
			return
		}
		if named.Standing != kits.Ready && named.Standing != kits.NoKit {
			state = ideOf(r.Context(), ide, env, ideAddress(id, r.Host, key), id, named, lang)
			break
		}
		started, err := ide.Start(r.Context(), id, named.Kit, course.WorkspacePath(tu.Store().Folder(id)))
		if errors.Is(err, container.ErrAnotherVersion) && tries < container.VersionTries {
			// The kit was confirmed or changed since it was taken.
			continue
		}
		switch {
		case errors.Is(err, container.ErrStopping):
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		case err != nil:
			fail(w, err)
			return
		}
		state = stateOfIDE(r.Context(), env, ideAddress(id, r.Host, key), started, named.Kit, lang)
		break
	}
	status := http.StatusConflict
	switch state.State.State {
	case container.Starting:
		status = http.StatusAccepted
	case container.Running:
		status = http.StatusOK
	}
	writeJSON(w, status, state)
}

// watchIDE gives the states of the course's IDE for its stream: the state when the stream comes,
// then each new one, at most once in minInterval — a build writes many lines a second —, the same
// state not twice, and the latest only, if the stream has not taken the one before. The state is
// asked outside the stream's own loop: with no container, it asks Docker, which may take its time,
// and the entries of the journal do not wait for it. It ends with ctx, or by stop, which waits for
// it. The name of a step is in the language lang gives as each state is asked, and the course's kit is
// the one kitOf gives then. A change of the course's container wakes it, a goal confirmed among them
// (IDE.Rekit) and a kit of the learner's own confirmed (IDE.Wake), and a change of the build of the course's kit's image alone, watched anew when the
// kit changes: the build of another kit wakes no course but its own (DECISIONS.md, entry 41). address
// is that of the IDE for the page that asked for the stream (ideAddress).
func watchIDE(ctx context.Context, address string, ide IDE, env Environment, id string, kitOf func() kits.Named, lang func() string) (states <-chan ideState, stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	out := make(chan ideState, 1)
	changed, unwatch := ide.Watch(id)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer unwatch()
		// built has a value when the build of the image of the kit watched changes; none for no kit.
		var built <-chan struct{}
		unbuilt, watched := func() {}, ""
		defer func() { unbuilt() }()
		var last []byte
		for {
			named := kitOf()
			// Watched before the state is asked, so that no change after it is missed; and by the id, of a
			// kit gradus may not run now too: its files put back by hand wake nobody, and the build after
			// them must.
			if named.ID != watched {
				unbuilt()
				built, unbuilt, watched = nil, func() {}, named.ID
				if named.ID != "" {
					built, unbuilt = env.Watch(named.ID)
				}
			}
			state := ideOf(ctx, ide, env, address, id, named, lang())
			if ctx.Err() != nil {
				return
			}
			if body, err := json.Marshal(state); err == nil && !bytes.Equal(body, last) {
				last = body
				// Only this goroutine sends: once the one not taken is dropped, there is room.
				select {
				case <-out:
				default:
				}
				out <- state
			}
			asked := time.Now()
			select {
			case <-changed:
			case <-built:
			case <-ctx.Done():
				return
			}
			if wait := minInterval - time.Since(asked); wait > 0 {
				select {
				case <-time.After(wait):
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out, func() {
		cancel()
		<-done
	}
}

// bridge answers the origin of a course's IDE (entry 45), where nothing is but /ide/{id}/{key}/… of that
// course: any other path, and another course's, is 404. The key is asked of each request, a WebSocket
// too, before anything is said of the course: without it, or with another, the answer is 403 and the
// page that says where the address is (entry 46). It answers by the kit's web interface,
// code-server for one, in the container of the course (entry 35), through the transport of its
// bridge: the prefix /ide/{id}/{key} taken off, of the address and of the Referer, so
// that no program there reads the key in a request, the Host passed as it came — code-server compares the
// Origin of a WebSocket with it —, and the answers passed with their headers as they are, so that a
// file of workspace/ that code-server gives keeps its own Content-Security-Policy, with sandbox, and
// its nosniff, and the workbench is not refused a frame by gradus's policy; two policies are added
// beside them, that no site but gradus may frame them and ideGuard (idePolicies), and one that keeps the
// address of the page from other sites. An upgrade to a
// WebSocket must come from this very origin: one of another, or with none, is refused, 403, since
// code-server takes a WebSocket with no Origin, and a check of the site covers no GET. /ide/{id}/{key}
// is sent to the same with a slash, whose relative addresses the workbench loads; a course that is not there is
// 404, and one whose container neither starts nor runs 503: a page that reaches the bridge starts
// nothing.
func bridge(tu *tutor.Tutor, ide IDE, set Settings, key token.Token) http.Handler {
	quiet := log.New(io.Discard, "", 0)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		below, bridged := strings.CutPrefix(r.URL.EscapedPath(), idePrefix)
		id, below, _ := strings.Cut(below, "/")
		given, rest, found := strings.Cut(below, "/")
		if of, _ := ideCourse(r.Host); !bridged || id != of {
			ideNotFound(w)
			return
		}
		if !key.Opens(ideKey(id), given) {
			writeGate(w, http.StatusForbidden, ideFramers(r.Host), "", said(set.Language(), set.Theme(), shutTitle, shutWhat))
			return
		}
		if !tu.Store().Has(id) {
			ideNotFound(w)
			return
		}
		prefix := idePath(id, key)
		if !found {
			target := prefix
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusPermanentRedirect)
			return
		}
		if isUpgrade(r) && !sameOrigin(r) {
			http.Error(w, "a WebSocket of the IDE is taken only from its own page", http.StatusForbidden)
			return
		}
		transport := ide.Transport(id)
		if transport == nil {
			http.Error(w, "the IDE of this course is not running: the lesson's page starts it", http.StatusServiceUnavailable)
			return
		}
		path, err := url.PathUnescape("/" + rest)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		proxy := &httputil.ReverseProxy{
			Transport: transport,
			Rewrite: func(pr *httputil.ProxyRequest) {
				pr.Out.URL.Scheme = "http"
				pr.Out.URL.Host = "code-server"
				pr.Out.URL.Path = path
				pr.Out.URL.RawPath = "/" + rest
				pr.Out.Host = pr.In.Host
				pr.Out.Header.Del("Referer")
				if referer := refererBelow(pr.In, prefix); referer != "" {
					pr.Out.Header.Set("Referer", referer)
				}
			},
			ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
				http.Error(w, "code-server in the course's container did not answer: "+err.Error(), http.StatusBadGateway)
			},
			// No site but gradus may frame the IDE, which would lead the learner's clicks into its
			// terminal: code-server says nothing of its frame. These are added to code-server's own,
			// none of which is changed: a browser holds to every policy it is given, so the sandbox of a
			// file of workspace/ stays. An X-Frame-Options of its own, which knows no other origin than the
			// answer's, is passed over by a browser that reads frame-ancestors.
			ModifyResponse: func(response *http.Response) error {
				for _, policy := range idePolicies(id, r.Host) {
					response.Header.Add("Content-Security-Policy", policy)
				}
				// The key is in the address of the page, which no other site is told: of several policies
				// the browser takes the last it knows.
				response.Header.Add("Referrer-Policy", "same-origin")
				return nil
			},
			// A WebSocket closed by the page, or by a container that stopped, is no fault to report.
			ErrorLog: quiet,
		}
		// The IDE loads files of some megabytes, and code-server may answer slowly: an answer of the
		// bridge has no deadline of the server's ten seconds, as the stream of a course has none, and
		// a WebSocket, taken over, has none either. A recorder of a test has no deadlines to clear.
		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(time.Time{})
		_ = rc.SetWriteDeadline(time.Time{})
		proxy.ServeHTTP(w, r)
	})
}

// ideNotFound answers a path of an IDE's origin where there is none.
func ideNotFound(w http.ResponseWriter) {
	http.Error(w, "there is only the IDE of a course here, at the address its lesson has", http.StatusNotFound)
}

// isUpgrade says whether the request asks to upgrade its connection, by Upgrade or by the token of
// Connection.
func isUpgrade(r *http.Request) bool {
	if r.Header.Get("Upgrade") != "" {
		return true
	}
	for _, value := range r.Header.Values("Connection") {
		for token := range strings.SplitSeq(value, ",") {
			if strings.EqualFold(strings.TrimSpace(token), "upgrade") {
				return true
			}
		}
	}
	return false
}

// sameOrigin says whether the request has one Origin, and it is that of the IDE it asks: plain HTTP,
// on which gradus serves 127.0.0.1 alone, and the Host it was sent to, which the bridge has checked.
func sameOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	own := url.URL{Scheme: "http", Host: r.Host}
	return len(origins) == 1 && strings.EqualFold(origins[0], own.String())
}
