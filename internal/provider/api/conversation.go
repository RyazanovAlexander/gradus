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

// Message is a message of the conversation as an API takes it.
type Message struct {
	Role Role
	Text string
}

// timeLayout is the time of a learner's turn, as the line that opens it gives it.
const timeLayout = "2006-01-02 15:04 -07:00"

// System is the system prompt of a call: the request's, then today's date and how the time of
// each turn of the learner is given, since an API keeps no clock of the learner's (entry 29).
func System(req provider.Request) string {
	return req.System + "\n\nToday is " + req.Now.Format("Monday, 2006-01-02") +
		". Each message of the learner opens with a line of the time it was written."
}

// Conversation is the turns of the request as the messages of an API, oldest first. A learner's
// turn opens with a line of its time; a tutor's is its text alone, so that the model does not
// take to writing the time into its own. Turns of one role in a row — a learner who wrote again
// after a call that failed — are one message, each part with its time, apart by an empty line:
// Anthropic's format and the chat templates of some local models take only roles that alternate.
// Until the adapters give the model tools, a call of a tool and its result are no message.
func Conversation(turns []provider.Turn) []Message {
	var messages []Message
	for _, turn := range turns {
		if turn.Tool != nil || turn.Result != nil {
			continue
		}
		role, text := Assistant, turn.Text
		if turn.By == provider.Learner {
			role, text = User, turn.At.Format(timeLayout)+"\n"+turn.Text
		}
		if n := len(messages); n > 0 && messages[n-1].Role == role {
			messages[n-1].Text += "\n\n" + text
			continue
		}
		messages = append(messages, Message{Role: role, Text: text})
	}
	return messages
}
