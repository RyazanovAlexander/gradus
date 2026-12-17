package api

import (
	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// Role is who said a message, as both formats name it.
type Role string

// The roles of a message.
const (
	User      Role = "user"
	Assistant Role = "assistant"
)

// Message is a message of the conversation as an API takes it, before a format writes it: the
// model's — its text, then its calls of tools —, or the learner's — the results of the model's
// calls before it, then the learner's text, either of which may be missing.
type Message struct {
	Role    Role
	Text    string
	Calls   []Call
	Results []provider.ToolResult
}

// gradusLine opens a text of gradus's own, in the user's message, before the line of its time: it
// is not the learner's.
const gradusLine = "[gradus]"

// System is the system prompt of a call: the request's, then how the time of each turn of the
// learner is given, since an API keeps no clock of the learner's (entry 29), and how a text of
// gradus's own is told from the learner's. Today's date is not in it but last in the conversation,
// Dated's, so that the system prompt is the same from one day to the next.
func System(req provider.Request) string {
	return req.System + "\n\nEach message of the learner opens with a line of the time it was written. A text that opens with a line " +
		gradusLine + " is not the learner's but gradus's, the program that runs you: what it says of the course as it stands."
}

// Conversation is the turns of the request as the messages of an API, oldest first. A learner's
// turn opens with a line of its time; a tutor's is its text alone, so that the model does not
// take to writing the time into its own. Turns of one role in a row — a learner who wrote again
// after a call that failed — are one message, each part with its time, apart by an empty line:
// Anthropic's format and the chat templates of some local models take only roles that alternate.
//
// A call of a tool is the tutor's, in the message of the text the tutor wrote before it, under
// gradus's id of the call; its result, gradus's turn, is the user's, and so in the message of the
// learner's turn after it. The request gives each result right after its call, as every format
// wants, so a message of the model never gets text after its calls, nor one of the user results
// after its text. A text of gradus's own, such as the route after the conversation, is the user's
// too, opened by a line that says it is gradus's, then the line of its time.
func Conversation(turns []provider.Turn) []Message {
	var messages []Message
	for _, turn := range turns {
		m := messageOf(turn)
		n := len(messages)
		if n == 0 || messages[n-1].Role != m.Role {
			messages = append(messages, m)
			continue
		}
		last := &messages[n-1]
		switch {
		case m.Text == "":
		case last.Text == "":
			last.Text = m.Text
		default:
			last.Text += "\n\n" + m.Text
		}
		last.Calls = append(last.Calls, m.Calls...)
		last.Results = append(last.Results, m.Results...)
	}
	return messages
}

// messageOf is a turn as a message of its own, before turns of one role in a row are joined.
func messageOf(turn provider.Turn) Message {
	switch {
	case turn.Tool != nil:
		return Message{Role: Assistant, Calls: []Call{{ID: turn.Tool.ID, Name: turn.Tool.Name, Input: provider.Object(turn.Tool.Input)}}}
	case turn.Result != nil:
		return Message{Role: User, Results: []provider.ToolResult{*turn.Result}}
	case turn.By == provider.Learner:
		return Message{Role: User, Text: turn.At.Format(provider.TimeLayout) + "\n" + turn.Text}
	case turn.By == provider.Gradus:
		return Message{Role: User, Text: gradusLine + "\n" + turn.At.Format(provider.TimeLayout) + "\n" + turn.Text}
	}
	return Message{Role: Assistant, Text: turn.Text}
}

// Dated is the turns of the request, then today's date as a text of gradus's own, at the request's
// time: last, so that all before it is the same from one call to the next, and a new day changes
// nothing a provider's cache holds.
func Dated(req provider.Request) []provider.Turn {
	date := provider.Turn{By: provider.Gradus, At: req.Now, Text: "Today is " + req.Now.Format("Monday, 2006-01-02") + "."}
	return append(append(make([]provider.Turn, 0, len(req.Turns)+1), req.Turns...), date)
}

// Settled is how many of the messages Conversation makes of the turns are made of their first n
// alone, and so stay the same while those turns do: the messages of those turns, but the last of
// them when the turn after the n is of its role, and joins it.
func Settled(turns []provider.Turn, n int) int {
	if n <= 0 {
		return 0
	}
	k := len(Conversation(turns[:n]))
	if n < len(turns) && messageOf(turns[n]).Role == messageOf(turns[n-1]).Role {
		k--
	}
	return k
}
