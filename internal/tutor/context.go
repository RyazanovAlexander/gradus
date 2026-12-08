package tutor

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// notShown is the result of a call of a tool that has none in the journal, as a crash of gradus
// between the two entries leaves it: every format pairs a call of a tool with its result.
const notShown = "gradus has no result of this call: nothing was shown."

// request is the context of a call, put together from the course's journal (entry 29): the
// system prompt, the conversation whole and in order with the time of each turn, now, and the
// tools. The request, the messages of the learner, the answers to the widgets and the goal
// confirmed are the learner's turns; the messages of the model and its calls of tools the tutor's;
// the result of a call of a tool gradus's, under gradus's id of the call; the starts and ends of
// calls are no turn. An entry of a type gradus does not know fails the call, as a line it cannot
// read fails the journal: the model would be given a conversation with a hole in it.
//
// Every format gives the result of a call of a tool before anything else the model says or is
// told, so each call is followed at once by its result, wherever the journal has it, or by one
// that says nothing was shown if it has none.
func request(entries []journal.Entry, system string, now time.Time) (provider.Request, error) {
	req := provider.Request{System: system, Now: now, Tools: widget.Tools()}
	widgets, err := widget.Read(entries)
	if err != nil {
		return provider.Request{}, err
	}
	results := map[int64]provider.Turn{}
	for _, entry := range entries {
		if entry.Type != widget.TypeResult {
			continue
		}
		var data widget.Result
		if err := decode(entry, &data); err != nil {
			return provider.Request{}, err
		}
		results[data.Tool] = provider.Turn{By: provider.Gradus, At: entry.At, Result: &provider.ToolResult{ID: widget.ID(data.Tool), Text: data.Text, Failed: data.Failed}}
	}
	for _, entry := range entries {
		turn := provider.Turn{At: entry.At}
		switch entry.Type {
		case course.TypeCreated:
			var data course.Created
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Learner, data.Request
		case course.TypeMessage:
			var data course.Message
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Learner, data.Text
		case TypeCallMessage:
			var data CallMessage
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Tutor, data.Text
		case widget.TypeTool:
			call, _ := widgets.Call(entry.Seq)
			id := widget.ID(entry.Seq)
			turn.By, turn.Tool = provider.Tutor, &provider.ToolUse{ID: id, Name: call.Name, Input: object(call.Input)}
			result, ok := results[entry.Seq]
			if !ok {
				result = provider.Turn{By: provider.Gradus, At: entry.At, Result: &provider.ToolResult{ID: id, Text: notShown, Failed: true}}
			}
			req.Turns = append(req.Turns, turn, result)
			continue
		case widget.TypeResult, TypeCallStarted, TypeCallEnded:
			// A result follows its call; the starts and ends of calls are no turn.
			continue
		case widget.TypeAnswered:
			var data widget.Answered
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			call, ok := widgets.Call(data.Tool)
			if !ok {
				return provider.Request{}, fmt.Errorf("the journal's entry %d answers %d, which is no call of a tool", entry.Seq, data.Tool)
			}
			turn.By, turn.Text = provider.Learner, widget.Say(data.Tool, call.Name, call.Input, data.Answer)
		case widget.TypeConfirmed:
			var data widget.Confirmed
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Learner, widget.SayConfirmed(data.Tool)
		default:
			return provider.Request{}, fmt.Errorf("the journal's entry %d is of the type %q, which gradus does not know", entry.Seq, entry.Type)
		}
		req.Turns = append(req.Turns, turn)
	}
	return req, nil
}

// object is the input of a call of a tool as the conversation gives it back to the model: as it
// was, if it is a JSON object, and an empty one otherwise — the journal keeps what the model gave,
// a text that was no JSON among it, while every format takes an object alone. The result of such
// a call says what was wrong with it.
func object(input json.RawMessage) json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(input, &fields) != nil || fields == nil {
		return json.RawMessage("{}")
	}
	return input
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}
