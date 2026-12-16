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
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/schema"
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
			"time they have, the finish — what they will be able to do —, and the kit the course works in, by its " +
			"id. The learner confirms it, which comes as a " +
			"turn of theirs, or asks for a change in a message. A later draft replaces it: only the latest one can be " +
			"confirmed.",
		shown: "The draft is shown to the learner, who may confirm it or ask for a change in a later turn.",
	},
}

//go:embed schemas/*.json
var schemaFiles embed.FS

// schemas are the schemas of the tools by name, read once: a schema that cannot be read is a fault
// of gradus, found by its first test.
var schemas = func() map[string]*schema.Schema {
	read := map[string]*schema.Schema{}
	for _, t := range tools {
		raw := rawSchema(t.name)
		s, err := schema.Parse(raw)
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

// Tools are the tools of the model in the chat, each with its schema and its result. The draft of
// the goal takes the course's kit, required, one of the ids of the kits, kitIDs (DECISIONS.md,
// entry 41): its schema is that of schemas/ with the kit bound to those ids, given to the model
// and checked as it is. A draft of the journal is read by the schema of schemas/, whose kit is
// optional and of any id, so that a draft written before the kits, or with a kit this gradus no
// longer has, is read as it is.
func Tools(kitIDs []string) []provider.Tool {
	out := make([]provider.Tool, 0, len(tools))
	for _, t := range tools {
		raw, s := rawSchema(t.name), schemas[t.name]
		if t.name == Goal {
			raw, s = goalSchema(kitIDs)
		}
		out = append(out, provider.Tool{
			Name:        t.name,
			Description: t.description,
			Schema:      raw,
			Run:         run(t, s),
		})
	}
	return out
}

// requiredList is the list of the properties required in a schema compacted, ending with its bracket.
var requiredList = regexp.MustCompile(`"required":\[[^\]]*\]`)

// goalSchema is the schema of the draft of the goal whose kit is required and one of kitIDs, as it
// is given to the model and as a call's input is checked. With no id it cannot be read, which is a
// fault of gradus: the binary has a kit.
func goalSchema(kitIDs []string) (json.RawMessage, *schema.Schema) {
	if len(kitIDs) == 0 {
		panic(fmt.Sprintf("the schema of %s: there is no kit to name", Goal))
	}
	ids, err := json.Marshal(kitIDs)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", Goal, err))
	}
	// The file is edited where it stands, so that the model is given its properties in its order: the
	// kit gains its enum, and the list of those required, the one of the file, the kit.
	raw := rawSchema(Goal)
	kit, required := []byte(`"kit":{`), requiredList.FindAllIndex(raw, -1)
	if bytes.Count(raw, kit) != 1 || len(required) != 1 {
		panic(fmt.Sprintf("the schema of %s has not one kit and one list of what is required", Goal))
	}
	end := required[0][1] - 1
	bound := slices.Concat(raw[:end], []byte(`,"kit"`), raw[end:])
	bound = bytes.Replace(bound, kit, slices.Concat(kit, []byte(`"enum":`), ids, []byte(`,`)), 1)
	s, err := schema.Parse(bound)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s with the kits %v: %v", Goal, kitIDs, err))
	}
	return bound, s
}

// run is the result of a call of the tool: that the widget is shown, or why its input, checked
// against s, was refused, in which case nothing is shown.
func run(t tool, s *schema.Schema) func(context.Context, json.RawMessage) (string, bool) {
	return func(_ context.Context, input json.RawMessage) (string, bool) {
		if err := s.Check(input); err != nil {
			return "Nothing is shown: " + err.Error() + ".", true
		}
		return t.shown, false
	}
}

// CheckInput says how the input of a call of the tool does not meet its schema of schemas/, by
// which the journal is read; a tool that is not one of these is refused too.
func CheckInput(name string, input json.RawMessage) error {
	s, ok := schemas[name]
	if !ok {
		return fmt.Errorf("there is no tool %q", name)
	}
	return s.Check(input)
}
