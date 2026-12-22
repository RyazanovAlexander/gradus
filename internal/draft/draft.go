// Package draft is the tools by which the tutor writes a kit of the learner's own (DECISIONS.md, entry
// 45): read_kit, which gives the contract of a kit's folder and the files of a kit, write_kit, which
// writes the draft of one in the course's folder, and show_kit, which shows the draft to the learner.
// The disk is package kits's, Drafts; here is what the model is told: the contract, the files, what was
// written and every fault gradus finds in the draft; what later calls are given in the place of the
// files; and the card gradus makes once show_kit has said that the draft is shown.
package draft

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/schema"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The names of the tools.
const (
	ReadName  = "read_kit"
	WriteName = "write_kit"
	ShowName  = "show_kit"
)

// maxSaid is the bound of a result, in bytes. The engines cut a longer one: Claude Code gives the model
// the first 2 KB of one past 50,000 characters, measured on 2.1.354, and Codex cuts the middle out of
// one past 10,000 tokens, which it counts as 4 bytes each of the result as JSON; a kit's files as JSON
// are up to an eighth longer (DECISIONS.md, entry 45).
const maxSaid = 34 << 10

// maxList bounds a list of files in a result, and maxFault a fault, which may quote a file, in bytes.
const (
	maxList  = 6 << 10
	maxFault = 1 << 10
)

// readDescription, writeDescription and showDescription are what the tools are for, as the model is given them.
const (
	readDescription = "Read the files of a kit, and what a kit's folder holds. kit is the id of a kit of the list, " +
		"or of a kit you write in this course, own- and its name. With kit alone the result is the contract of a kit's " +
		"folder — what each file holds, what gradus requires, how the container runs —, the list of the kit's files " +
		"with their sizes, and their contents, those a new kit starts from first, as many as fit in 34 KB; with paths, " +
		"the contents of those files alone, and page names a page, from 1, of one file longer than that. With no kit it " +
		"is the contract alone. A kit of the list that is not one of the learner's own has no example here: its files " +
		"are not in gradus. Later calls are given the paths and sizes of what was read, and the files are read again by " +
		"this tool."
	writeDescription = "Write a draft of a kit, which this course keeps from one call to the next. kit is its id, own- " +
		"and the name of its folder, the id in its kit.yaml: own-elixir for elixir. from, on the first write, begins " +
		"the draft as a copy of a kit of the list, under the new id; a kit of the learner's own that you change begins " +
		"as it is, with no from. Then remove takes files away, files writes files whole, and edits replaces a piece of " +
		"a file: old, which the file holds exactly once, by new; several edits of a file go in their order. A draft " +
		"with every file removed is gone, and the next write begins it again. A draft may take several calls, some of its " +
		"files in each: through an API an answer is cut at 16,000 tokens, its thinking counted, and a call cut so writes " +
		"nothing, while 20 KB of files fit. Each file is written or refused by itself, and the result says which, what the draft holds then, and every fault gradus " +
		"finds in it as a kit. Nothing of a draft is built or run. The contract of a kit's folder is given by read_kit."
	showDescription = "Show the learner the draft of a kit, by its id, as a card: its picture and name, what it is for, the " +
		"commands you will run in it, what its build downloads and from where, what widens the boundary of its container, and " +
		"its files. The learner confirms those very files, which comes as their turn, and gradus builds the image; or asks " +
		"for a change in a message. A draft with a fault is not shown, and the result says every fault. A card shown later " +
		"for the same kit takes the place of the earlier one."
)

// contract is the contract of a kit's folder as the model is told it: facts (DECISIONS.md, entry 38).
//
//go:embed contract.md
var contract string

//go:embed read_kit.json
var rawRead []byte

//go:embed write_kit.json
var rawWrite []byte

//go:embed show_kit.json
var rawShow []byte

// readSchema, writeSchema and showSchema are the schemas of the tools, read once: one that cannot be read is a
// fault of gradus, found by its first test.
var (
	readSchema  = parse(ReadName, rawRead)
	writeSchema = parse(WriteName, rawWrite)
	showSchema  = parse(ShowName, rawShow)
)

func parse(name string, raw []byte) *schema.Schema {
	s, err := schema.Parse(raw)
	if err != nil {
		panic(fmt.Sprintf("the schema of %s: %v", name, err))
	}
	return s
}

// compact is a schema as the model is given it.
func compact(raw []byte) json.RawMessage {
	var out bytes.Buffer
	_ = json.Compact(&out, raw) // It was parsed above.
	return out.Bytes()
}

// readInput is the input of read_kit.
type readInput struct {
	Kit   string   `json:"kit"`
	Paths []string `json:"paths"`
	// Page is a whole number, as the schema checks it, which JSON may write as 2.0 or 2e0.
	Page float64 `json:"page"`
}

// writeInput is the input of write_kit.
type writeInput struct {
	Kit    string   `json:"kit"`
	From   string   `json:"from"`
	Remove []string `json:"remove"`
	Files  []struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	} `json:"files"`
	Edits []struct {
		Path string `json:"path"`
		Old  string `json:"old"`
		New  string `json:"new"`
	} `json:"edits"`
}

// showInput is the input of show_kit.
type showInput struct {
	Kit string `json:"kit"`
}

// read checks the input against the schema and reads it.
func read(s *schema.Schema, raw json.RawMessage, in any) error {
	if err := s.Check(raw); err != nil {
		return err
	}
	return json.Unmarshal(raw, in)
}

// Tools are the tools on the drafts of a course.
func Tools(drafts *kits.Drafts) []provider.Tool {
	return []provider.Tool{
		{Name: ReadName, Description: readDescription, Schema: compact(rawRead), Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			var in readInput
			err := read(readSchema, raw, &in)
			var said string
			if err == nil {
				said, err = tell(drafts, in)
			}
			if err != nil {
				return "Nothing is read: " + clip(err.Error()) + ".", true
			}
			return said, false
		}},
		{Name: WriteName, Description: writeDescription, Schema: compact(rawWrite), Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			var in writeInput
			if err := read(writeSchema, raw, &in); err != nil {
				return "Nothing is written: " + clip(err.Error()) + ".", true
			}
			return write(drafts, in)
		}},
		{Name: ShowName, Description: showDescription, Schema: compact(rawShow), Run: func(_ context.Context, raw json.RawMessage) (string, bool) {
			var in showInput
			if err := read(showSchema, raw, &in); err != nil {
				return notShown + clip(err.Error()) + ".", true
			}
			return show(drafts, in.Kit)
		}},
	}
}

// found is a kit read_kit reads: its files, what it is, and, of a draft, the draft.
type found struct {
	id    string
	what  string
	files []kits.File
	draft *kits.Own
}

// find is the kit of the name: the draft of the course first, then the kit a course may take. Of a kit
// of the learner's own that is not confirmed it says which it is, and none of its words.
func find(drafts *kits.Drafts, name string) (found, error) {
	id, own := drafts.ID(name)
	if own {
		draft, err := drafts.Draft(id)
		if err == nil && draft.Hash == "" {
			return found{}, fmt.Errorf("the draft of %s cannot be read: %w", id, draft.Err)
		}
		if err == nil {
			return found{id, "the draft of this course", draft.Files, &draft}, nil
		}
		if !errors.Is(err, kits.ErrNoDraft) {
			return found{}, err
		}
	} else {
		id = name
	}
	switch named := drafts.Named(id); named.Standing {
	case kits.Ready:
		what := "a kit of the list, without its example"
		if own {
			what = "the learner's own kit, as they confirmed it"
		}
		return found{id, what, named.Kit.Files, nil}, nil
	case kits.Unconfirmed, kits.Unreadable:
		return found{}, fmt.Errorf("%s is a kit of the learner's own that is not confirmed as it is now, and its files are not given", id)
	}
	return found{}, fmt.Errorf("there is no kit %q in the list, and no draft of it in this course", name)
}

// section opens a part of a result that later calls are not given: Short cuts the result at the first.
const section = "\n=== "

// tell is the result of read_kit.
func tell(drafts *kits.Drafts, in readInput) (string, error) {
	if in.Kit == "" {
		if len(in.Paths) > 0 || in.Page != 0 {
			return "", errors.New("paths and page are of a kit's files, and no kit is named")
		}
		return "The contract of a kit's folder." + section + contractOf(drafts), nil
	}
	kit, err := find(drafts, in.Kit)
	if err != nil {
		return "", err
	}
	if in.Page != 0 && len(in.Paths) != 1 {
		return "", errors.New("page names a page of one file, the one of paths")
	}
	if len(in.Paths) > 0 {
		return tellPaths(kit, in.Paths, int(in.Page))
	}
	head := fmt.Sprintf("The kit %s, %s: %s.", kit.id, kit.what, sizeOf(kit.files))
	if kit.draft != nil {
		head += "\n" + sayFaults(*kit.draft)
	}
	about := section + contractOf(drafts)
	listed, contents := give(inOrder(kit.files), maxSaid-len(head)-len(about)-2, func(file kits.File) bool { return !file.Describes() })
	return head + "\n" + listed + about + contents, nil
}

// give are the files as a result gives them, in room bytes: the list of all, which says those not given,
// and the contents of as many of those asked as fit.
func give(files []kits.File, room int, asked func(kits.File) bool) (listed, contents string) {
	given := map[string]bool{}
	// No list is longer than that of files none of which is given.
	room -= len(list(files, given))
	var b strings.Builder
	for _, file := range files {
		if said := sayFile(file); asked(file) && len(said) <= room {
			given[file.Path] = true
			room -= len(said)
			b.WriteString(said)
		}
	}
	return list(files, given), b.String()
}

// tellPaths is the result of read_kit for the files at the paths alone.
func tellPaths(kit found, paths []string, page int) (string, error) {
	at := map[string]kits.File{}
	for _, file := range kit.files {
		at[file.Path] = file
	}
	var files []kits.File
	var none []string
	for _, p := range paths {
		file, found := at[p]
		if !found {
			none = append(none, p)
			continue
		}
		files = append(files, file)
	}
	if len(files) == 0 {
		return "", fmt.Errorf("the kit %s holds no %s", kit.id, clip(strings.Join(none, ", ")))
	}
	head := fmt.Sprintf("The kit %s, %s.", kit.id, kit.what)
	if len(none) > 0 {
		head += " It holds no " + clip(strings.Join(none, ", ")) + "."
	}
	if len(files) == 1 {
		pages := pagesOf(files[0])
		if page = max(page, 1); page > len(pages) {
			return "", fmt.Errorf("%s has %d pages, not %d", files[0].Path, len(pages), page)
		}
		of := sayPath(files[0])
		if len(pages) > 1 {
			of += fmt.Sprintf(", page %d of %d", page, len(pages))
		}
		return head + "\n- " + of + section + of + "\n" + strings.TrimSuffix(pages[page-1], "\n"), nil
	}
	listed, contents := give(files, maxSaid-len(head)-2, func(kits.File) bool { return true })
	return head + "\n" + listed + contents, nil
}

// pagesOf are the pages of the file's text, each of whole lines, as many as fit in a result; a line
// longer than a page is cut. A file that is no text has one page, which says so.
func pagesOf(file kits.File) []string {
	const room = maxSaid - 4<<10
	text := textOf(file)
	var pages []string
	for len(text) > room {
		end := strings.LastIndexByte(text[:room], '\n') + 1
		if end == 0 {
			for end = room; text[end]&0xC0 == 0x80; end-- {
			}
		}
		pages, text = append(pages, text[:end]), text[end:]
	}
	return append(pages, text)
}

// contractOf is the contract, with what it says of the kits a course may take: the keys of the
// categories that are, since a key of the kit's own with their name would be another category by the
// same name, and the kits with an IDE a draft may begin from, by the size of their Dockerfile.
func contractOf(drafts *kits.Drafts) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(contract, "\n"))
	b.WriteString("\n\nThe categories of the kits of the list, by their ids, which a kit of the same category names alike:")
	seen := map[string]bool{}
	for _, kit := range drafts.Kits() {
		for _, category := range kit.Categories {
			if !seen[category.ID] {
				seen[category.ID] = true
				fmt.Fprintf(&b, "\n- %s: {en: %q, ru: %q}", category.ID, category.Name.En, category.Name.Ru)
			}
		}
	}
	served := slices.Clone(drafts.Kits())
	served = slices.DeleteFunc(served, func(kit kits.Kit) bool { return kit.Container.CodeServer == nil })
	slices.SortStableFunc(served, func(a, b kits.Kit) int { return len(a.Image.Dockerfile()) - len(b.Image.Dockerfile()) })
	if len(served) > 0 {
		b.WriteString("\n\nThe kits of the list with code-server, the least Dockerfile first:")
		for i, kit := range served {
			if i > 0 {
				b.WriteString(",")
			}
			fmt.Fprintf(&b, " %s %d bytes", kit.ID, len(kit.Image.Dockerfile()))
		}
		b.WriteString(".")
	}
	b.WriteString("\n")
	return b.String()
}

// first are the files a new kit starts from, in the order they are given.
var first = []string{"kit.yaml", "teacher.yaml", "prompt.md", "kit.svg", "image/Dockerfile"}

// inOrder are the files in the order they are given: first, then the rest of the image, then the
// example, and last the description of the environment, which read_kit gives by its path alone.
func inOrder(files []kits.File) []kits.File {
	rank := func(file kits.File) int {
		if at := slices.Index(first, file.Path); at >= 0 {
			return at
		}
		if file.Describes() {
			return len(first) + 2
		}
		if strings.HasPrefix(file.Path, "example/") {
			return len(first) + 1
		}
		return len(first)
	}
	files = slices.Clone(files)
	slices.SortStableFunc(files, func(a, b kits.File) int { return rank(a) - rank(b) })
	return files
}

// textOf is the content of the file as the model is given it.
func textOf(file kits.File) string {
	if !file.IsText() {
		return "[gradus: the file is no text in UTF-8]"
	}
	return string(file.Content)
}

func sayFile(file kits.File) string {
	return section + sayPath(file) + "\n" + strings.TrimSuffix(textOf(file), "\n")
}

func sayPath(file kits.File) string {
	return fmt.Sprintf("%s, %d bytes", file.Path, len(file.Content))
}

// list are the paths and the sizes of the files, one a line, and, if given is not nil, which of them
// follow; as many as fit in maxList, and how many more there are.
func list(files []kits.File, given map[string]bool) string {
	var b strings.Builder
	for i, file := range files {
		line := "- " + sayPath(file)
		if given != nil && !given[file.Path] {
			line += ", not given here"
		}
		if b.Len()+len(line) > maxList-100 {
			fmt.Fprintf(&b, "- and %d files more\n", len(files)-i)
			break
		}
		b.WriteString(line + "\n")
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func sizeOf(files []kits.File) string {
	size := 0
	for _, file := range files {
		size += len(file.Content)
	}
	return fmt.Sprintf("%d files, %d bytes", len(files), size)
}

// sayFaults says what gradus finds in the draft as a kit: every fault, or that there is none.
func sayFaults(draft kits.Own) string {
	if len(draft.Faults) == 0 {
		return "gradus reads it as a kit, with no fault."
	}
	var b strings.Builder
	b.WriteString("gradus cannot read it as a kit yet:")
	for i, fault := range draft.Faults {
		line := "\n- " + clip(fault.Error())
		if b.Len()+len(line) > maxList {
			fmt.Fprintf(&b, "\n- and %d faults more", len(draft.Faults)-i)
			break
		}
		b.WriteString(line)
	}
	return b.String()
}

// clip is the text, cut at maxFault bytes: a fault may quote a file.
func clip(text string) string {
	return cut(text, maxFault)
}

func cut(text string, at int) string {
	if len(text) <= at {
		return text
	}
	return strings.ToValidUTF8(text[:at], "") + "…"
}

// write is the result of write_kit, and whether nothing was done.
func write(drafts *kits.Drafts, in writeInput) (string, bool) {
	id, ok := drafts.ID(in.Kit)
	if !ok {
		return "Nothing is written: " + noID(in.Kit), true
	}
	change := kits.Change{From: in.From, Remove: in.Remove}
	for _, file := range in.Files {
		change.Files = append(change.Files, kits.File{Path: file.Path, Content: []byte(file.Content)})
	}
	for _, edit := range in.Edits {
		change.Edits = append(change.Edits, kits.Edit(edit))
	}
	done, err := drafts.Write(id, change)
	if errors.Is(err, kits.ErrCut) {
		return fmt.Sprintf("Of %s, %s. read_kit says what the draft holds now.", id, clip(err.Error())), true
	}
	if err != nil {
		return "Nothing is written: " + clip(err.Error()) + ".", true
	}
	var b strings.Builder
	did := done.Began != ""
	if did {
		fmt.Fprintf(&b, "The draft of %s began as a copy of the kit %s", id, done.Began)
		if len(done.Left) > 0 {
			fmt.Fprintf(&b, ", without %s, which describe that kit's environment", strings.Join(done.Left, " and "))
		}
		b.WriteString(".\n")
	}
	if done.Passed {
		b.WriteString("The draft was begun before, so from was passed over.\n")
	}
	for _, part := range []struct {
		done     string
		outcomes []kits.Outcome
	}{{"Removed", done.Removed}, {"Written", done.Wrote}, {"Edited", done.Edited}} {
		did = sayOutcomes(&b, part.done, part.outcomes) || did
	}
	if len(done.Draft.Files) == 0 {
		fmt.Fprintf(&b, "The draft of %s holds no file.", id)
		return b.String(), !did
	}
	fmt.Fprintf(&b, "The draft of %s holds %s:\n%s\n", id, sizeOf(done.Draft.Files), list(inOrder(done.Draft.Files), nil))
	if of, same := drafts.Same(done.Draft); len(same) > 0 {
		fmt.Fprintf(&b, "Byte for byte as in the kit %s: %s.\n", of, clip(strings.Join(same, ", ")))
	}
	b.WriteString(sayFaults(done.Draft))
	return b.String(), !did && len(in.Remove)+len(in.Files)+len(in.Edits) > 0
}

// noID says that the name the tutor gave is no id a draft may have.
func noID(name string) string {
	return fmt.Sprintf("%q is no id of a kit of the learner's own: own- and a name of lowercase Latin letters, digits "+
		"and hyphens, a letter first, 60 at most.", name)
}

// sayOutcomes says what became of the files of a part of a change, and whether any was done.
func sayOutcomes(b *strings.Builder, what string, outcomes []kits.Outcome) bool {
	var done []string
	refused := 0
	for _, outcome := range outcomes {
		if outcome.Refused == nil && !slices.Contains(done, outcome.Path) {
			done = append(done, outcome.Path)
		}
	}
	if len(done) > 0 {
		fmt.Fprintf(b, "%s: %s.\n", what, clip(strings.Join(done, ", ")))
	}
	for _, outcome := range outcomes {
		if outcome.Refused == nil {
			continue
		}
		if refused++; refused <= 20 {
			fmt.Fprintf(b, "Refused: %s: %s.\n", cut(outcome.Path, 200), cut(outcome.Refused.Error(), 400))
		}
	}
	if refused > 20 {
		fmt.Fprintf(b, "Refused: %d more.\n", refused-20)
	}
	return len(done) > 0
}
