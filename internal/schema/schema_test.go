package schema

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseRefusesWhatItDoesNotCheck(t *testing.T) {
	cases := map[string]string{
		`{"type":"object","additionalProperties":false,"minProperties":1}`: "unknown field",
		`{"type":"object"}`:                                               "allows no property",
		`{"type":"object","additionalProperties":true}`:                   "allows no property",
		`{"type":"object","additionalProperties":false,"required":["a"]}`: `"a" is required`,
		`{"type":"array"}`:                                                "describes its items",
		`{"type":"array","items":{"type":"boolean"},"uniqueItems":true}`:  "only items that are strings",
		`{"type":"string","pattern":"^a"}`:                                "is not checked",
		`{"type":"string","enum":[]}`:                                     "names no value",
		`{"type":"boolean","enum":["a"]}`:                                 "only a string",
		`{"type":"number"}`:                                               `the type "number"`,
		`{"type":"string","minimum":1}`:                                   "only a whole number",
		`{"type":"integer","minimum":1}`:                                  "",
		`{"type":"object","additionalProperties":false,"properties":{"n":{"type":"number"}}}`:     `n: the type "number"`,
		`{"type":"array","items":{"type":"object","additionalProperties":false,"properties":{}}}`: "",
	}
	for raw, says := range cases {
		_, err := Parse([]byte(raw))
		switch {
		case says == "" && err != nil:
			t.Errorf("Parse(%s) = %v, want it read", raw, err)
		case says != "" && (err == nil || !strings.Contains(err.Error(), says)):
			t.Errorf("Parse(%s) = %v, want %q", raw, err, says)
		}
	}
}

// keys is a schema of an object whose list of keys is unique, as the schemas of the tools have it.
const keys = `{"type":"object","additionalProperties":false,"required":["keys"],"properties":{
	"keys":{"type":"array","minItems":1,"maxItems":2,"uniqueItems":true,"items":{"type":"string","maxLength":3,"pattern":"\\S"}},
	"flag":{"type":"boolean"},"kind":{"type":"string","enum":["a","b"]},"page":{"type":"integer","minimum":1}}}`

func TestCheckSaysWhereAnInputDoesNotFit(t *testing.T) {
	s, err := Parse([]byte(keys))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		`{"keys":["a"],"flag":true}`:  "",
		`{"keys":["a"],"kind":"b"}`:   "",
		`{"keys":["a"],"kind":"c"}`:   `kind is "c", not one of a, b`,
		`{"keys":["a"],"page":2}`:     "",
		`{"keys":["a"],"page":0}`:     "page is less than 1",
		`{"keys":["a"],"page":1.5}`:   "page is not a whole number",
		`{"keys":["a"],"page":"1"}`:   "page is not a whole number",
		`{"keys":["a"],"page":1e300}`: "page is not a whole number",
		`{"keys":["a"]} {}`:           "the input is not JSON: more follows the value",
		`{"keys":`:                    "the input is not JSON",
		`{"keys":["a","a"]}`:          "keys[1] repeats an item before it",
		`{"keys":["abcd"]}`:           "keys[0] is longer than 3 characters",
		`{"keys":[" "]}`:              "keys[0] is blank",
		`{"keys":[]}`:                 "keys has 0 items, fewer than 1",
		`{"keys":["a","b","c"]}`:      "keys has 3 items, more than 2",
		`{"keys":["a"],"flag":"yes"}`: "flag is not true or false",
		`{"keys":["a"],"other":1}`:    `the input has "other", which the tool does not take`,
		`{}`:                          `the input has no "keys"`,
		`[]`:                          "the input is not an object",
	}
	for input, says := range cases {
		err := s.Check(json.RawMessage(input))
		switch {
		case says == "" && err != nil:
			t.Errorf("Check(%s) = %v, want it taken", input, err)
		case says != "" && (err == nil || !strings.Contains(err.Error(), says)):
			t.Errorf("Check(%s) = %v, want %q", input, err, says)
		}
	}
}
