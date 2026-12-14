package server

import (
	"context"
	"net/http"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
)

// Environment is the course's environment (DECISIONS.md, entry 35): the image of a course's
// container, built on this machine by the learner's Docker, and its state. *image.Builder is it.
type Environment interface {
	// State is the environment's state, Docker asked anew unless a build runs.
	State(ctx context.Context) image.State
	// Build starts the build, unless one runs, Docker is missing or refusing or the image is there,
	// and gives the state it leaves.
	Build(ctx context.Context) image.State
	// Watch gives a channel that has a value when the state of the build changes, and its stop.
	Watch() (<-chan struct{}, func())
	// Wait waits for the build under way, which ends with gradus, until ctx ends.
	Wait(ctx context.Context) error
}

// minInterval is the least time between two events of the environment's stream: a build writes
// many lines a second, and the screen takes at most four states a second. A variable, so that a
// test need not wait as long.
var minInterval = 250 * time.Millisecond

// routeEnvironment adds what the interface asks of the course's environment, which is one for the
// machine, not one for each course: its state, its build, and the stream of its state, the name of
// its step in the language of the interface, lang.
func routeEnvironment(mux *http.ServeMux, env Environment, lang func() string) {
	mux.HandleFunc("GET /api/environment", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, stateIn(env.State(r.Context()), lang()))
	})
	mux.HandleFunc("POST /api/environment/build", func(w http.ResponseWriter, r *http.Request) {
		buildEnvironment(w, r, env, lang())
	})
	mux.HandleFunc("GET /api/environment/events", func(w http.ResponseWriter, r *http.Request) {
		streamEnvironment(w, r, env, lang)
	})
}

// buildEnvironment takes {}, the learner's action that builds the image, or builds it again after a
// failed build, and answers with the state it leaves: 202 and building — the build started, or one
// under way, which is not started twice —; 200 and built, the image there already; 409 with Docker
// missing or refusing, or with no build on this system. The body is JSON though it says nothing, as
// for the request of the next lesson (askLesson): a page of another site cannot send JSON without a
// preflight. The build goes on whatever happens to the page; it ends when gradus stops.
func buildEnvironment(w http.ResponseWriter, r *http.Request, env Environment, lang string) {
	var body struct{}
	if !readJSON(w, r, &body, `{}`, errLongBody) {
		return
	}
	state := stateIn(env.Build(r.Context()), lang)
	switch state.State {
	case image.Building:
		writeJSON(w, http.StatusAccepted, state)
	case image.Built:
		writeJSON(w, http.StatusOK, state)
	default:
		writeJSON(w, http.StatusConflict, state)
	}
}

// streamEnvironment is the state of the course's environment, as server-sent events, until the
// page goes or gradus stops: an event state with the JSON of GET /api/environment when the page
// comes, then again each time the build changes it — its step, a line of its output, its end —, at
// most once in minInterval, the last state always sent. A comment every heartbeat keeps the
// connection open, as the stream of a course's events does.
func streamEnvironment(w http.ResponseWriter, r *http.Request, env Environment, lang func() string) {
	changed, stop := env.Watch()
	defer stop()
	stream := &eventStream{w: w, rc: http.NewResponseController(w)}
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	send := func() error {
		if err := stream.send("state", "", stateIn(env.State(r.Context()), lang())); err != nil {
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

// stateIn is the state with the name of its step in the language of the interface.
func stateIn(state image.State, lang string) image.State {
	if state.Step != nil {
		step := *state.Step
		step.Name = image.StepIn(step.Name, lang)
		state.Step = &step
	}
	return state
}
