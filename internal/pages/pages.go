// Package pages is the page of a lesson (DECISIONS.md, entry 24, "the page of a lesson"): a page the
// tutor writes, whole, to show a mechanism in motion — its own HTML, with its picture, its style
// and its script —, made by the tool show_page in the open lesson and kept in the course's journal,
// and the pages of the lessons as a projection of the journal. gradus serves a page at an address
// of its own with a policy that sandboxes it (package server); here is what it serves, Document.
package pages

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/lesson"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/schema"
	"github.com/RyazanovAlexander/gradus/internal/widget"
)

// Name is the name of the tool that shows a page in the open lesson.
const Name = "show_page"

// MaxHTML is the bound of a page's HTML, in bytes: a page of steps with its picture and its script
// is 8 to 25 KiB.
const MaxHTML = 64 << 10

// description is what the tool is for, as the model is given it: what a page is and what gradus does
// with it, nothing of what to show.
const description = "Show the learner a page of the open lesson: html is one whole HTML document of your own, with its " +
	"picture, its style and its script inline, for a mechanism better seen in motion — in steps the learner goes " +
	"through, or animated. The learner opens it in an area of the lesson of its own, as wide as the IDE, and from a " +
	"card in the chat; title names it there. The page runs in a sandbox: it loads nothing from outside, neither the " +
	"network nor gradus — no script, style, font or picture by an address, no fetch —, and opens no window. It sets " +
	"its own ground and colours. A page sent again under the same title of the same lesson takes the earlier one's " +
	"place. The html is at most 65536 bytes, and later calls are given its title, not its html: to change a page, " +
	"send it again. With no lesson open it is refused. The result says whether the page is shown, and if not, why."

//go:embed show_page.json
var rawSchema []byte

// pageSchema is the schema of the tool, read once: one that cannot be read is a fault of gradus,
// found by its first test.
var pageSchema = func() *schema.Schema {
	s, err := schema.Parse(rawSchema)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", Name, err))
	}
	return s
}()

// compactSchema is the schema as the model is given it.
var compactSchema = func() json.RawMessage {
	var out bytes.Buffer
	if err := json.Compact(&out, rawSchema); err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", Name, err))
	}
	return out.Bytes()
}()

// input is the input of the tool.
type input struct {
	Title string `json:"title"`
	HTML  string `json:"html"`
}

// read checks the input against the schema and its bound in bytes, and reads it.
func read(raw json.RawMessage) (input, error) {
	var in input
	if err := pageSchema.Check(raw); err != nil {
		return in, err
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return in, err
	}
	if len(in.HTML) > MaxHTML {
		return in, fmt.Errorf("html is %d bytes, more than %d", len(in.HTML), MaxHTML)
	}
	return in, nil
}

// shownIn begins the result of a page shown, before the folder of its lesson as a string of JSON.
const shownIn = "The page is shown in the lesson in the folder "

// Folder is the folder of the lesson, relative to the workspace, with slashes, that the result of a
// page shown names: a folder is one lesson's alone (entry 32), so it ties the page to its lesson
// whatever the order of the results in the journal.
func Folder(result string) (string, bool) {
	rest, ok := strings.CutPrefix(result, shownIn)
	if !ok {
		return "", false
	}
	var dir string
	if err := json.NewDecoder(strings.NewReader(rest)).Decode(&dir); err != nil {
		return "", false
	}
	return dir, true
}

// Tool is show_page on the lessons: its schema, and its Run, which checks the page and that a lesson
// is open, one the same call may have opened. The page is kept by its call's entries in the journal,
// which gradus writes.
func Tool(lessons *lesson.Lessons) provider.Tool {
	return provider.Tool{
		Name:        Name,
		Description: description,
		Schema:      compactSchema,
		Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			in, err := read(raw)
			if err != nil {
				return "No page is shown: " + err.Error() + ".", true
			}
			open, ok := lessons.Open()
			if !ok {
				return "No page is shown: no lesson is open, and a page is the open lesson's.", true
			}
			return fmt.Sprintf("%s%s: the learner opens «%s» in the lesson's area of the page and from its card in the chat.",
				shownIn, plain(open.Dir), in.Title), false
		},
	}
}

// plain is v as JSON: <, > and & as they are.
func plain(v any) string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(v)
	return strings.TrimSuffix(out.String(), "\n")
}

// Page is a page of a lesson: the seq of the call of the tool that made it, which names it, the seq
// of the call that opened its lesson, and its title.
type Page struct {
	Seq    int64  `json:"seq"`
	Lesson int64  `json:"lesson"`
	Title  string `json:"title"`
}

// shown is a call of show_page and its result, as Read reads them.
type shown struct {
	call  widget.ToolCall
	input input
}

// Read are the pages of the lessons of a course's journal, in the order of their calls: each call of
// show_page whose result did not fail, whose input meets this gradus's schema, and whose result names
// the folder of a lesson of lessons, the lessons the same journal holds. A page of a lesson that
// takes the title of an earlier one takes its place, in the earlier one's order. The results of the
// calls of one call of the model may be written in another order than their calls (lesson.Read), so
// the pages are put in the order of their first calls once all are read. An entry of a call or a
// result whose data cannot be read fails it.
func Read(entries []journal.Entry, lessons *lesson.Lessons) ([]Page, error) {
	byDir := map[string]int64{}
	for _, l := range lessons.All() {
		byDir[l.Dir] = l.Seq
	}
	// Each page by its lesson and title: the seq of its first call, and of its last.
	type shownAs struct{ first, last int64 }
	found := map[Page]*shownAs{}
	err := each(entries, func(seq int64, _ widget.ToolCall, in input, result widget.Result) {
		dir, ok := Folder(result.Text)
		if !ok {
			return
		}
		owner, ok := byDir[dir]
		if !ok {
			return
		}
		key := Page{Lesson: owner, Title: in.Title}
		if s, ok := found[key]; ok {
			s.first, s.last = min(s.first, seq), max(s.last, seq)
			return
		}
		found[key] = &shownAs{seq, seq}
	})
	out := make([]Page, 0, len(found))
	for key, s := range found {
		out = append(out, Page{Seq: s.last, Lesson: key.Lesson, Title: key.Title})
	}
	slices.SortFunc(out, func(a, b Page) int {
		return cmp.Compare(found[Page{Lesson: a.Lesson, Title: a.Title}].first, found[Page{Lesson: b.Lesson, Title: b.Title}].first)
	})
	return out, err
}

// each calls f with each call of show_page of the entries whose result did not fail and whose input
// this gradus reads, by the seq of its call, at its result.
func each(entries []journal.Entry, f func(seq int64, call widget.ToolCall, in input, result widget.Result)) error {
	calls := map[int64]shown{}
	for _, entry := range entries {
		switch entry.Type {
		case widget.TypeTool:
			var data widget.ToolCall
			if err := decode(entry, &data); err != nil {
				return err
			}
			if data.Name != Name {
				continue
			}
			in, err := read(data.Input)
			if err != nil {
				continue
			}
			calls[entry.Seq] = shown{call: data, input: in}
		case widget.TypeResult:
			var data widget.Result
			if err := decode(entry, &data); err != nil {
				return err
			}
			call, ok := calls[data.Tool]
			delete(calls, data.Tool)
			if !ok || data.Failed {
				continue
			}
			f(data.Tool, call.call, call.input, data)
		}
	}
	return nil
}

// ErrNoPage refuses a page that the journal does not hold: no call of show_page by that seq, or one
// whose result failed or is not written yet.
var ErrNoPage = errors.New("there is no such page in the course")

// HTML is the title and the HTML of the page the call of show_page numbered seq made, as the model
// wrote them.
func HTML(entries []journal.Entry, seq int64) (title, html string, err error) {
	found := false
	err = each(entries, func(s int64, _ widget.ToolCall, in input, _ widget.Result) {
		if s == seq {
			title, html, found = in.Title, in.HTML, true
		}
	})
	switch {
	case err != nil:
		return "", "", err
	case !found:
		return "", "", ErrNoPage
	}
	return title, html, nil
}

// guard is gradus's own script at the head of a page: it takes out WebRTC, the one way to the
// network that the page's policy does not close in Chromium, before the page's own script runs. A
// frame the page makes of its own with no address has WebRTC still, until the browser knows the
// policy's webrtc 'block' (DECISIONS.md, entry 24, "Not covered, and known").
const guard = `<script>(()=>{for(const n of ["RTCPeerConnection","webkitRTCPeerConnection","RTCDataChannel","RTCRtpSender","RTCRtpReceiver","RTCIceTransport"]){try{delete globalThis[n]}catch{}}})()</script>`

// doctype is a doctype at the head of a page, after what may come before it: white space, a mark of
// the order of bytes and comments.
var doctype = regexp.MustCompile(`(?is)^(?:[\s\x{FEFF}]|<!--.*?-->)*<!doctype[^>]*>`)

// Document is the page as gradus serves it: its HTML with guard at its head — after its doctype, if
// it has one, so that the page keeps the mode its doctype asks for.
func Document(html string) string {
	if at := doctype.FindStringIndex(html); at != nil {
		return html[:at[1]] + guard + html[at[1]:]
	}
	return guard + html
}

func decode(entry journal.Entry, data any) error {
	if err := json.Unmarshal(entry.Data, data); err != nil {
		return fmt.Errorf("the journal's entry %d, %s: %w", entry.Seq, entry.Type, err)
	}
	return nil
}
