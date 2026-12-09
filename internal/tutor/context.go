package tutor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/teacher"
)

// notShown is the result of a call of a tool that has none in the journal, as a crash of gradus
// between the two entries leaves it: every format pairs a call of a tool with its result.
const notShown = "gradus has no result of this call: nothing was shown."

// request is the context of a call, put together from the course's journal (entries 29 and 32):
// the system prompt, the conversation whole and in order with the time of each turn, now, and the
// tools of the call, on the course in the folder. The request, the messages of the learner, the
// answers to the widgets, the goal confirmed, a lesson asked for, a solution handed in with the
// snapshot of its folder and a lesson skipped are the learner's turns; the messages of the model
// and its calls of tools the tutor's; the result of a call of a tool gradus's, under gradus's id
// of the call; the starts and ends of calls are no turn. An entry of a type gradus does not know
// fails the call, as a line it cannot read fails the journal: the model would be given a
// conversation with a hole in it.
//
// Once the goal is confirmed, the system prompt adds the teacher's part for the route and the
// lesson and the subject's part, and the conversation ends with a turn of gradus's: the route as it stands, with the last
// verdict on each node and the node of the open lesson marked, and the open lesson.
//
// Every format gives the result of a call of a tool before anything else the model says or is
// told, so each call is followed at once by its result, wherever the journal has it, or by one
// that says nothing was shown if it has none.
func request(ctx context.Context, folder string, ex toolset.Execution, entries []journal.Entry, system string, now time.Time) (provider.Request, error) {
	set, err := toolset.For(ctx, folder, ex, entries)
	if err != nil {
		return provider.Request{}, err
	}
	req := provider.Request{System: system, Now: now, Tools: set.Tools}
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
			turn.By, turn.Tool = provider.Tutor, &provider.ToolUse{ID: id, Name: call.Name, Input: provider.Object(call.Input)}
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
		case lesson.TypeAsked:
			turn.By, turn.Text = provider.Learner, lesson.SayAsked()
		case lesson.TypeChecked:
			var data lesson.Checked
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Learner, lesson.SayChecked(data)
		case lesson.TypeSkipped:
			var data lesson.Skipped
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			turn.By, turn.Text = provider.Learner, lesson.SaySkipped(data)
		default:
			return provider.Request{}, fmt.Errorf("the journal's entry %d is of the type %q, which gradus does not know", entry.Seq, entry.Type)
		}
		req.Turns = append(req.Turns, turn)
	}
	// The route and the open lesson are said as the journal leaves them, before the call's tools
	// change them.
	if set.Route != nil {
		open, _ := set.Lessons.Open()
		req.System += "\n\n" + teacher.Route + "\n\n" + teacher.Go
		req.Turns = append(req.Turns, provider.Turn{By: provider.Gradus, At: now, Text: set.Route.Say(open.Node, set.Lessons.Verdicts()) + "\n\n" + set.Lessons.Say()})
	}
	return req, nil
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}
