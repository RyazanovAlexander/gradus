package tutor

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/draft"
	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/schema"
	"github.com/RyazanovAlexander/gradus/internal/toolset"
	"github.com/RyazanovAlexander/gradus/internal/widget"
	"github.com/RyazanovAlexander/gradus/internal/workspace"
)

// SearchName is the name of the tool that searches the course's journal (DECISIONS.md, entry 43).
const SearchName = "search_journal"

// The bounds of what the search gives: by a text, the matches, the characters on each side of one,
// and the characters of all of them; by a node, the lessons; a lesson, the characters of a page.
const (
	searchMatches = 20
	searchSide    = 150
	searchBudget  = 6000
	searchLessons = 20
	searchPage    = 20000
)

// searchDescription is what the tool is for, as the model is given it: what it reads and what it
// gives.
var searchDescription = fmt.Sprintf("Search the course's journal, whole, which the conversation gives only in "+
	"part; it only reads. Give one of text, node or lesson. text: the entries whose words hold it, its case ignored — "+
	"the learner's messages and answers, your words, and the inputs of your calls of tools —, up to %d, the newest "+
	"first, each with its lesson, its entry, its time, who wrote it and %d characters on each side, %d characters "+
	"at most. node: the lessons opened on the node, the newest first, up to %d, each as its line, with your summary "+
	"of it. lesson, the id of the call that opened a lesson, as its line names it: that lesson as the previous one "+
	"is given — the text of its files, the outputs of its runs and the theory and task of its start_lesson left "+
	"out —, in pages of %d characters, page naming one from 1. The output of a run and the text of a file are not "+
	"searched: read_file reads a file of the workspace as it is now.", searchMatches, searchSide, searchBudget,
	searchLessons, searchPage)

//go:embed search_journal.json
var rawSearchSchema []byte

// searchSchema is the schema of the tool, read once: one that cannot be read is a fault of gradus,
// found by its first test.
var searchSchema = func() *schema.Schema {
	s, err := schema.Parse(rawSearchSchema)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", SearchName, err))
	}
	return s
}()

// compactSearchSchema is the schema as the model is given it.
var compactSearchSchema = func() json.RawMessage {
	var out bytes.Buffer
	if err := json.Compact(&out, rawSearchSchema); err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", SearchName, err))
	}
	return out.Bytes()
}()

// searchInput is the input of the tool: one of a text, a node and a lesson, and the page of a lesson.
type searchInput struct {
	Text   string `json:"text"`
	Node   string `json:"node"`
	Lesson string `json:"lesson"`
	// Page is a whole number, as the schema checks it, which JSON may write as 2.0 or 2e0.
	Page float64 `json:"page"`
}

// readSearch checks the input against the schema, and that it names one way to search, and reads it.
func readSearch(raw json.RawMessage) (searchInput, error) {
	var in searchInput
	if err := searchSchema.Check(raw); err != nil {
		return in, err
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return in, err
	}
	ways := 0
	for _, way := range []string{in.Text, in.Node, in.Lesson} {
		if way != "" {
			ways++
		}
	}
	switch {
	case ways != 1:
		return in, fmt.Errorf("it takes one of text, node and lesson, not %d", ways)
	case in.Page != 0 && in.Lesson == "":
		return in, fmt.Errorf("page names a page of a lesson")
	}
	return in, nil
}

// Recall is the search of the journal among the tools of a call, as toolset.More adds it: on the
// journal up to the call's start and the set's route and lessons, which it reads once, at its first
// call. It gives a lesson and its line as the context of a call gives them.
func Recall(entries []journal.Entry, set toolset.Set) []provider.Tool {
	var once sync.Once
	var h *history
	var err error
	return []provider.Tool{{
		Name:        SearchName,
		Description: searchDescription,
		Schema:      compactSearchSchema,
		Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			in, problem := readSearch(raw)
			if problem != nil {
				return "Nothing is found: " + problem.Error() + ".", true
			}
			once.Do(func() { h, err = readHistory(entries, set) })
			switch {
			case err != nil:
				return "Nothing is found: the journal cannot be read: " + err.Error() + ".", true
			case in.Text != "":
				return h.searchText(in.Text), false
			case in.Node != "":
				return h.searchNode(in.Node), false
			}
			return h.searchLesson(in.Lesson, max(int(in.Page), 1))
		},
	}}
}

// words are the words of the entry the search by a text reads, who wrote them, and the tool of a
// call of one: the learner's request, messages and answers, the tutor's words, and the inputs of
// its calls of tools but the search's own, the content of write_file, the html of show_page and the
// contents of write_kit left out. An entry of another type, or one it cannot read, has none.
func (h *history) words(entry journal.Entry) (by provider.Role, tool, text string, ok bool) {
	switch entry.Type {
	case course.TypeCreated:
		var data course.Created
		return provider.Learner, "", data.Request, json.Unmarshal(entry.Data, &data) == nil
	case course.TypeMessage:
		var data course.Message
		return provider.Learner, "", data.Text, json.Unmarshal(entry.Data, &data) == nil
	case widget.TypeAnswered:
		var data widget.Answered
		if json.Unmarshal(entry.Data, &data) != nil {
			return "", "", "", false
		}
		call, ok := h.widgets.Call(data.Tool)
		return provider.Learner, "", widget.Say(data.Tool, call.Name, call.Input, data.Answer), ok
	case TypeCallMessage:
		var data CallMessage
		return provider.Tutor, "", data.Text, json.Unmarshal(entry.Data, &data) == nil
	case widget.TypeTool:
		call, ok := h.widgets.Call(entry.Seq)
		if !ok || call.Name == SearchName {
			return "", "", "", false
		}
		var in map[string]json.RawMessage
		if json.Unmarshal(call.Input, &in) != nil {
			return provider.Tutor, call.Name, string(call.Input), true
		}
		switch call.Name {
		case workspace.WriteName:
			delete(in, "content")
		case pages.Name:
			delete(in, "html")
		case draft.WriteName:
			return provider.Tutor, call.Name, string(draft.Words(call.Name, call.Input)), true
		}
		return provider.Tutor, call.Name, plain(in), true
	}
	return "", "", "", false
}

// around is the text around the first place that holds query, lowered rune by rune, searchSide
// characters on each side, an ellipsis where the text goes on; and whether the text holds it.
func around(text string, query []rune) (string, bool) {
	runes := []rune(text)
	lowered := make([]rune, len(runes))
	for i, r := range runes {
		lowered[i] = unicode.ToLower(r)
	}
	low := string(lowered)
	at := strings.Index(low, string(query))
	if at < 0 {
		return "", false
	}
	// A rune lowered is one rune: the index in runes is the same in the text.
	from := utf8.RuneCountInString(low[:at])
	start, end := max(from-searchSide, 0), min(from+len(query)+searchSide, len(runes))
	snippet := string(runes[start:end])
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(runes) {
		snippet += "…"
	}
	return snippet, true
}

// searchText is what the search by the text gives: the entries whose words hold it, its case
// ignored, the newest first, up to searchMatches of them in searchBudget characters, and how many
// more there are.
func (h *history) searchText(text string) string {
	query := []rune(text)
	for i, r := range query {
		query[i] = unicode.ToLower(r)
	}
	var found []string
	total, size, full := 0, 0, false
	for i := len(h.entries) - 1; i >= 0; i-- {
		entry := h.entries[i]
		by, tool, words, ok := h.words(entry)
		if !ok {
			continue
		}
		snippet, ok := around(words, query)
		if !ok {
			continue
		}
		total++
		if full || len(found) == searchMatches {
			continue
		}
		var lessonID string
		if _, j := h.lessons.of(entry.Seq); j >= 0 {
			lessonID = widget.ID(h.lessons[j].Seq)
		}
		line := plain(struct {
			Lesson string        `json:"lesson,omitempty"`
			Entry  int64         `json:"entry"`
			At     string        `json:"at"`
			By     provider.Role `json:"by"`
			Tool   string        `json:"tool,omitempty"`
			Text   string        `json:"text"`
		}{lessonID, entry.Seq, entry.At.Format(provider.TimeLayout), by, tool, snippet})
		if n := utf8.RuneCountInString(line) + 1; size+n <= searchBudget {
			found, size = append(found, line), size+n
		} else {
			full = true
		}
	}
	if total == 0 {
		return fmt.Sprintf("No entry of the journal holds %s.", plain(text))
	}
	said := fmt.Sprintf("%d entries of the journal hold %s; %d of them follow, the newest first, one a line, as JSON: the "+
		"lesson it lies in (lesson; none in the course's opening), the entry's number, its time (at), who wrote it "+
		"(by), the tool of a call (tool), and its words around the text (text).\n%s", total, plain(text), len(found),
		strings.Join(found, "\n"))
	if more := total - len(found); more > 0 {
		said += fmt.Sprintf("\n%d entries more hold it and are not given here.", more)
	}
	return said
}

// searchNode is what the search by the node gives: the lessons opened on it, the newest first, up to
// searchLessons of them, each as its line.
func (h *history) searchNode(node string) string {
	var lines []string
	total := 0
	for i := len(h.lessons) - 1; i >= 0; i-- {
		if h.lessons[i].Node != node {
			continue
		}
		total++
		if len(lines) < searchLessons {
			lines = append(lines, h.line(i))
		}
	}
	if total == 0 {
		return fmt.Sprintf("No lesson was opened on the node %s.", plain(node))
	}
	return fmt.Sprintf("%d lessons were opened on the node %s; %d of them follow, the newest first, each as its line, "+
		"as the lessons before the previous one are given — with your summary of it (summary), the previous of the "+
		"start_lesson after it, if you gave one; the current lesson's is not closed (closed):\n%s", total, plain(node),
		len(lines), strings.Join(lines, "\n\n"))
}

// toldTurn is a turn of a lesson as the search gives it: who, when, and the text, the call of a tool
// or its result.
type toldTurn struct {
	By     provider.Role `json:"by"`
	At     string        `json:"at"`
	Text   string        `json:"text,omitempty"`
	Tool   *toldTool     `json:"tool,omitempty"`
	Result *toldResult   `json:"result,omitempty"`
}

type toldTool struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

type toldResult struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Failed bool   `json:"failed,omitempty"`
}

// cutTurn is the mark of gradus's at the end of a turn longer than a page, cut there.
const cutTurn = " [gradus: the turn is cut here, at the end of a page]"

// searchLesson is what the search of the lesson whose id is id gives, its page numbered page, from 1:
// the lesson as the previous one is given, one turn a line, in pages of searchPage characters; a turn
// longer than a page is cut at its end. A lesson the journal does not hold, or a page it does not
// have, is refused.
func (h *history) searchLesson(id string, page int) (string, bool) {
	seq, err := strconv.ParseInt(strings.TrimPrefix(id, "t"), 10, 64)
	i := -1
	if err == nil && strings.HasPrefix(id, "t") {
		i = h.lessons.index(seq)
	}
	if i < 0 {
		return fmt.Sprintf("Nothing is found: no lesson was opened by the call %s; a lesson is named by the id of the "+
			"call that opened it, as its line names it (lesson).", plain(id)), true
	}
	inLesson := func(seq int64) bool {
		_, j := h.lessons.of(seq)
		return j == i
	}
	var lines []string
	for _, entry := range h.entries {
		if !inLesson(entry.Seq) {
			continue
		}
		turns, err := h.tell(entry, shortened, inLesson)
		if err != nil {
			return "Nothing is found: the journal cannot be read: " + err.Error() + ".", true
		}
		for _, turn := range turns {
			told := toldTurn{By: turn.By, At: turn.At.Format(provider.TimeLayout), Text: turn.Text}
			if turn.Tool != nil {
				told.Tool = &toldTool{ID: turn.Tool.ID, Name: turn.Tool.Name, Input: turn.Tool.Input}
			}
			if turn.Result != nil {
				told.Result = &toldResult{ID: turn.Result.ID, Text: turn.Result.Text, Failed: turn.Result.Failed}
			}
			lines = append(lines, plain(told))
		}
	}
	paged := pagesOf(lines, searchPage)
	if page > len(paged) {
		return fmt.Sprintf("Nothing is found: the lesson %s has %d pages, not %d.", id, len(paged), page), true
	}
	o := h.lessons[i]
	return fmt.Sprintf("The lesson %s, on the node %s, %s: page %d of %d, as the previous lesson is given, its raw "+
		"evidence left out, one turn a line, as JSON — who (by), when (at), and the text, the call of a tool or its "+
		"result:\n%s", id, plain(o.Node), plain(o.Title), page, len(paged), strings.Join(paged[page-1], "\n")), false
}

// pagesOf are the lines in pages of at most size characters, the line breaks between them counted; a
// line longer than a page is cut to one.
func pagesOf(lines []string, size int) [][]string {
	var paged [][]string
	var page []string
	n := 0
	for _, line := range lines {
		runes := utf8.RuneCountInString(line)
		if runes > size {
			line = string([]rune(line)[:size-utf8.RuneCountInString(cutTurn)]) + cutTurn
			runes = size
		}
		if len(page) > 0 && n+1+runes > size {
			paged, page, n = append(paged, page), nil, 0
		}
		if len(page) > 0 {
			n++
		}
		page, n = append(page, line), n+runes
	}
	if len(page) > 0 {
		paged = append(paged, page)
	}
	return paged
}
