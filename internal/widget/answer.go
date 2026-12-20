package widget

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// MaxText is the longest free text, in bytes, a learner answers with: as long as a message of the
// chat may be.
const MaxText = 16 << 10

// The inputs of the widgets that are answered, as their schemas shape them.
type (
	scaleInput struct {
		Title  string   `json:"title"`
		Steps  []string `json:"steps"`
		Topics []string `json:"topics"`
	}
	choiceInput struct {
		Title    string   `json:"title"`
		Options  []string `json:"options"`
		Multiple bool     `json:"multiple"`
	}
	textInput struct {
		Title string `json:"title"`
	}
)

// The answers to the widgets: for a scale, the number of the step chosen for each topic, from 0,
// in the order of the topics; for a choice, the numbers of the options chosen, from 0, one unless
// the choice is multiple; for a free text, the text.
type (
	scaleAnswer struct {
		Steps *[]int `json:"steps"`
	}
	choiceAnswer struct {
		Chosen *[]int `json:"chosen"`
	}
	textAnswer struct {
		Text *string `json:"text"`
	}
)

// CheckAnswer checks an answer to a widget, the call of the tool name with input, and returns it
// as it is kept: a free text trimmed of spaces. An answer that does not fit is ErrBadAnswer, with
// what does not fit; a widget whose input does not meet its schema is ErrNoWidget, since nothing
// of it is shown.
func CheckAnswer(name string, input, answer json.RawMessage) (json.RawMessage, error) {
	kept, _, err := read(name, input, answer)
	return kept, err
}

// Say is an answer to the widget whose call of a tool is numbered tool, in the words of the
// widget, as the learner's turn gives it to the model: a line that names the widget, then the
// answer. An answer the journal keeps that no longer fits its widget — read by a later gradus,
// whose schemas changed — is given as it is kept, after the same line: the course goes on.
func Say(tool int64, name string, input, answer json.RawMessage) string {
	_, said, err := read(name, input, answer)
	if err != nil {
		return fmt.Sprintf("Answer to the widget %s, %s:\n%s", ID(tool), name, answer)
	}
	return said(tool)
}

// SayConfirmed is the goal of the draft numbered tool confirmed, as the learner's turn gives it to
// the model; with the draft's input, when its call is not given beside it (entry 43), that input too.
func SayConfirmed(tool int64, draft json.RawMessage) string {
	said := "Confirmed the draft of the goal " + ID(tool) + "."
	if len(draft) > 0 {
		said += " The draft, whose call is not given here, was:\n" + string(draft)
	}
	return said
}

// read checks the answer and returns it as it is kept, and the words of it.
func read(name string, input, answer json.RawMessage) (json.RawMessage, func(int64) string, error) {
	if err := CheckInput(name, input); err != nil {
		return nil, nil, fmt.Errorf("%w: the widget's input: %w", ErrNoWidget, err)
	}
	switch name {
	case Scale:
		var in scaleInput
		var got scaleAnswer
		if err := strict(input, &in); err != nil {
			return nil, nil, err
		}
		if err := strict(answer, &got); err != nil {
			return nil, nil, bad("%v", err)
		}
		if got.Steps == nil {
			return nil, nil, bad(`it has no "steps"`)
		}
		steps := *got.Steps
		if len(steps) != len(in.Topics) {
			return nil, nil, bad("it has %d steps for %d topics", len(steps), len(in.Topics))
		}
		lines := make([]string, len(steps))
		for i, step := range steps {
			if step < 0 || step >= len(in.Steps) {
				return nil, nil, bad("the step of the topic %d is %d, not one of the %d steps", i, step, len(in.Steps))
			}
			lines[i] = in.Topics[i] + ": " + in.Steps[step]
		}
		return keep(scaleAnswer{Steps: &steps}), heading(name, in.Title, lines), nil
	case Choice:
		var in choiceInput
		var got choiceAnswer
		if err := strict(input, &in); err != nil {
			return nil, nil, err
		}
		if err := strict(answer, &got); err != nil {
			return nil, nil, bad("%v", err)
		}
		if got.Chosen == nil {
			return nil, nil, bad(`it has no "chosen"`)
		}
		chosen := *got.Chosen
		switch {
		case len(chosen) == 0:
			return nil, nil, bad("no option is chosen")
		case len(chosen) > 1 && !in.Multiple:
			return nil, nil, bad("%d options are chosen of a choice of one", len(chosen))
		}
		lines := make([]string, len(chosen))
		for i, option := range chosen {
			if option < 0 || option >= len(in.Options) {
				return nil, nil, bad("the option %d is not one of the %d options", option, len(in.Options))
			}
			if slices.Contains(chosen[:i], option) {
				return nil, nil, bad("the option %d is chosen twice", option)
			}
			lines[i] = in.Options[option]
		}
		return keep(choiceAnswer{Chosen: &chosen}), heading(name, in.Title, lines), nil
	case Text:
		var in textInput
		var got textAnswer
		if err := strict(input, &in); err != nil {
			return nil, nil, err
		}
		if err := strict(answer, &got); err != nil {
			return nil, nil, bad("%v", err)
		}
		if got.Text == nil {
			return nil, nil, bad(`it has no "text"`)
		}
		text := strings.TrimSpace(*got.Text)
		switch {
		case text == "":
			return nil, nil, bad("the text is empty")
		case len(text) > MaxText:
			return nil, nil, bad("the text is longer than %d bytes", MaxText)
		}
		return keep(textAnswer{Text: &text}), heading(name, in.Title, []string{text}), nil
	}
	return nil, nil, fmt.Errorf("%w: %s is answered by no widget", ErrBadAnswer, name)
}

func bad(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrBadAnswer, fmt.Sprintf(format, args...))
}

// heading is the words of an answer: a line that names the widget by its id, its tool and its
// title, then the lines of the answer.
func heading(name, title string, lines []string) func(int64) string {
	return func(tool int64) string {
		return fmt.Sprintf("Answer to the widget %s, %s «%s»:\n%s", ID(tool), name, title, strings.Join(lines, "\n"))
	}
}

// strict reads one JSON object into value, refusing a field value does not have and anything
// after the object.
func strict(raw json.RawMessage, value any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("more follows the object")
	}
	return nil
}

// keep is an answer as it is kept: marshalled anew from what was read.
func keep(answer any) json.RawMessage {
	raw, _ := json.Marshal(answer)
	return raw
}
