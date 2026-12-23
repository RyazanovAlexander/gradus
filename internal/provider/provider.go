// Package provider is gradus's own interface to the model (DECISIONS.md, entry 27): one Provider
// for each way to reach it — an engine, an agent CLI the learner signed in to themself, or an API
// adapter — and nothing of any one of them in what the rest of gradus sees.
//
// A call is given the whole context, put together by gradus: no provider keeps a session. It
// streams what the model says as events, and ends with nil or with an error whose kind says what
// the learner can do about it.
package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Provider reaches the model. Call is safe to run from several goroutines at once.
type Provider interface {
	// Name is the provider's name, as the journal records it: "claude-code".
	Name() string
	// Call asks the model for its turn on the request and gives emit, in order and on the calling
	// goroutine, what the model says while it says it. It returns once the call has ended: nil
	// for a turn the model finished, or one of the errors of this package, or ctx's own error
	// once ctx is done.
	Call(ctx context.Context, req Request, emit func(Event)) error
}

// Role is who said a turn of the conversation.
type Role string

// The roles of a turn: the learner's, the tutor's, and gradus's, whose turn is the result of a
// tool the tutor called, or a text of gradus's own on the state of the course, such as the route.
const (
	Learner Role = "learner"
	Tutor   Role = "tutor"
	Gradus  Role = "gradus"
)

// TimeLayout is the layout in which the model is given the time of a turn, and every other time
// gradus tells it of, such as that of a verdict (DECISIONS.md, entry 33).
const TimeLayout = "2006-01-02 15:04 -07:00"

// Turn is one turn of the conversation, with the time it was said: the model has no sense of time
// of its own (entry 29). A turn is a text; or, the tutor's, a call of a tool, Tool; or, gradus's,
// the result of one, Result, or a text of gradus's own. The id of a call of a tool in a turn is gradus's own, the same
// whichever provider made the call.
type Turn struct {
	By     Role
	At     time.Time
	Text   string
	Tool   *ToolUse
	Result *ToolResult
}

// Request is the context of a call: the system prompt, the conversation in order, now, which
// gives the model today's date, and the tools the model may call.
//
// Settled is how many turns at the head of Turns stay the same, byte for byte, in every call until
// another lesson opens: those before the current lesson (entry 33). A provider puts them where its
// cache holds them from one call to the next — an engine in its system prompt, Anthropic's
// messages under a mark of the cache — and the rest, then today's date, after them; 0 is none.
//
// Kept is how many turns at the head of Turns, the settled among them, are the conversation itself,
// which the next call gives again before its new turns; the turns after them are gradus's own on the
// course as it stands, the route and the drafts of a kit, other in each call. Anthropic's messages
// carry a mark of the cache on the end of the kept turns; the other providers pass Kept over. 0 says
// nothing of where the conversation ends.
//
// Server is what an engine adds to the command of gradus's MCP server for this call: what the
// server needs to build the same tools in its own process — the course's folder and the call
// (entry 32). An API's loop runs the tools in gradus, and passes it over.
type Request struct {
	System  string
	Turns   []Turn
	Settled int
	Kept    int
	Now     time.Time
	Tools   []Tool
	Server  []string
}

// Tool is a tool of gradus the model may call, described once by JSON Schema (entry 27): its name,
// what it is for, and the schema of its input. Run is its result for an input, given at once: the
// text the model is given, and whether the input was refused. It runs in ctx, the call's — within
// the call's time on an API, the request's of the engine in gradus's MCP server —, and what it
// started, a command among them, ends with it. The tools of a request serve its call alone and
// share its state (entry 32): Run may keep what a call of a tool did, so that a later call of the
// same call of the model is checked against it. It is safe to run from several goroutines.
type Tool struct {
	Name        string
	Description string
	Schema      json.RawMessage
	Run         func(ctx context.Context, input json.RawMessage) (text string, failed bool)
}

// Check says what a request lacks to be called with: a system prompt, a turn at least, and the
// time of the call.
func (r Request) Check() error {
	switch {
	case r.System == "":
		return errors.New("a call has a system prompt")
	case len(r.Turns) == 0:
		return errors.New("a call has a turn to answer")
	case r.Now.IsZero():
		return errors.New("a call has the time it is made")
	case r.Settled < 0:
		return errors.New("a call settles a count of its turns, not a negative one")
	case r.Settled >= len(r.Turns):
		return errors.New("a call settles fewer turns than it has: the last is what it answers")
	case r.Kept < 0:
		return errors.New("a call keeps a count of its turns, not a negative one")
	case r.Kept > len(r.Turns):
		return errors.New("a call keeps no more turns than it has")
	case r.Kept != 0 && r.Kept < r.Settled:
		return errors.New("a call keeps the turns it settles")
	}
	return nil
}

// Event is what a call gives while it runs: Started, Delta, Message, ToolUse, ToolResult, Quota or
// Usage.
type Event interface {
	event()
}

// Started is the call begun: the model that answers, and the version of the engine, if it is one.
type Started struct {
	Model   string
	Version string
}

// Delta is the next piece of the text the model is writing.
type Delta struct {
	Text string
}

// Message is a message of the model, whole, once it is written: what the journal keeps of the
// pieces Delta gave.
type Message struct {
	Text string
}

// ToolUse is a call of a tool the model made: an id the call gives it, the tool's name and the
// input, JSON. A call gives the message the model wrote before it first, and its ToolResult after
// it, under the same id.
type ToolUse struct {
	ID    string
	Name  string
	Input json.RawMessage
}

// Object is the input of a call of a tool as a conversation gives it back to the model: as it was,
// if it is a JSON object, and an empty one otherwise — the journal keeps what the model gave, a
// text that was no JSON among it, while every format takes an object alone. The result of such a
// call says what was wrong with it.
func Object(input json.RawMessage) json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(input, &fields) != nil || fields == nil {
		return json.RawMessage("{}")
	}
	return input
}

// ToolResult is the result of the call of a tool with the id: the text the model was given, and
// whether the input was refused.
type ToolResult struct {
	ID     string
	Text   string
	Failed bool
}

// Quota is how much of the learner's subscription is used, as the engine reports it: its status,
// such as "allowed", and its windows.
type Quota struct {
	Status  string
	Windows []Window
}

// Window is one window of a subscription, such as "five_hour": the share used, from 0 to 1, and
// when it resets.
type Window struct {
	Name     string
	Used     float64
	ResetsAt time.Time
}

// Usage is the tokens a part of the call took, as the provider reports them (DECISIONS.md, entry
// 42): Input, those of the context the model read that no cache held; CacheRead, those it read from
// the provider's cache; CacheWrite, those it put into the cache; and Output, those the model wrote,
// its thinking among them. A call may give several, one for each request of an API or each turn of
// an engine: they add up. A provider that reports none gives none.
type Usage struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheRead  int64 `json:"cache_read"`
	CacheWrite int64 `json:"cache_write"`
}

// Add is the two usages together.
func (u Usage) Add(v Usage) Usage {
	return Usage{Input: u.Input + v.Input, Output: u.Output + v.Output, CacheRead: u.CacheRead + v.CacheRead, CacheWrite: u.CacheWrite + v.CacheWrite}
}

// Counted is the tokens the learner is shown: the input, the cache written and the output; the
// cache read, an order larger on an engine that reads its own prompt from it, is shown apart
// (entry 42).
func (u Usage) Counted() int64 {
	return u.Input + u.CacheWrite + u.Output
}

func (Started) event()    {}
func (Delta) event()      {}
func (Message) event()    {}
func (ToolUse) event()    {}
func (ToolResult) event() {}
func (Quota) event()      {}
func (Usage) event()      {}

// The errors a call ends with, besides those below with details and ctx's own.
var (
	// ErrNotFound is a provider whose program is not on the learner's machine.
	ErrNotFound = errors.New("the provider's program is not installed")
	// ErrNotSignedIn is an engine the learner has not signed in to.
	ErrNotSignedIn = errors.New("the learner is not signed in to the provider")
	// ErrTimeout is a call that ran out of its time and was stopped.
	ErrTimeout = errors.New("the call ran out of its time")
	// ErrTurns is a call that ran out of its turns before the model finished.
	ErrTurns = errors.New("the call ran out of its turns")
	// ErrUnauthorized is an API that refused the call for its key: none was given, or the one
	// given is wrong or may not reach the model.
	ErrUnauthorized = errors.New("the provider refused the key")
	// ErrRateLimited is an API that refused the call for how often it is called, or for the
	// account's quota.
	ErrRateLimited = errors.New("the provider limits how often it is called")
	// ErrUnreachable is an API whose server could not be connected to: not started, or not at the
	// base URL.
	ErrUnreachable = errors.New("the provider's server could not be reached")
)

// LockError is a call stopped because the engine showed the model something that is not
// gradus's: a tool, an MCP server or a plugin (entry 27). The reason says which.
type LockError struct {
	Reason string
}

func (e *LockError) Error() string {
	return "the call was stopped: " + e.Reason
}

// TooOldError is an engine older than the version gradus accepts.
type TooOldError struct {
	Version string
	Least   string
}

func (e *TooOldError) Error() string {
	return fmt.Sprintf("the provider's program is version %s, older than %s", e.Version, e.Least)
}

// FailedError is a call that failed for another reason: Detail is what the provider said.
type FailedError struct {
	Detail string
}

func (e *FailedError) Error() string {
	return "the call failed: " + e.Detail
}
