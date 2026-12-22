package container

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The example of a kit of the learner's own (DECISIONS.md, entry 45) runs in a container of its own,
// which is started, waited for, given its command and removed as a course's is, by the same code, under
// an id no course has. One thing of it is not a course's: the volume of the kit's cache has no name, so
// that it goes with the container — the example sees what the first course of the kit would, passes on
// nothing an earlier version left, and leaves nothing to a course.

// examplePrefix begins the id of the container of an example. A course's id begins with its year.
const examplePrefix = "kit-example-"

func isExample(id string) bool {
	return strings.HasPrefix(id, examplePrefix)
}

// Timings of an example, variables so that a test need not wait as long.
var (
	// lasts is how long the container of a kit of no command must run to have started.
	lasts = 2 * time.Second
	// fellWait is how long a container whose command did not run is given to be found ended.
	fellWait = 2 * time.Second
)

// Example runs the example of the kit: the command argv in the folder dir of the folder workspace, for
// at most limit, in a container of the kit of its own, removed with its volumes before it returns; with
// no argv, of a kit of no command, the container is started, and must last. A command whose program
// could not be run is a Result too, with the code of a shell that says so. A container that did not
// start by its image, or ended before the command did, is a *NotReadyError of the state Crashed; one
// that Docker or the machine did not let start or run, an error of another type; one that cannot be
// started now, a *NotReadyError of another state; and a kit no longer the version the learner confirmed,
// ErrAnotherVersion. Once gradus stops it is ErrStopping.
func (m *Manager) Example(ctx context.Context, kit kits.Kit, workspace, dir string, argv []string, limit time.Duration) (Result, error) {
	id := examplePrefix + kit.ID + "-" + strings.ToLower(rand.Text()[:8])
	defer m.Hold(id)()
	defer m.removeExample(id)
	var res Result
	var err error
	if len(argv) > 0 {
		res, err = m.Exec(ctx, id, kit, workspace, dir, argv, limit)
	} else if _, err = m.started(ctx, id, kit, workspace); err == nil {
		if state, fell := m.fell(ctx, id, kit, lasts); fell {
			err = &NotReadyError{State: state}
		}
	}
	var said *notRunError
	refused := new(NotReadyError)
	switch {
	case ctx.Err() != nil:
		return Result{}, ctx.Err()
	case m.stopping():
		return Result{}, ErrStopping
	case errors.As(err, &refused):
		return Result{}, m.blamed(id, refused)
	case errors.Is(err, ErrAnotherVersion):
		return Result{}, err
	case err == nil && (res.Code != killed || res.TimedOut):
		return res, nil
	}
	// The container may have ended under the command, which Docker says in words of its own, or by the
	// code of a command killed; its end is known a little later.
	if state, fell := m.fell(ctx, id, kit, fellWait); fell {
		return Result{}, m.blamed(id, &NotReadyError{State: state})
	}
	if err == nil {
		return res, nil
	}
	if errors.As(err, &said) && !said.byDaemon() {
		return said.Result, nil
	}
	return Result{}, err
}

// blamed is the error of the container of the id, but, of a crash that says nothing of the kit, only what
// it said.
func (m *Manager) blamed(id string, err *NotReadyError) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.courses[id]; ok && c.box != nil && c.box.outside && err.State.State == Crashed {
		return errors.New(err.State.Error)
	}
	return err
}

// fell waits for the container of the id to have crashed, for at most within, and gives its state if it
// has.
func (m *Manager) fell(ctx context.Context, id string, kit kits.Kit, within time.Duration) (image.State, bool) {
	changed, unwatch := m.Watch(id)
	defer unwatch()
	timer := time.NewTimer(within)
	defer timer.Stop()
	for {
		if state, crashed := m.crashed(id, kit); crashed {
			return state, true
		}
		select {
		case <-changed:
		case <-timer.C:
			return image.State{}, false
		case <-ctx.Done():
			return image.State{}, false
		case <-m.ctx.Done():
			return image.State{}, false
		}
	}
}

// removeExample removes the container of an example, and forgets its id, which no other has. A daemon
// too slow for the time a stop of gradus leaves is asked once more, with more.
func (m *Manager) removeExample(id string) {
	err := m.Remove(context.WithoutCancel(m.ctx), id)
	if err != nil && !m.stopping() {
		_ = m.docker(m.ctx, runTimeout, "rm", "--force", "--volumes", Name(m.uid, id))
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.deleted, id)
}
