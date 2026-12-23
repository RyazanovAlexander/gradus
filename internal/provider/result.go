package provider

import "unicode/utf8"

// ResultLimit is how long the result of a tool may be for the engines to give it to the model whole,
// in bytes of it written as JSON: Codex, by its source, cuts the middle out of one past 10,000 tokens,
// which it counts as 4 such bytes each; Claude Code, measured on 2.1.354, gives the first 2 KB of one
// past 50,000 characters (DECISIONS.md, entry 45). What was cut the model cannot get back.
const ResultLimit = 40_000

// Pages are the pages of a text too long for one result, in its order and nothing left out: each at
// most room bytes as JSON, and of whole lines; a line longer than a page is cut between characters. A
// short text, an empty one too, is one page. room is at least the longest character as JSON, 6 bytes.
func Pages(text string, room int) []string {
	var pages []string
	// The page begins at start, and holds size bytes as JSON; line is the end of its last whole line,
	// or start.
	start, line, size := 0, 0, 0
	for i, r := range text {
		n := jsonSize(r)
		for size+n > room {
			end := i
			if line > start {
				end = line
			}
			pages = append(pages, text[start:end])
			start, line, size = end, end, 0
			for _, r := range text[end:i] {
				size += jsonSize(r)
			}
		}
		size += n
		if r == '\n' {
			line = i + 1
		}
	}
	return append(pages, text[start:])
}

// jsonSize is how many bytes the character takes in a string of JSON.
func jsonSize(r rune) int {
	switch {
	case r == '"', r == '\\', r == '\n', r == '\r', r == '\t', r == '\b', r == '\f':
		return 2
	case r < ' ':
		return 6
	}
	return utf8.RuneLen(r)
}
