// Package widget is the tools of the model in a course's chat (DECISIONS.md, entry 29): the
// primitives gradus draws and the model fills in — a scale, a choice, a free text and ready
// replies — and the draft of the course's goal. Each is described once by JSON Schema, in
// schemas/, which is given to the model and is what its input is checked against. A call of a tool
// returns at once that the widget is shown; the learner's answer comes with a later call.
//
// The package also holds the entries of the journal these make — the call of a tool, its result,
// an answer to a widget and the goal confirmed — and what is read from them: which widget may be
// answered, which draft confirmed, and the course's name.
//
// What a widget asks, and when, is the model's: nothing here says what to ask.
package widget

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// The names of the tools.
const (
	// Scale is topics, each with a choice of one of the same steps.
	Scale = "ask_scale"
	// Choice is a choice of one option, or of several.
	Choice = "ask_choice"
	// Text is a free text.
	Text = "ask_text"
	// Replies are ready replies over the learner's field; one clicked is the learner's message.
	Replies = "offer_replies"
	// Goal is a draft of the course's goal, which the learner confirms.
	Goal = "draft_goal"
)

// tool is a tool as this package describes it.
type tool struct {
	name        string
	description string
	shown       string
}

// tools are the tools in the order they are given to the model: what each is for, and what its
// call returns once its input is taken. The descriptions say what the learner sees and does, and
// nothing of what to ask.
var tools = []tool{
	{
		name: Scale,
		description: "Show the learner a scale: a card with a title and, for each topic, a choice of one of the steps, " +
			"which are the same for every topic and go in order from the first to the last. The learner's answer, " +
			"the step chosen for each topic, comes as a turn of theirs once they send the card; they may send it again " +
			"later, with other steps.",
		shown: "The scale is shown to the learner. Their answer comes as a later turn of theirs.",
	},
	{
		name: Choice,
		description: "Show the learner a choice: a card with a title and the options. With multiple true the learner " +
			"may choose several options, otherwise one. Their answer comes as a turn of theirs once they send the card; " +
			"they may send it again later.",
		shown: "The choice is shown to the learner. Their answer comes as a later turn of theirs.",
	},
	{
		name: Text,
		description: "Show the learner a card with a title and a field for a free text. Their answer comes as a turn " +
			"of theirs once they send it; they may send it again later.",
		shown: "The field is shown to the learner. Their answer comes as a later turn of theirs.",
	},
	{
		name: Replies,
		description: "Offer the learner ready replies to this turn, shown over their field until they write again. " +
			"A reply they click is sent as their message, its text as it is.",
		shown: "The replies are shown over the learner's field.",
	},
	{
		name: Goal,
		description: "Show the learner a draft of the course's goal: the subject, why they learn it, the term and the " +
			"time they have, and the finish — what they will be able to do. The learner confirms it, which comes as a " +
			"turn of theirs, or asks for a change in a message. A later draft replaces it: only the latest one can be " +
			"confirmed.",
		shown: "The draft is shown to the learner, who may confirm it or ask for a change in a later turn.",
	},
}

//go:embed schemas/*.json
var schemaFiles embed.FS

// schemas are the schemas of the tools by name, read once: a schema that cannot be read is a fault
// of gradus, found by its first test.
var schemas = func() map[string]*schema {
	read := map[string]*schema{}
	for _, t := range tools {
		raw := rawSchema(t.name)
		s, err := parseSchema(raw)
		if err != nil {
			panic(fmt.Sprintf("the schema of %s: %v", t.name, err))
		}
		read[t.name] = s
	}
	return read
}()

func rawSchema(name string) json.RawMessage {
	raw, err := schemaFiles.ReadFile("schemas/" + name + ".json")
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", name, err))
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", name, err))
	}
	return compact.Bytes()
}

// Tools are the tools of the model in the chat, each with its schema and its result.
func Tools() []provider.Tool {
	out := make([]provider.Tool, 0, len(tools))
	for _, t := range tools {
		out = append(out, provider.Tool{
			Name:        t.name,
			Description: t.description,
			Schema:      rawSchema(t.name),
			Run:         run(t),
		})
	}
	return out
}

// run is the result of a call of the tool: that the widget is shown, or why its input was
// refused, in which case nothing is shown.
func run(t tool) func(json.RawMessage) (string, bool) {
	return func(input json.RawMessage) (string, bool) {
		if err := CheckInput(t.name, input); err != nil {
			return "Nothing is shown: " + err.Error() + ".", true
		}
		return t.shown, false
	}
}

// CheckInput says how the input of a call of the tool does not meet its schema; a tool that is
// not one of these is refused too.
func CheckInput(name string, input json.RawMessage) error {
	s, ok := schemas[name]
	if !ok {
		return fmt.Errorf("there is no tool %q", name)
	}
	value, err := decodeOne(input)
	if err != nil {
		return fmt.Errorf("the input is not JSON: %w", err)
	}
	return s.check(value, "")
}

// decodeOne reads one JSON value and nothing after it.
func decodeOne(raw json.RawMessage) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("more follows the value")
	}
	return value, nil
}
