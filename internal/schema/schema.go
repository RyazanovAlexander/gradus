// Package schema checks the input of a call of a tool of the model against the tool's JSON Schema
// (DECISIONS.md, entries 29 and 32). A schema is written once and given to the model as it is; the
// input of a call is checked against the same schema, so the two cannot differ. It reads the few
// keywords the schemas of gradus's tools use — an object closed to properties it does not name, a
// list, a string, a boolean and a whole number, with their bounds, and a string of one of a few
// values — and a keyword not known here fails the reading of the schema: it would be given to the
// model and not checked.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Schema is a JSON Schema of the few keywords the schemas of the tools use, read from its JSON.
type Schema struct {
	Type        string             `json:"type"`
	Properties  map[string]*Schema `json:"properties"`
	Required    []string           `json:"required"`
	Additional  *bool              `json:"additionalProperties"`
	Items       *Schema            `json:"items"`
	MinItems    *int               `json:"minItems"`
	MaxItems    *int               `json:"maxItems"`
	UniqueItems bool               `json:"uniqueItems"`
	MaxLength   *int               `json:"maxLength"`
	Minimum     *int               `json:"minimum"`
	Pattern     string             `json:"pattern"`
	Enum        []string           `json:"enum"`
}

// Parse reads a schema, refusing a keyword it does not know, a type it does not check, and an
// object that allows properties it does not name.
func Parse(raw []byte) (*Schema, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var s Schema
	if err := decoder.Decode(&s); err != nil {
		return nil, err
	}
	if err := s.compile(""); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *Schema) compile(at string) error {
	if s.Enum != nil && s.Type != "string" {
		return fmt.Errorf("%s: only a string is checked against an enum", where(at))
	}
	if s.Minimum != nil && s.Type != "integer" {
		return fmt.Errorf("%s: only a whole number is checked against a minimum", where(at))
	}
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
		if s.Enum != nil && len(s.Enum) == 0 {
			return fmt.Errorf("%s: an enum names no value", where(at))
		}
	case "boolean", "integer":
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

// Check says how the input, one JSON value, does not meet the schema: no JSON, more than one value,
// or a value that does not fit it, naming where.
func (s *Schema) Check(input json.RawMessage) error {
	value, err := Decode(input)
	if err != nil {
		return fmt.Errorf("the input is not JSON: %w", err)
	}
	return s.check(value, "")
}

// Decode reads one JSON value into any, and nothing after it.
func Decode(raw json.RawMessage) (any, error) {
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

// check says how the value, read from JSON into any, does not meet the schema, naming where.
func (s *Schema) check(value any, at string) error {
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
		if s.Enum != nil && !slices.Contains(s.Enum, text) {
			return fmt.Errorf("%s is %q, not one of %s", where(at), text, strings.Join(s.Enum, ", "))
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s is not true or false", where(at))
		}
	case "integer":
		// JSON gives a number as a float64: a whole one, and within the whole numbers a float64 holds
		// exactly.
		number, ok := value.(float64)
		if !ok || number != math.Trunc(number) || math.Abs(number) > 1<<53 {
			return fmt.Errorf("%s is not a whole number", where(at))
		}
		if s.Minimum != nil && number < float64(*s.Minimum) {
			return fmt.Errorf("%s is less than %d", where(at), *s.Minimum)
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
