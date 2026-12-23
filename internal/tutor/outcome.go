package tutor

import (
	"context"
	"errors"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/api"
)

// Outcome is how a call ended, as the journal records it: a word for each kind of end, which the
// interface tells the learner what to do about.
type Outcome string

// The outcomes of a call.
const (
	// OutcomeAnswered is a call whose model finished its turn.
	OutcomeAnswered Outcome = "answered"
	// OutcomeNotFound is a provider whose program is not on the learner's machine.
	OutcomeNotFound Outcome = "not-found"
	// OutcomeNotSignedIn is an engine the learner has not signed in to.
	OutcomeNotSignedIn Outcome = "not-signed-in"
	// OutcomeTooOld is an engine older than the version gradus accepts.
	OutcomeTooOld Outcome = "too-old"
	// OutcomeLocked is a call stopped because the engine showed the model something that is not
	// gradus's (entry 27).
	OutcomeLocked Outcome = "locked"
	// OutcomeTurns is a call that ran out of its turns.
	OutcomeTurns Outcome = "turns"
	// OutcomeTimeout is a call that ran out of its time.
	OutcomeTimeout Outcome = "timeout"
	// OutcomeUnauthorized is an API that refused the key: none was given, or the one given is
	// wrong.
	OutcomeUnauthorized Outcome = "unauthorized"
	// OutcomeRateLimited is an API that refused the call for how often it is called, or for the
	// account's quota.
	OutcomeRateLimited Outcome = "rate-limited"
	// OutcomeUnreachable is an API whose server could not be connected to.
	OutcomeUnreachable Outcome = "unreachable"
	// OutcomeStopped is a call cut off because gradus stopped.
	OutcomeStopped Outcome = "stopped"
	// OutcomeInterrupted is a call cut off by a deletion of its course that failed: the course stays
	// (entry 37).
	OutcomeInterrupted Outcome = "interrupted"
	// OutcomeFailed is a call that failed for another reason.
	OutcomeFailed Outcome = "failed"
)

// outcomeOf is the outcome of a call that ended with err, in the tutor's context ctx.
func outcomeOf(ctx context.Context, err error) Outcome {
	var (
		locked *provider.LockError
		old    *provider.TooOldError
	)
	switch {
	case err == nil:
		return OutcomeAnswered
	case ctx.Err() != nil:
		// Once gradus stops, whatever the provider ended with is the stop's doing.
		return OutcomeStopped
	case errors.Is(err, provider.ErrNotFound):
		return OutcomeNotFound
	case errors.Is(err, provider.ErrNotSignedIn):
		return OutcomeNotSignedIn
	case errors.As(err, &old):
		return OutcomeTooOld
	case errors.As(err, &locked):
		return OutcomeLocked
	case errors.Is(err, provider.ErrTurns):
		return OutcomeTurns
	case errors.Is(err, provider.ErrTimeout):
		return OutcomeTimeout
	case errors.Is(err, provider.ErrUnauthorized):
		return OutcomeUnauthorized
	case errors.Is(err, provider.ErrRateLimited):
		return OutcomeRateLimited
	case errors.Is(err, provider.ErrUnreachable):
		return OutcomeUnreachable
	}
	return OutcomeFailed
}

// advice is what the learner can do about the outcome, as gradus says it on its log; drafted says that the
// call wrote a draft of a kit. A call cut short is not for the length of what the learner wrote: what it did
// is in the course, and the next one goes on from it. The interface says it to the learner in their own words.
func (o Outcome) advice(drafted bool) string {
	switch o {
	case OutcomeNotFound:
		return "install the provider's program, sign in to it, and write to the tutor again"
	case OutcomeNotSignedIn:
		return "start the provider's program, sign in to it by its own way, and write to the tutor again"
	case OutcomeTooOld:
		return "update the provider's program and write to the tutor again"
	case OutcomeLocked:
		return "the provider's program showed the model more than gradus's tools: look at its plugins and the settings of the machine, or update gradus"
	case OutcomeTurns, OutcomeTimeout:
		if drafted {
			return "the draft of the kit stays: write to the tutor to go on, and it goes on from the draft"
		}
		return "what the call did is in the course: write to the tutor to go on, and it goes on from there"
	case OutcomeUnauthorized:
		return "give gradus the provider's key in " + api.KeyEnv + ", or check the one given, and start gradus again"
	case OutcomeRateLimited:
		return "the provider limits how often it is called: wait a while, or look at the account's quota, and write to the tutor again"
	case OutcomeUnreachable:
		return "start the provider's server, or check -base-url, and write to the tutor again"
	case OutcomeStopped:
		return "start gradus and write to the tutor again"
	case OutcomeInterrupted:
		return "the course stays: delete it again, or write to the tutor again"
	}
	return "write to the tutor again; if it fails again, the detail above says why"
}
