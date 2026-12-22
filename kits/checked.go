package kits

import (
	"fmt"
	"strconv"
	"time"
)

// CheckOutcome is how the example of a kit of the learner's own ended (DECISIONS.md, entry 45).
type CheckOutcome string

const (
	// Passed: the command of the example exited with 0; or, of a kit of no command, the container ran.
	Passed CheckOutcome = "passed"
	// ExampleFailed: the command exited with another code, or its program could not be run.
	ExampleFailed CheckOutcome = "failed"
	// TimedOut: the command was stopped at the kit's limit.
	TimedOut CheckOutcome = "timeout"
	// NotStarted: the container of the kit did not start, or did not last.
	NotStarted CheckOutcome = "no-start"
)

// Checked is how the example of a kit of the learner's own ended when gradus ran it: with which code, if
// the command, or the start of the container, exited with one, and when.
type Checked struct {
	Outcome CheckOutcome `json:"outcome"`
	Code    *int         `json:"code,omitempty"`
	At      time.Time    `json:"at"`
}

// valid says whether what a mark holds is one gradus writes, none among them.
func (c *Checked) valid() bool {
	if c == nil {
		return true
	}
	switch c.Outcome {
	case Passed, ExampleFailed, TimedOut, NotStarted:
		return !c.At.IsZero()
	}
	return false
}

// Say is what the tutor is told of an example that did not pass, as a fact: how it ended, not what it
// wrote, which the learner gives; "" for one that passed or has not run.
func (c *Checked) Say() string {
	if c == nil {
		return ""
	}
	how, so := c.How(), "The mistake may be in the kit or in the example alone, and courses on the kit go on."
	switch c.Outcome {
	case ExampleFailed, TimedOut:
	case NotStarted:
		so = "Until it does, a lesson on the kit has no IDE and no command runs."
	default:
		return ""
	}
	return fmt.Sprintf("gradus ran the kit's example on the learner's machine, and it did not pass: %s. %s", how, so)
}

// How is how an example that did not pass ended, as a clause: the same words for the tutor wherever it is
// told of it.
func (c *Checked) How() string {
	how := "it ended as " + strconv.Quote(string(c.Outcome))
	switch c.Outcome {
	case ExampleFailed:
		how = "its command failed"
	case TimedOut:
		how = "its command was stopped at the kit's limit of time"
	case NotStarted:
		how = "the kit's container did not start or did not last"
	}
	if c.Code != nil {
		how += ", exit code " + strconv.Itoa(*c.Code)
	}
	return how
}

// Checked writes how the example of the kit ended into the mark of its confirmation. Of a version that is
// no more the one the learner confirmed last it is ErrAnotherHash, and nothing is written; nor is
// anything where the marks could not be read, since only a confirmation writes them anew.
func (r *Registry) Checked(kit Kit, how Checked) error {
	name, ok := ownName(kit.ID)
	if r.folder == "" || !ok {
		return ErrNoOwn
	}
	_, release := r.hold(name)
	defer release()
	m, err := loadMarks(r.marksPath())
	if err != nil {
		return err
	}
	was, found := m.Kits[kit.ID]
	if !found || was.Hash != kit.Confirmed {
		return ErrAnotherHash
	}
	was.Example = &how
	m.set(kit.ID, &was)
	return r.write(m)
}
