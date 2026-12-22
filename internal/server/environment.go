package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// Environment is the environment of the courses of each kit (DECISIONS.md, entries 35 and 41): the
// image of the kit's container, built on this machine by the learner's Docker, and its state; and the
// example of a kit of the learner's own, run in a container of the kit (entry 45).
// *example.Environment is it.
type Environment interface {
	// State is the state of the kit's image, Docker asked anew unless a build runs.
	State(ctx context.Context, kit kits.Kit) image.State
	// Build starts the build of the kit's image, unless one runs, Docker is missing or refusing or
	// the image is there, and gives the state it leaves.
	Build(ctx context.Context, kit kits.Kit) image.State
	// Example is the example of the kit as it is: under way, or how it ended; nil for one that has not
	// run, and for a kit of the binary.
	Example(kit kits.Kit) *example.State
	// Failure is the build of the image of the kit that failed by the kit's own fault, as gradus
	// remembers it, and whether there is one; Docker is not asked.
	Failure(kit kits.Kit) (image.State, bool)
	// Previous is the version of the kit of the learner's own that can be put back in the place of this
	// one and used at once, its image in Docker still; nil for none.
	Previous(ctx context.Context, kit kits.Kit) *kits.Previous
	// RunExample runs the example of the kit, unless it runs already, and gives the state of the kit's
	// image and whether the example runs: with no image there it does not.
	RunExample(ctx context.Context, kit kits.Kit) (image.State, bool)
	// Building says whether an image of the kit with the id is being built, whatever its version.
	Building(id string) bool
	// Delete deletes the kit of the learner's own with the id, whatever its state, and gives what of it
	// may be in Docker still, nil for nothing; a kit that is not there is kits.ErrNoOwn.
	Delete(id string) (*image.Left, error)
	// Watch gives a channel that has a value when the state of a build of the image of the kit with
	// the id, or that of its example, changes, whatever its version, and its stop.
	Watch(kit string) (<-chan struct{}, func())
	// Wait waits for the builds and the examples under way, which end with gradus, until ctx ends.
	Wait(ctx context.Context) error
}

// minInterval is the least time between two events of the environment's stream: a build writes
// many lines a second, and the screen takes at most four states a second. A variable, so that a
// test need not wait as long.
var minInterval = 250 * time.Millisecond

// errGoneKit is why nothing is said of the environment of a kit: no course may take one of that id.
var errGoneKit = errors.New("there is no such kit")

// routeEnvironment adds what the interface asks of the environment of a kit, the kits being those of
// now when asked, which is one for the machine, not one for each course: its state, its build, the run
// of its example, and the stream of its state, the name of its step in the language of the interface,
// lang. The lesson's page asks for its course's kit,
// the page of a kit for its own (entry 41); a kit gradus does not have is 404, and one of the learner's
// own that is not confirmed as it is, or cannot be read, 409 with which, `why`: it has no environment
// (entry 45).
func routeEnvironment(mux *http.ServeMux, env Environment, now func() kits.Snapshot, lang func() string) {
	kitOf := func(w http.ResponseWriter, r *http.Request) (kits.Kit, bool) {
		switch named := now().Named(r.PathValue("kit")); named.Standing {
		case kits.Ready:
			return named.Kit, true
		case kits.Unconfirmed:
			writeRefusal(w, "the files of this kit, as they are now, are not confirmed", string(named.Standing))
		case kits.Unreadable:
			writeRefusal(w, "gradus cannot read this kit", string(named.Standing))
		default:
			writeError(w, http.StatusNotFound, errGoneKit.Error())
		}
		return kits.Kit{}, false
	}
	mux.HandleFunc("GET /api/environment/{kit}", func(w http.ResponseWriter, r *http.Request) {
		if kit, ok := kitOf(w, r); ok {
			waitForDocker(w)
			writeJSON(w, http.StatusOK, environmentOf(r.Context(), env, env.State(r.Context(), kit), kit, lang()))
		}
	})
	mux.HandleFunc("POST /api/environment/{kit}/build", func(w http.ResponseWriter, r *http.Request) {
		if kit, ok := kitOf(w, r); ok {
			buildEnvironment(w, r, env, kit, lang())
		}
	})
	mux.HandleFunc("POST /api/environment/{kit}/example", func(w http.ResponseWriter, r *http.Request) {
		if kit, ok := kitOf(w, r); ok {
			runExample(w, r, env, kit, lang())
		}
	})
	mux.HandleFunc("GET /api/environment/{kit}/events", func(w http.ResponseWriter, r *http.Request) {
		if kit, ok := kitOf(w, r); ok {
			streamEnvironment(w, r, env, kit.ID, now, lang)
		}
	})
}

// waitForDocker lets the answer be written however long Docker takes to say how it is: each question put
// to it has a limit of its own, as long as the server's to write an answer, and an answer may take
// several.
func waitForDocker(w http.ResponseWriter) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
}

// buildEnvironment takes {}, the learner's action that builds the kit's image, or builds it again
// after a failed build, and answers with the state it leaves: 202 and building — the build started,
// or one under way, which is not started twice —; 200 and built, the image there already; 409 with
// Docker missing or refusing, or with no build on this system. The body is JSON though it says
// nothing, as for the request of the next lesson (askLesson): a page of another site cannot send
// JSON without a preflight. The build goes on whatever happens to the page; it ends when gradus
// stops.
func buildEnvironment(w http.ResponseWriter, r *http.Request, env Environment, kit kits.Kit, lang string) {
	var body struct{}
	if !readJSON(w, r, &body, `{}`, errLongBody) {
		return
	}
	waitForDocker(w)
	state := environmentOf(r.Context(), env, env.Build(r.Context(), kit), kit, lang)
	switch state.State.State {
	case image.Building:
		writeJSON(w, http.StatusAccepted, state)
	case image.Built:
		writeJSON(w, http.StatusOK, state)
	default:
		writeJSON(w, http.StatusConflict, state)
	}
}

// runExample takes {}, the learner's action that runs the example of a kit of their own, again or for
// the first time (DECISIONS.md, entry 45), and answers with the state of the kit's environment: 202, its
// example running, one under way not started twice; or 409, with no image of the kit there, or gradus
// stopping. The example of a kit of the binary is not run here: 404. The body is JSON as that of a build
// is, and the run goes on whatever happens to the page.
func runExample(w http.ResponseWriter, r *http.Request, env Environment, kit kits.Kit, lang string) {
	if !kit.Own() {
		writeError(w, http.StatusNotFound, "gradus runs the example of a kit of the learner's own alone")
		return
	}
	var body struct{}
	if !readJSON(w, r, &body, `{}`, errLongBody) {
		return
	}
	waitForDocker(w)
	state, runs := env.RunExample(r.Context(), kit)
	status := http.StatusAccepted
	if !runs {
		status = http.StatusConflict
	}
	writeJSON(w, status, environmentOf(r.Context(), env, state, kit, lang))
}

// streamEnvironment is the state of the kit's environment, as server-sent events, until the page
// goes or gradus stops: an event state with the JSON of GET /api/environment/{kit} when the page
// comes, then again each time the build changes it — its step, a line of its output, its end —, or the
// example of the kit begins or ends, at most once in minInterval, the last state always sent. A comment every heartbeat keeps the
// connection open, as the stream of a course's events does. Each state is of the kit with the id as
// it is then; once no course may take it the stream ends, and the page that comes again is told why.
func streamEnvironment(w http.ResponseWriter, r *http.Request, env Environment, id string, now func() kits.Snapshot, lang func() string) {
	changed, stop := env.Watch(id)
	defer stop()
	stream := &eventStream{w: w, rc: http.NewResponseController(w)}
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	send := func() error {
		named := now().Named(id)
		if named.Standing != kits.Ready {
			return errGoneKit
		}
		if err := stream.send("state", "", environmentOf(r.Context(), env, env.State(r.Context(), named.Kit), named.Kit, lang())); err != nil {
			return err
		}
		return stream.flush()
	}
	if send() != nil {
		return
	}
	sent := time.Now()
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	// due is the time the next state is sent at, when one is waiting for minInterval to pass.
	var due <-chan time.Time
	for {
		var err error
		select {
		case <-changed:
			if due != nil {
				continue
			}
			if wait := minInterval - time.Since(sent); wait > 0 {
				due = time.After(wait)
				continue
			}
			err = send()
			sent = time.Now()
		case <-due:
			due = nil
			err = send()
			sent = time.Now()
		case <-ticker.C:
			if err = stream.write(": ping\n\n"); err == nil {
				err = stream.flush()
			}
		case <-r.Context().Done():
			return
		}
		if err != nil {
			return
		}
	}
}

// environmentState is the state of the environment of a kit, as GET /api/environment/{kit} gives it:
// that of its image, and, once the image is there, of the example of a kit of the learner's own,
// absent while it has not run; and, beside a failed build, the version of such a kit that can be put
// back and used at once, absent for none.
type environmentState struct {
	image.State
	Example  *example.State `json:"example,omitempty"`
	Previous *kits.Previous `json:"previous,omitempty"`
}

// environmentOf is the environment of the kit whose image has the state, in the language of the interface.
func environmentOf(ctx context.Context, env Environment, state image.State, kit kits.Kit, lang string) environmentState {
	s := environmentState{State: stateIn(state, kit, lang)}
	switch state.State {
	case image.Built:
		s.Example = env.Example(kit)
	case image.Failed:
		s.Previous = previousOf(ctx, env, kit)
	}
	return s
}

// previousOf is the version the learner may put back beside a failed build of the kit; the binary's
// kits have none.
func previousOf(ctx context.Context, env Environment, kit kits.Kit) *kits.Previous {
	if !kit.Own() {
		return nil
	}
	return env.Previous(ctx, kit)
}

// stateIn is the state of the kit's image with the name of its step in the language of the
// interface, as the kit names it, and the version of the kit it is of.
func stateIn(state image.State, kit kits.Kit, lang string) image.State {
	state.Version = kit.Confirmed
	if state.Step != nil {
		step := *state.Step
		step.Name = kit.StepIn(step.Name, lang)
		state.Step = &step
	}
	return state
}
