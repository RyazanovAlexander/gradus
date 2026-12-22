package draft

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/RyazanovAlexander/gradus/kits"
)

// Later calls are given none of the contents of a kit's files (DECISIONS.md, entries 43 and 45): the
// tutor's context would carry them for as long as the course lasts, and the files are on the disk. What
// stays is each path and its size.

// Is says whether the tool of the name is one of this package.
func Is(name string) bool {
	return name == ReadName || name == WriteName || name == ShowName
}

// NoResult is what a call of write_kit with no result in the journal, as a crash of gradus leaves it, is
// told: the files may have been written.
const NoResult = "gradus has no result of this call: read_kit says what the draft holds."

// leftOut is the mark in the place of n bytes of a kit's files.
func leftOut(n int) string {
	return fmt.Sprintf("[gradus: %d bytes are left out of this context; read_kit gives the files as they are now]", n)
}

// ShortInput is the input of a call of the tool as a later call is given it: of write_kit, a mark in the
// place of the content of each file and of both texts of each edit.
func ShortInput(name string, input json.RawMessage) json.RawMessage {
	return each(name, input, func(part map[string]json.RawMessage, field string, size int) {
		part[field] = plain(leftOut(size))
	})
}

// Words is the input of a call of the tool as the search of the journal reads it: with no contents.
func Words(name string, input json.RawMessage) json.RawMessage {
	return each(name, input, func(part map[string]json.RawMessage, field string, _ int) {
		delete(part, field)
	})
}

// each calls leave with each text of a kit's file in the input of write_kit, by the object that holds
// it, its field and its size in bytes. An input it cannot read so, which was refused, is left as an
// object that says its size.
func each(name string, input json.RawMessage, leave func(part map[string]json.RawMessage, field string, size int)) json.RawMessage {
	if name != WriteName {
		return input
	}
	var in map[string]json.RawMessage
	if json.Unmarshal(input, &in) != nil {
		return plain(map[string]string{"input": leftOut(len(input))})
	}
	for _, list := range []struct {
		field string
		texts []string
	}{{"files", []string{"content"}}, {"edits", []string{"old", "new"}}} {
		raw, found := in[list.field]
		if !found {
			continue
		}
		var parts []map[string]json.RawMessage
		if json.Unmarshal(raw, &parts) != nil {
			in[list.field] = plain(leftOut(len(raw)))
			continue
		}
		for _, part := range parts {
			for _, field := range list.texts {
				raw, found := part[field]
				if !found {
					continue
				}
				size := len(raw)
				var text string
				if json.Unmarshal(raw, &text) == nil {
					size = len(text)
				}
				leave(part, field, size)
			}
		}
		in[list.field] = plain(parts)
	}
	return plain(in)
}

// ShortResult is the result of a call of the tool as a later call is given it: of read_kit, what it says
// before the contract and the files, the list of them with their sizes, and a mark in their place.
func ShortResult(name, text string) string {
	if name != ReadName {
		return text
	}
	head, _, found := strings.Cut(text, section)
	if !found {
		return text
	}
	return head + "\n" + leftOut(len(text)-len(head))
}

// Say is what gradus tells the tutor of the drafts of the course as they are, before a call; "" for
// none.
func Say(drafts []kits.Own) string {
	if len(drafts) == 0 {
		return ""
	}
	lines := make([]string, len(drafts))
	for i, draft := range drafts {
		state := "gradus reads it as a kit"
		switch {
		case draft.Hash == "":
			state = "gradus cannot read its folder: " + clip(draft.Err.Error())
		case len(draft.Faults) > 0:
			state = fmt.Sprintf("gradus finds %d faults in it as a kit, which read_kit says", len(draft.Faults))
		}
		lines[i] = fmt.Sprintf("The course holds a draft of the kit %s, %s: %s.", draft.ID, sizeOf(draft.Files), state)
	}
	return strings.Join(lines, "\n")
}

// plain is v as JSON for the model to read: <, > and & as they are.
func plain(v any) json.RawMessage {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(v)
	return json.RawMessage(strings.TrimSuffix(out.String(), "\n"))
}
