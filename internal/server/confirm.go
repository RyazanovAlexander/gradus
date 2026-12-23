package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"

	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/example"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
)

// kitConfirmation is what the learner is shown of a kit of their own to confirm it, as GET
// /api/kits/{id}/confirmation gives it (DECISIONS.md, entry 45): whether it is confirmed as it is —
// kits.Ready —, waits for it — kits.Unconfirmed — or cannot be read — kits.Unreadable, with why, in
// English, as the errors of a build are, but a fault of the YAML of its files in the language of the
// interface, and so are all of them once their folder cannot be read —; and, of one gradus reads, its card, with the hash the
// confirmation names, and the contents of its files that are text, by their paths, all of one reading
// of the folder; and, of any, the hash of its files, if they could all be read, and the earlier version
// the learner may put back in their place, if one is kept. MarksFault is why the learner's confirmations
// could not be read, if they could not: no kit of their own is confirmed then, and a confirmation writes
// them anew, without those of the other kits:
//
//	{"id": "own-haskell", "standing": "unconfirmed", "hash": "9f86…", "card": {"hash": "9f86…", …},
//	 "texts": {"image/Dockerfile": "FROM …", …}, "previous": {"hash": "2c26…", "standing": "ready"}}
type kitConfirmation struct {
	ID         string            `json:"id"`
	Standing   kits.Standing     `json:"standing"`
	Hash       string            `json:"hash,omitempty"`
	Error      string            `json:"error,omitempty"`
	Card       *kits.Card        `json:"card,omitempty"`
	Texts      map[string]string `json:"texts,omitempty"`
	Previous   *kits.Previous    `json:"previous,omitempty"`
	MarksFault string            `json:"marksFault,omitempty"`
}

// routeConfirmation adds the confirmation of a kit of the learner's own: what it is of, and the
// confirmation itself, which starts the kit's build; and the return of the version before it.
func routeConfirmation(mux *http.ServeMux, registry *kits.Registry, env Environment, ide IDE, lang func() string) {
	mux.HandleFunc("GET /api/kits/{id}/confirmation", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		now := registry.Now()
		own, found := now.OwnKit(id)
		named := now.Named(id)
		switch {
		case found:
		case now.Fault != nil && named.Standing == kits.Unreadable:
			// The folder of the learner's kits cannot be read, this one among them.
			own.Err = unreadFolder(now.Fault)
		default:
			writeError(w, http.StatusNotFound, "there is no kit of your own "+id)
			return
		}
		shown := kitConfirmation{ID: id, Standing: named.Standing, Hash: own.Hash}
		if own.Err != nil {
			shown.Error = kits.Said(own.Err, lang())
		} else {
			card := own.Card()
			shown.Card, shown.Texts = &card, own.Texts()
		}
		if now.MarksFault != nil {
			shown.MarksFault = now.MarksFault.Error()
		}
		if previous, kept := registry.Previous(own); found && kept {
			shown.Previous = &previous
		}
		writeJSON(w, http.StatusOK, shown)
	})
	mux.HandleFunc("POST /api/kits/{id}/confirm", func(w http.ResponseWriter, r *http.Request) {
		confirmKit(w, r, registry, env, ide, lang())
	})
	mux.HandleFunc("POST /api/kits/{id}/previous", func(w http.ResponseWriter, r *http.Request) {
		putBackKit(w, r, registry, env, ide, lang())
	})
}

// unreadFolder says why the folder of the learner's own kits cannot be read, with no path of their disk.
func unreadFolder(fault error) error {
	if failed := new(fs.PathError); errors.As(fault, &failed) {
		fault = failed.Err
	}
	return fmt.Errorf("the folder of your own kits cannot be read: %w", fault)
}

// confirmKit takes {"hash": "…"}, the hash of the files the learner was shown, and is their one action
// that confirms the kit and builds it (DECISIONS.md, entry 45): the mark is written, the build of those
// very files started, and the answer is the state of the environment the build leaves, as GET
// /api/environment/{kit} gives it — 202 and building, or 200 and any other: the image there already, or
// Docker missing or refusing, the kit confirmed all the same. Files that have another hash by now are
// refused, 409, with why, "changed", and so is a kit that cannot be read, "unreadable"; a kit the
// learner's folder does not hold, one of the binary among them, is 404. A mark that could not be
// written is 500, and then nothing is confirmed or built. The body is JSON, so a page of another site
// cannot send it without a preflight, and the page of a kit's IDE is one.
func confirmKit(w http.ResponseWriter, r *http.Request, registry *kits.Registry, env Environment, ide IDE, lang string) {
	var body struct {
		Hash string `json:"hash"`
	}
	const shape = `{"hash": "…"}`
	if !readJSON(w, r, &body, shape, errLongBody) {
		return
	}
	if body.Hash == "" {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	kit, err := registry.Confirm(r.PathValue("id"), body.Hash)
	if err != nil {
		refuseKit(w, err)
		return
	}
	// The courses on the kit have it again, or have another version of it, whatever Docker answers.
	ide.Wake()
	// The page that asked may go before Docker answers: the kit is confirmed, and its build with it.
	waitForDocker(w)
	ctx := context.WithoutCancel(r.Context())
	state := environmentOf(ctx, env, env.Build(ctx, kit), kit, lang)
	status := http.StatusOK
	if state.State.State == image.Building {
		status = http.StatusAccepted
	}
	writeJSON(w, status, state)
}

// refuseKit answers why a kit of the learner's own was not confirmed or not put back, or a failure of it
// not given.
func refuseKit(w http.ResponseWriter, err error) {
	standing := new(tutor.StandingError)
	switch {
	case errors.As(err, &standing):
		writeRefusal(w, err.Error(), string(standing.Standing))
	case errors.Is(err, kits.ErrNoOwn):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, kits.ErrAnotherHash):
		writeRefusal(w, err.Error(), "changed")
	case errors.Is(err, kits.ErrUnreadable):
		writeRefusal(w, err.Error(), string(kits.Unreadable))
	case errors.Is(err, kits.ErrNoPrevious), errors.Is(err, kits.ErrNoDraft):
		writeRefusal(w, err.Error(), "none")
	default:
		fail(w, err)
	}
}

// putBackKit takes {"hash": "…", "replaces": "…"}, the hash of the earlier version, as GET
// /api/kits/{id}/confirmation gives it, and that of the files in its place, as it gives that too, "" for none, and is the
// learner's one action that puts the earlier version back (DECISIONS.md, entry 45), with no build: its
// image was kept with it. The answer, 200, is the state of its environment, as GET
// /api/environment/{kit} gives it; or, of a version the learner had never confirmed, which waits for it
// now, {"why": "unconfirmed"}, and "unreadable" of one gradus cannot read. It is refused as a
// confirmation is, and, with no version kept, 409, "none".
func putBackKit(w http.ResponseWriter, r *http.Request, registry *kits.Registry, env Environment, ide IDE, lang string) {
	var body struct {
		Hash     string  `json:"hash"`
		Replaces *string `json:"replaces"`
	}
	const shape = `{"hash": "…", "replaces": "…"}`
	if !readJSON(w, r, &body, shape, errLongBody) {
		return
	}
	if body.Hash == "" || body.Replaces == nil {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	named, err := registry.PutBack(r.PathValue("id"), body.Hash, *body.Replaces)
	if err != nil {
		refuseKit(w, err)
		return
	}
	ide.Wake()
	if named.Standing != kits.Ready {
		writeJSON(w, http.StatusOK, map[string]kits.Standing{"why": named.Standing})
		return
	}
	// Asked for, the version is the kit's current one: a build of the other removes nothing of it.
	waitForDocker(w)
	ctx := context.WithoutCancel(r.Context())
	writeJSON(w, http.StatusOK, environmentOf(ctx, env, env.State(ctx, named.Kit), named.Kit, lang))
}

// draftFiles is what the learner may open on the card of a draft, as GET /api/courses/{id}/kit/{tool} gives
// it: the card itself is in the journal, with no contents. Texts are the contents of the files of that very
// card that are text, by their paths, as JSON, which no browser runs; MarksFault is as kitConfirmation's.
type draftFiles struct {
	Hash       string            `json:"hash"`
	Texts      map[string]string `json:"texts"`
	MarksFault string            `json:"marksFault,omitempty"`
}

// showKitFiles answers with the files of the draft whose card the call of show_kit numbered {tool} showed,
// while the card may be confirmed, and else as its confirmation would be refused, but for a call of the
// model under way; so a page knows before the learner acts that a card no longer holds. It changes
// nothing. A number that is no card of the course's is 404.
func showKitFiles(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor) {
	tool, err := strconv.ParseInt(r.PathValue("tool"), 10, 64)
	var shown kits.Own
	if err != nil {
		err = draft.ErrNoCard
	} else {
		shown, err = tu.ShownKit(r.PathValue("id"), tool)
	}
	switch {
	case errors.Is(err, draft.ErrNoCard):
		writeError(w, http.StatusNotFound, err.Error())
		return
	case err != nil:
		refuseKit(w, err)
		return
	}
	files := draftFiles{Hash: shown.Hash, Texts: shown.Texts()}
	if fault := tu.Registry().Now().MarksFault; fault != nil {
		files.MarksFault = fault.Error()
	}
	writeJSON(w, http.StatusOK, files)
}

// confirmDraft takes {"tool": n, "hash": "…"}, the call of show_kit whose card the learner confirms and the
// hash of the files it was made of, and is their one action in the chat that confirms a kit and builds it
// (DECISIONS.md, entry 45): the draft takes the place of the kit in their folder, kit.confirmed is
// written, which calls the model, and the build is started, neither waiting for the other nor undoing the
// confirmation if it fails. The answer is 201 with the entry; the state of the build is GET
// /api/environment/{kit}'s, Docker missing among them.
//
// A number that is no card is refused, 400; while the tutor answers, 409; and 409 with why: "replaced", a
// later card of the kit, "confirmed", "changed", the draft or what it replaces since the card,
// "unreadable" of either, and "none", no such draft. A refusal changes nothing. Sent again after a stop of
// gradus, or a journal that could not be written, it does what is left.
func confirmDraft(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, ide IDE, env Environment) {
	var body struct {
		Tool *int64 `json:"tool"`
		Hash string `json:"hash"`
	}
	const shape = `{"tool": n, "hash": "…"}`
	if !readJSON(w, r, &body, shape, errLongBody) {
		return
	}
	if body.Tool == nil || body.Hash == "" {
		writeError(w, http.StatusBadRequest, "the body is not "+shape)
		return
	}
	entry, kit, err := tu.ConfirmKit(r.PathValue("id"), *body.Tool, body.Hash)
	if kit.ID != "" {
		// The courses on the kit have another version of it, though its entry may not be written.
		ide.Wake()
	}
	if err != nil {
		refuseKit(w, err)
		return
	}
	// The page that asked may go before Docker answers: the kit is confirmed, and its build with it.
	waitForDocker(w)
	env.Build(context.WithoutCancel(r.Context()), kit)
	writeJSON(w, http.StatusCreated, entry)
}

// giveFailure takes {"kit": "…", "hash": "…", "stage": "build"}, or "example", the kit of the learner's own
// and the hash of its files, and is their one action that gives the tutor of the course the failure of the
// kit's build, or of its example, as gradus remembers it (DECISIONS.md, entry 45): kit.failed is written,
// which calls the model, and the answer is 201 with the entry. The page sends nothing of what failed.
//
// While the tutor answers it is refused, 409; and 409 with why: "unconfirmed", "unreadable" and "gone", a
// kit gradus may not use now, "changed", another version of it by now, "none", no such failure of the
// kit's own fault now, "lost", an example whose output went with an earlier gradus, "another", a kit this
// course's tutor does not write, and "given", a failure the tutor has. A refusal changes nothing.
func giveFailure(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, env Environment) {
	var body struct {
		Kit   string      `json:"kit"`
		Hash  string      `json:"hash"`
		Stage draft.Stage `json:"stage"`
	}
	const shape = `{"kit": "…", "hash": "…", "stage": "build"}`
	if !readJSON(w, r, &body, shape, errLongBody) {
		return
	}
	if body.Kit == "" || body.Hash == "" || body.Stage != draft.Build && body.Stage != draft.Example {
		writeError(w, http.StatusBadRequest, "the body is not "+shape+", stage being build or example")
		return
	}
	entry, err := tu.GiveFailure(r.PathValue("id"), body.Kit, body.Hash, body.Stage, func(kit kits.Kit, stage draft.Stage) (draft.Failed, error) {
		if stage == draft.Example {
			return exampleFailure(env.Example(kit))
		}
		state, failed := env.Failure(kit)
		if !failed {
			return draft.Failed{}, draft.ErrNoFailure
		}
		return buildFailure(state), nil
	})
	if err != nil {
		refuseKit(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

// buildFailure is a build that failed as the journal holds it, the name of its step as the Dockerfile
// gives it.
func buildFailure(state image.State) draft.Failed {
	data := draft.Failed{Code: state.ExitCode, At: state.StartedAt, Output: draft.Tail("", state.Output)}
	if state.Step != nil {
		data.Step = draft.StepNamed(state.Step.N, state.Step.Of, state.Step.Name)
	}
	return data
}

// exampleFailure is an example that did not pass as the journal holds it, what Docker said of a container
// that did not start before what the container wrote; or why there is none to give.
func exampleFailure(state *example.State) (draft.Failed, error) {
	if state == nil || state.At == nil {
		return draft.Failed{}, draft.ErrNoFailure
	}
	switch outcome := kits.CheckOutcome(state.State); outcome {
	case kits.ExampleFailed, kits.TimedOut, kits.NotStarted:
		if state.Output == nil {
			return draft.Failed{}, draft.ErrLostOutput
		}
		return draft.Failed{Outcome: outcome, Code: state.Code, At: *state.At, Output: draft.Tail(state.Error, state.Output)}, nil
	}
	return draft.Failed{}, draft.ErrNoFailure
}

// writeRefusal answers 409 with the error and the word the interface tells it by, why.
func writeRefusal(w http.ResponseWriter, message, why string) {
	writeJSON(w, http.StatusConflict, map[string]string{"error": message, "why": why})
}
