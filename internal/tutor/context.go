package tutor

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// request is the context of a call, put together from the course's journal (entry 29): the
// system prompt, the conversation whole and in order with the time of each turn, and now. The
// request and the messages of the learner are the learner's turns, the messages of the model the
// tutor's; the starts and ends of calls are no turn. An entry of a type gradus does not know fails
// the call, as a line it cannot read fails the journal: the model would be given a conversation
// with a hole in it.
func request(entries []journal.Entry, system string, now time.Time) (provider.Request, error) {
	req := provider.Request{System: system, Now: now}
	for _, entry := range entries {
		var (
			by   provider.Role
			text string
		)
		switch entry.Type {
		case course.TypeCreated:
			var data course.Created
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			by, text = provider.Learner, data.Request
		case course.TypeMessage:
			var data course.Message
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			by, text = provider.Learner, data.Text
		case TypeCallMessage:
			var data CallMessage
			if err := decode(entry, &data); err != nil {
				return provider.Request{}, err
			}
			by, text = provider.Tutor, data.Text
		case TypeCallStarted, TypeCallEnded:
			continue
		default:
			return provider.Request{}, fmt.Errorf("the journal's entry %d is of the type %q, which gradus does not know", entry.Seq, entry.Type)
		}
		req.Turns = append(req.Turns, provider.Turn{By: by, At: entry.At, Text: text})
	}
	return req, nil
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}
