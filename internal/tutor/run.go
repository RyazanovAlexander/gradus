package tutor

import (
	"context"
	"errors"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
	"github.com/RyazanovAlexander/gradus/kits"
)

// Containers runs a command of the model in the container of the course with the id, from its
// kit's image, on its workspace/, in the folder dir of it, for at most limit, and is told the kit of a
// course taken for this gradus: *container.Manager is it.
type Containers interface {
	Rekit(id, kit string)
	Exec(ctx context.Context, id string, kit kits.Kit, workspace, dir string, argv []string, limit time.Duration) (container.Result, error)
}

// Execute gives run, a tool of the tutor's calls, its way to the course's container: gradus's
// containers, nil for none, and gradus's own address for gradus mcp (package toolset). It is set before
// the first call.
func (t *Tutor) Execute(containers Containers, gradus string) {
	t.containers = containers
	t.execution = toolset.Execution{Gradus: gradus}
	if containers != nil {
		t.execution.Run = t.Run
	}
}

// NoKitError is a command refused because the course has no kit it may use now.
type NoKitError struct {
	Kit kits.Named
}

func (e *NoKitError) Error() string {
	return "the course has no kit to run it in: " + e.Kit.Why()
}

// CommandError is a command refused by the list of the course's kit, or by its folder.
type CommandError struct {
	Err error
}

func (e *CommandError) Error() string { return e.Err.Error() }

func (e *CommandError) Unwrap() error { return e.Err }

// Run runs a command of the model in the container of the course with the id: the one way of an API's
// loop and of gradus mcp, whose request comes to gradus's own API. The course's kit is taken as it is
// now, not as the call of the model began with it: one of the learner's own whose files changed since,
// or that is gone, is refused with a *NoKitError, and a version confirmed since is the one the command
// runs in (DECISIONS.md, entry 45). The command is checked against that kit's list, and refused with a
// *CommandError, and runs for at most that kit's limit. A version replaced while the container was
// waited for is taken again.
func (t *Tutor) Run(ctx context.Context, id string, in workspace.RunInput) (container.Result, error) {
	for tries := 1; ; tries++ {
		res, err := t.runOnce(ctx, id, in)
		if tries == container.VersionTries || !errors.Is(err, container.ErrAnotherVersion) {
			return res, err
		}
	}
}

func (t *Tutor) runOnce(ctx context.Context, id string, in workspace.RunInput) (container.Result, error) {
	named, err := t.Kit(id)
	if err != nil {
		return container.Result{}, err
	}
	if named.Standing != kits.Ready {
		return container.Result{}, &NoKitError{Kit: named}
	}
	if t.containers == nil {
		return container.Result{}, errors.New("gradus has no container to run it in")
	}
	work := course.WorkspacePath(t.store.Folder(id))
	dir, err := workspace.CheckRun(work, named.Kit.Commands, in)
	if err != nil {
		return container.Result{}, &CommandError{Err: err}
	}
	return t.containers.Exec(ctx, id, named.Kit, work, dir, in.Command, named.Kit.Commands.Limit)
}
