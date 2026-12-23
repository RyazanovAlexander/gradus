package provider

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// sizeAsJSON is the size of the text in a string of JSON, as an engine writes it: with no escape of
// what JSON itself does not escape.
func sizeAsJSON(t *testing.T, text string) int {
	t.Helper()
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(text); err != nil {
		t.Fatal(err)
	}
	return b.Len() - len("\"\"\n")
}

func TestPages(t *testing.T) {
	for _, c := range []struct {
		name, text string
		room       int
		want       []string
	}{
		{"nothing", "", 10, []string{""}},
		{"a text that fits", "ab\ncd\n", 10, []string{"ab\ncd\n"}},
		{"whole lines", "ab\ncd\nef\n", 9, []string{"ab\ncd\n", "ef\n"}},
		{"a long line cut", "abcdefgh", 6, []string{"abcdef", "gh"}},
		{"a long line after a short one", "a\nbcdefghij\nk", 7, []string{"a\n", "bcdefgh", "ij\nk"}},
		{"a line as long as the page after an empty one", "\nabcd\x01", 6, []string{"\n", "abcd", "\x01"}},
		{"cut between characters", "привет", 7, []string{"при", "вет"}},
		{"what JSON writes longer", `""""`, 6, []string{`"""`, `"`}},
	} {
		if got := Pages(c.text, c.room); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestPagesAreTheTextWithinTheRoom(t *testing.T) {
	const room = 1000
	for name, text := range map[string]string{
		"code":        strings.Repeat("\tif x := \"а\\n\"; x != \"\" {\n", 300),
		"one line":    strings.Repeat("слово ", 2000),
		"quotes":      strings.Repeat(`{"id":"a","x":1},`, 500),
		"controls":    strings.Repeat("\x1b[31m\x00", 500),
		"empty lines": strings.Repeat("\n", 3000),
	} {
		pages := Pages(text, room)
		if strings.Join(pages, "") != text {
			t.Errorf("%s: the pages are not the text", name)
		}
		for i, page := range pages {
			if n := sizeAsJSON(t, page); n > room || n == 0 || !utf8.ValidString(page) {
				t.Errorf("%s: the page %d has %d bytes as JSON", name, i+1, n)
			}
			if i < len(pages)-1 && sizeAsJSON(t, page) < room/2 {
				t.Errorf("%s: the page %d has only %d bytes as JSON", name, i+1, len(page))
			}
		}
	}
}
