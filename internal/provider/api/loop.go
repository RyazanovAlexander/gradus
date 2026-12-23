package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// MaxTurns is how many requests a call makes at most: as many as an engine's turns (entry 27).
const MaxTurns = 12

// Call is a call of a tool in a turn of the model: the id the API gave it, the tool's name, and the
// input as the model wrote it.
type Call struct {
	ID    string
	Name  string
	Input json.RawMessage
}

// Answer is a turn of the model, its stream read to the end: the text, the calls of tools, and why
// the model stopped if not at the end of its turn or for its calls — a FailedError, its limit of
// length among them.
type Answer struct {
	Text  string
	Calls []Call
	Stop  error
}

// Format is a call of a format under way: the conversation so far, in the format's own messages.
type Format interface {
	// Turn sends the conversation and reads the model's turn, giving emit Started and the pieces
	// of the text as they come. An error is a turn whose stream was not read to its end: a
	// refusal, a failed connection, a stream cut off.
	Turn(ctx context.Context, emit func(provider.Event)) (Answer, error)
	// Answered adds to the conversation the model's last turn, as the API gave it, and the
	// results of its calls, in order.
	Answered(results []provider.ToolResult)
}

// Loop is the loop of a call of an API, gradus's own (entries 15, 27): a turn of the model, the
// calls of tools it made run, their results sent with the next turn, until a turn calls no tool.
//
// Each turn's text is given whole, as Message — a text of spaces alone is none, which Anthropic's
// format does not take back —, then each of its calls in order, as ToolUse, its tool run, and as
// ToolResult: a call is never left without its result. A tool the request does not have gives a
// result that refuses it. The calls of a turn the model stopped other than at its
// end — cut off at its limit of length, an input among them — are not run, and the call ends with
// why it stopped. A turn with no text after a turn of calls is an answer; a call with no text and no
// call at all is not. The turn MaxTurns that still calls tools runs them and ends the call with
// provider.ErrTurns. Started is given once.
func Loop(ctx context.Context, req provider.Request, f Format, emit func(provider.Event)) error {
	started := false
	once := func(e provider.Event) {
		if _, ok := e.(provider.Started); ok {
			if started {
				return
			}
			started = true
		}
		emit(e)
	}
	said := false
	for turn := 1; ; turn++ {
		answer, err := f.Turn(ctx, once)
		if err != nil {
			return err
		}
		if strings.TrimSpace(answer.Text) != "" {
			said = true
			emit(provider.Message{Text: answer.Text})
		}
		if answer.Stop != nil {
			return answer.Stop
		}
		if len(answer.Calls) == 0 {
			if !said {
				return &provider.FailedError{Detail: "the model answered with no text"}
			}
			return nil
		}
		said = true
		results := make([]provider.ToolResult, 0, len(answer.Calls))
		for _, call := range answer.Calls {
			emit(provider.ToolUse{ID: call.ID, Name: call.Name, Input: call.Input})
			result := run(ctx, req.Tools, call)
			emit(result)
			results = append(results, result)
		}
		if turn == MaxTurns {
			return provider.ErrTurns
		}
		f.Answered(results)
	}
}

// run is the result of the call: its tool's, or a refusal if the request has no tool of its name.
func run(ctx context.Context, tools []provider.Tool, call Call) provider.ToolResult {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		if tool.Name == call.Name {
			text, failed := tool.Run(ctx, call.Input)
			return provider.ToolResult{ID: call.ID, Text: text, Failed: failed}
		}
		names = append(names, tool.Name)
	}
	text := fmt.Sprintf("Nothing is shown: there is no tool %q.", call.Name)
	if len(names) > 0 {
		text = fmt.Sprintf("Nothing is shown: there is no tool %q; the tools are %s.", call.Name, strings.Join(names, ", "))
	}
	return provider.ToolResult{ID: call.ID, Text: text, Failed: true}
}

// IDs are the ids of the calls of tools a call's conversation holds, so that no two calls in it
// share one.
type IDs map[string]bool

// Taken are the ids of the calls of the messages: those of the history, gradus's own.
func Taken(messages []Message) IDs {
	ids := IDs{}
	for _, m := range messages {
		for _, call := range m.Calls {
			ids[call.ID] = true
		}
	}
	return ids
}

// Give gives each call of the turn numbered turn an id no other call of the conversation has, and
// takes it: the id the API gave it, unless it gave none or one a call already has — a local
// runtime may do either, numbering the calls of each turn from the start —, which is replaced by
// gradus_<turn>_<n>, n the call's place in the turn from 1, or the next number no call has.
func (ids IDs) Give(calls []Call, turn int) {
	given := map[string]bool{}
	for _, call := range calls {
		given[call.ID] = true
	}
	for i := range calls {
		if id := calls[i].ID; id != "" && !ids[id] {
			ids[id] = true
			continue
		}
		id := ""
		for n := i + 1; id == "" || ids[id] || given[id]; n++ {
			id = fmt.Sprintf("gradus_%d_%d", turn, n)
		}
		ids[id] = true
		calls[i].ID = id
	}
}
