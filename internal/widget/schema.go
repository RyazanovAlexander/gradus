package widget

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"

	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// schema is a JSON Schema of the few keywords the schemas of the tools use, read from its JSON.
// The schemas are written once, in schemas/, and given to the model as they are; the input of a
// call is checked against the same schema, so the two cannot differ. A keyword not known here
// fails the reading of the schema: it would be given to the model and not checked.
type schema struct {
	Type        string             `json:"type"`
	Properties  map[string]*schema `json:"properties"`
	Required    []string           `json:"required"`
	Additional  *bool              `json:"additionalProperties"`
	Items       *schema            `json:"items"`
	MinItems    *int               `json:"minItems"`
	MaxItems    *int               `json:"maxItems"`
	UniqueItems bool               `json:"uniqueItems"`
	MaxLength   *int               `json:"maxLength"`
	Pattern     string             `json:"pattern"`
}

// parseSchema reads a schema, refusing a keyword it does not know, a type it does not check, and
// an object that allows properties it does not name.
func parseSchema(raw []byte) (*schema, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var s schema
	if err := decoder.Decode(&s); err != nil {
		return nil, err
	}
	if err := s.compile(""); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *schema) compile(at string) error {
	switch s.Type {
	case "object":
		if s.Additional == nil || *s.Additional {
			return fmt.Errorf("%s: an object allows no property it does not name", where(at))
		}
		for _, name := range s.Required {
			if s.Properties[name] == nil {
				return fmt.Errorf("%s: %q is required and not described", where(at), name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(s.Properties)) {
			if err := s.Properties[name].compile(at + "." + name); err != nil {
				return err
			}
		}
	case "array":
		if s.Items == nil {
			return fmt.Errorf("%s: an array describes its items", where(at))
		}
		if s.UniqueItems && s.Items.Type != "string" {
			return fmt.Errorf("%s: only items that are strings are checked to be unique", where(at))
		}
		return s.Items.compile(at + "[]")
	case "string":
		if s.Pattern != "" && s.Pattern != notBlank {
			return fmt.Errorf("%s: the pattern %q is not checked, only %q", where(at), s.Pattern, notBlank)
		}
	case "boolean":
	default:
		return fmt.Errorf("%s: the type %q is not checked", where(at), s.Type)
	}
	return nil
}

func where(at string) string {
	if at == "" {
		return "the input"
	}
	return strings.TrimPrefix(at, ".")
}

// check says how the value, read from JSON into any, does not meet the schema, naming where.
func (s *schema) check(value any, at string) error {
	switch s.Type {
	case "object":
		object, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("%s is not an object", where(at))
		}
		for _, name := range s.Required {
			if _, ok := object[name]; !ok {
				return fmt.Errorf("%s has no %q", where(at), name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(object)) {
			property := s.Properties[name]
			if property == nil {
				return fmt.Errorf("%s has %q, which the tool does not take", where(at), name)
			}
			if err := property.check(object[name], at+"."+name); err != nil {
				return err
			}
		}
	case "array":
		items, ok := value.([]any)
		if !ok {
			return fmt.Errorf("%s is not an array", where(at))
		}
		switch {
		case s.MinItems != nil && len(items) < *s.MinItems:
			return fmt.Errorf("%s has %d items, fewer than %d", where(at), len(items), *s.MinItems)
		case s.MaxItems != nil && len(items) > *s.MaxItems:
			return fmt.Errorf("%s has %d items, more than %d", where(at), len(items), *s.MaxItems)
		}
		for i, item := range items {
			if err := s.Items.check(item, fmt.Sprintf("%s[%d]", at, i)); err != nil {
				return err
			}
			if s.UniqueItems && slices.ContainsFunc(items[:i], func(other any) bool { return same(other, item) }) {
				return fmt.Errorf("%s[%d] repeats an item before it", where(at), i)
			}
		}
	case "string":
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s is not a string", where(at))
		}
		if s.MaxLength != nil && utf8.RuneCountInString(text) > *s.MaxLength {
			return fmt.Errorf("%s is longer than %d characters", where(at), *s.MaxLength)
		}
		if s.Pattern == notBlank && strings.IndexFunc(text, func(r rune) bool { return !blank(r) }) < 0 {
			return fmt.Errorf("%s is blank", where(at))
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s is not true or false", where(at))
		}
	}
	return nil
}

// notBlank is the one pattern the schemas use: a string with a character that is no space. Go's
// \S knows only the spaces of ASCII, while the model reads the pattern as ECMAScript does, whose
// spaces are Unicode's: the pattern is not run but checked as blank says.
const notBlank = `\S`

// blank says whether a character is a space to ECMAScript's \s: Unicode's spaces and the byte
// order mark.
func blank(r rune) bool {
	return unicode.IsSpace(r) || r == 0xFEFF
}

// same says whether two items of an array are equal, as uniqueItems compares them: the schemas
// ask it only of strings.
func same(a, b any) bool {
	x, ok := a.(string)
	y, ok2 := b.(string)
	return ok && ok2 && x == y
}
