package draft

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/anthropic"
	"github.com/RyazanovAlexander/gradus/kits"
)

// bench is a course that writes kits, beside the learner's own kits.
type bench struct {
	t      *testing.T
	course string
	own    string
}

func newBench(t *testing.T) bench {
	t.Helper()
	courses := t.TempDir()
	course := filepath.Join(courses, "2026-12-22-100000-abcd")
	if err := os.Mkdir(course, 0o700); err != nil {
		t.Fatal(err)
	}
	return bench{t, course, kits.OwnFolder(courses)}
}

func (b bench) registry() *kits.Registry { return kits.NewRegistry(kittest.Kits(b.t), b.own) }

func (b bench) drafts() *kits.Drafts { return kits.NewDrafts(b.course, b.registry().Now()) }

// call is a call of the tool as the model makes it, on the kits as they are.
func (b bench) call(name string, input any) (string, bool) {
	b.t.Helper()
	raw, err := json.Marshal(input)
	if err != nil {
		b.t.Fatal(err)
	}
	tools := Tools(b.drafts())
	at := slices.IndexFunc(tools, func(tool provider.Tool) bool { return tool.Name == name })
	if at < 0 {
		b.t.Fatalf("there is no tool %s", name)
	}
	text, failed := tools[at].Run(b.t.Context(), raw)
	if len(text) > maxSaid {
		b.t.Errorf("%s gave %d bytes, more than %d", name, len(text), maxSaid)
	}
	return text, failed
}

type in = map[string]any

func files(pairs ...string) []in {
	var out []in
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, in{"path": pairs[i], "content": pairs[i+1]})
	}
	return out
}

func holds(t *testing.T, text string, all ...string) {
	t.Helper()
	for _, want := range all {
		if !strings.Contains(text, want) {
			t.Errorf("the result does not say %q:\n%s", want, text)
		}
	}
}

func holdsNone(t *testing.T, text string, all ...string) {
	t.Helper()
	for _, no := range all {
		if strings.Contains(text, no) {
			t.Errorf("the result says %q:\n%s", no, text)
		}
	}
}

// The kinds of the two samples of the contract: its kit.yaml and its teacher.yaml are read as a kit's.
func TestTheContractsSamplesAreRead(t *testing.T) {
	from := func(start, end string) []byte {
		t.Helper()
		_, rest, found := strings.Cut(contract, "\n"+start)
		body, _, ended := strings.Cut(rest, end)
		if !found || !ended {
			t.Fatalf("the contract holds no sample from %q to %q", start, end)
		}
		return []byte(start + body)
	}
	kit, err := kits.ReadKit(from("id: haskell", "\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	if kit.ID != "haskell" || kit.Container.CodeServer == nil || len(kit.Container.Tmpfs) != 2 || len(kit.Steps) != 1 || kit.Build.Disk.En == "" || len(kit.Hosts) != 1 {
		t.Errorf("the sample is %+v", kit)
	}
	sample := from("limit: 1m", "A kit that runs nothing")
	list, err := kits.ReadList(sample)
	if err != nil || len(list.Commands) != 1 || !list.Commands[0].Paths || list.Commands[0].Reads {
		t.Errorf("the sample of the commands: %+v, %v", list, err)
	}
	// The word of a command that only reads, which the sample's does not, is read as the contract writes it.
	const reads = "reads: true"
	holds(t, contract, reads+", optional, says that a command only")
	list, err = kits.ReadList([]byte(strings.Replace(string(sample), "paths: true", "paths: true\n    "+reads, 1)))
	if err != nil || !list.Commands[0].Reads {
		t.Errorf("the sample with %s: %+v, %v", reads, list, err)
	}
}

// The contract and the descriptions are facts (DECISIONS.md, entry 38), and short enough to be given
// whole: Claude Code cuts a description at 4,096 characters.
func TestTheToolsSayFacts(t *testing.T) {
	prohibition := regexp.MustCompile(`(?i)\b(do not|don['’]t|never|must not|should not|shouldn['’]t|avoid|write nothing)\b`)
	for name, text := range map[string]string{"the contract": contract, ReadName: readDescription, WriteName: writeDescription, ShowName: showDescription} {
		if found := prohibition.FindString(text); found != "" {
			t.Errorf("%s says %q", name, found)
		}
	}
	for _, text := range []string{readDescription, writeDescription, showDescription} {
		if len(text) > 1500 {
			t.Errorf("a description is %d bytes", len(text))
		}
	}
	// The bounds of an answer are those of the one adapter that names any.
	holds(t, writeDescription, fmt.Sprintf("through Anthropic's API is cut at %d,000 tokens", anthropic.MaxTokens/1000))
	holds(t, writeDescription, fmt.Sprintf("through another server of its format at %d,000", anthropic.OtherMaxTokens/1000))
	if len(contract) > 8<<10 {
		t.Errorf("the contract is %d bytes", len(contract))
	}
	holds(t, readDescription, fmt.Sprintf("as many as fit in %d KB", maxSaid>>10))
}

// What the contract says of the bounds is what a draft past them is told.
func TestTheContractSaysTheBounds(t *testing.T) {
	holds(t, contract, "200 files and 1 MB in all, 256 KB a file, 64 KB each of the four at the top", "2000 characters at most", "limit is 4m at most")
	b := newBench(t)
	text, _ := b.call(WriteName, in{"kit": "own-x", "files": files("kit.svg", strings.Repeat("x", 64<<10+1), "image/x", strings.Repeat("x", 256<<10))})
	holds(t, text, "more than 64 KB")
	text, failed := b.call(WriteName, in{"kit": "own-x", "files": files("image/a", strings.Repeat("x", 256<<10), "image/b", strings.Repeat("x", 256<<10),
		"image/c", strings.Repeat("x", 256<<10), "image/d", strings.Repeat("x", 256<<10), "image/e", "x")})
	if !failed {
		t.Errorf("a draft past 1 MB gave %q", text)
	}
	holds(t, text, "Nothing is written", "more than 1024 KB")
}

func TestReadKitGivesTheContractAndTheFiles(t *testing.T) {
	b := newBench(t)
	text, failed := b.call(ReadName, in{})
	if failed {
		t.Fatalf("the contract: %s", text)
	}
	holds(t, text, contract[:200], `- languages: {en: "Programming languages", ru: "Языки программирования"}`, "- arithmetic: ", "with code-server, the least Dockerfile first: system-design ")

	text, failed = b.call(ReadName, in{"kit": kittest.ID})
	if failed {
		t.Fatalf("the kit: %s", text)
	}
	holds(t, text, "The kit abacus, a kit of the list, without its example: ", "\n=== THE CONTRACT", "\n=== kit.yaml, ", "\nid: abacus\n", "\n=== image/Dockerfile, ",
		"\n- image/README.md, ", "bytes, not given here")
	holdsNone(t, text, "\n=== image/README")
	order := []int{strings.Index(text, "\n=== THE CONTRACT"), strings.Index(text, "\n=== kit.yaml"), strings.Index(text, "\n=== teacher.yaml"),
		strings.Index(text, "\n=== prompt.md"), strings.Index(text, "\n=== kit.svg"), strings.Index(text, "\n=== image/Dockerfile"), strings.Index(text, "\n=== image/beads.txt")}
	if !slices.IsSorted(order) {
		t.Errorf("the files are in the order %v", order)
	}

	// By their paths alone, with no contract.
	text, failed = b.call(ReadName, in{"kit": kittest.ID, "paths": []string{"image/README.md", "prompt.md", "none"}})
	if failed {
		t.Fatalf("the paths: %s", text)
	}
	holds(t, text, "It holds no none.", "\n=== image/README.md, ", "\n=== prompt.md, ")
	holdsNone(t, text, "CONTRACT")

	for _, refused := range []struct {
		input in
		want  string
	}{
		{in{"kit": "nothing"}, `there is no kit "nothing" in the list, and no draft of it in this course`},
		{in{"kit": kittest.ID, "paths": []string{"none"}}, "the kit abacus holds no none"},
		{in{"paths": []string{"kit.yaml"}}, "no kit is named"},
		{in{"kit": kittest.ID, "page": 2}, "page names a page of one file"},
		{in{"kit": kittest.ID, "paths": []string{"kit.yaml"}, "page": 2}, "kit.yaml has 1 pages, not 2"},
		{in{"kits": "x"}, "kits"},
	} {
		if text, failed := b.call(ReadName, refused.input); !failed || !strings.HasPrefix(text, "Nothing is read: ") || !strings.Contains(text, refused.want) {
			t.Errorf("%v gave %q, %v", refused.input, text, failed)
		}
	}
}

// Every kit of the binary is told within the bound of a result, with its description, its commands and its
// picture, and the Go kit, which a kit with an IDE may begin from, with every file but the description of its
// environment; each file of any can be read whole, by its pages.
func TestEveryKitCanBeReadWhole(t *testing.T) {
	b := newBench(t)
	for _, kit := range kittest.Kits(t) {
		text, failed := b.call(ReadName, in{"kit": kit.ID})
		if failed {
			t.Fatalf("%s: %s", kit.ID, text)
		}
		holds(t, text, "\n=== kit.yaml, ", "\n=== teacher.yaml, ", "\n=== kit.svg, ")
		if kit.ID == "go" {
			for _, file := range kit.Files {
				if !file.Describes() {
					holds(t, text, "\n=== "+file.Path+", ")
				}
			}
		}
		for _, file := range kit.Files {
			if !file.IsText() {
				continue
			}
			var whole strings.Builder
			for page := 1; ; page++ {
				text, failed := b.call(ReadName, in{"kit": kit.ID, "paths": []string{file.Path}, "page": page})
				if failed {
					break
				}
				_, body, _ := strings.Cut(text, section)
				_, body, _ = strings.Cut(body, "\n")
				if page > 1 {
					whole.WriteString("\n")
				}
				whole.WriteString(body)
			}
			if whole.String() != strings.TrimSuffix(string(file.Content), "\n") {
				t.Errorf("%s of %s is not read whole", file.Path, kit.ID)
			}
		}
	}
}

func TestALongLineAndABinaryFileAreRead(t *testing.T) {
	b := newBench(t)
	if text, failed := b.call(WriteName, in{"kit": "own-x", "files": files("image/line", strings.Repeat("я", 40<<10))}); failed {
		t.Fatal(text)
	}
	if err := os.WriteFile(filepath.Join(b.course, "kits", "x", "image", "raw"), []byte{0, 1, 2}, 0o600); err != nil {
		t.Fatal(err)
	}
	n := 0
	for page := 1; page <= 3; page++ {
		text, failed := b.call(ReadName, in{"kit": "x", "paths": []string{"image/line"}, "page": page})
		if failed || strings.Contains(text, "\uFFFD") {
			t.Fatalf("the page %d: %v", page, failed)
		}
		n += strings.Count(text, "я")
	}
	if n != 40<<10 {
		t.Errorf("the pages hold %d letters", n)
	}
	text, _ := b.call(ReadName, in{"kit": "own-x", "paths": []string{"image/raw"}})
	holds(t, text, "image/raw, 3 bytes\n[gradus: the file is no text in UTF-8]")
}

// The model writes a kit from another, is told every fault and mends them.
func TestWriteKitSaysWhatIsDoneAndEveryFault(t *testing.T) {
	b := newBench(t)
	text, failed := b.call(WriteName, in{"kit": "own-haskell", "from": "go", "files": files("prompt.md", " ", "Makefile", "x"),
		"edits": []in{{"path": "teacher.yaml", "old": "limit:", "new": "limits:"}, {"path": "kit.yaml", "old": "nowhere", "new": ""}}})
	if failed {
		t.Fatalf("the first write: %s", text)
	}
	holds(t, text, "The draft of own-haskell began as a copy of the kit go, without image/README.html and image/README.ru.html, which describe that kit's environment.",
		"Written: prompt.md.", "Edited: teacher.yaml.", "Refused: Makefile: the top of a kit's folder holds ", "Refused: kit.yaml: the file holds the old text 0 times",
		"Byte for byte as in the kit go: ", "gradus cannot read it as a kit yet:", "\n- prompt.md: the prompt is blank", "\n- teacher.yaml: ", "\n- there is no folder example")

	text, _ = b.call(ReadName, in{"kit": "haskell"})
	holds(t, text, "The kit own-haskell, the draft of this course: ", "gradus cannot read it as a kit yet:", "\n- there is no folder example", "\n=== kit.yaml, ", "\nid: haskell\n")

	text, failed = b.call(WriteName, in{"kit": "own-haskell", "files": files("prompt.md", "Haskell.", "example/main.go", "package main"),
		"edits": []in{{"path": "teacher.yaml", "old": "limits:", "new": "limit:"}}})
	if failed {
		t.Fatalf("the second write: %s", text)
	}
	holds(t, text, "Written: prompt.md, example/main.go.", "gradus reads it as a kit, with no fault.")

	for _, refused := range []struct {
		input in
		want  string
	}{
		{in{"kit": "go", "files": files("prompt.md", "x")}, `"go" is no id of a kit of the learner's own`},
		{in{"kit": "own-other", "from": "nothing"}, `there is no such kit`},
		{in{"kit": "own-other", "files": files("x", "x")}, "Refused: x: the top of a kit's folder holds "},
		{in{"kit": "own-haskell", "remove": []string{"none"}}, "Refused: none: the draft holds no such file."},
		{in{"kit": "own-haskell", "files": []in{{"path": "kit.yaml"}}}, "content"},
	} {
		if text, failed := b.call(WriteName, refused.input); !failed || !strings.Contains(text, refused.want) {
			t.Errorf("%v gave %q, %v", refused.input, text, failed)
		}
	}
}

// A write that fails on the way has changed some of the files, and the tutor is told so, not that nothing
// is written.
func TestAWriteCutShortIsSaid(t *testing.T) {
	b := newBench(t)
	b.call(WriteName, in{"kit": "own-x", "files": files("image/dir/x", "x", "prompt.md", "x")})
	// A folder the draft no longer needs stays for a file gradus passes over, and no file takes its name.
	if err := os.WriteFile(filepath.Join(b.course, "kits", "x", "image", "dir", ".DS_Store"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	text, failed := b.call(WriteName, in{"kit": "own-x", "remove": []string{"image/dir/x"}, "files": files("image/dir", "x")})
	if !failed || !strings.HasPrefix(text, "Of own-x, the draft could not be written whole, and some of its files may be changed: ") {
		t.Errorf("a write cut short gave %q, %v", text, failed)
	}
	holds(t, text, "read_kit says what the draft holds now.")
	text, _ = b.call(ReadName, in{"kit": "own-x"})
	holds(t, text, "the draft of this course: 1 files")
	holdsNone(t, text, "image/dir/x")
}

// A result keeps its bound whatever the change: two hundred files of long paths, each refused or not.
func TestTheResultsKeepTheirBound(t *testing.T) {
	b := newBench(t)
	for part := range 4 {
		var good, bad []string
		for i := range 25 {
			name := fmt.Sprintf("%d-%d-%s", part, i, strings.Repeat("я", 100))
			good = append(good, "image/"+name, "x")
			bad = append(bad, name, "x")
		}
		text, failed := b.call(WriteName, in{"kit": "own-x", "files": files(append(good, bad...)...)})
		if failed {
			t.Fatal(text)
		}
		holds(t, text, "\nRefused: 5 more.")
	}
	text, _ := b.call(ReadName, in{"kit": "own-x"})
	holds(t, text, " files more")
}

// No word of a kit of the learner's own that they did not confirm is in a result of the tools
// (DECISIONS.md, entry 45): not its files, nor why it cannot be read, nor the key and the name of a
// category of its own, nor that a draft is as it is; confirmed, the kit is read as any other.
func TestNothingIsToldOfAKitNotConfirmed(t *testing.T) {
	const word = "Zebra"
	b := newBench(t)
	kittest.PutOwn(t, b.own, "haskell")
	put := func(path, old, new string) {
		t.Helper()
		at := filepath.Join(b.own, "haskell", path)
		content, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		changed := strings.ReplaceAll(string(content), old, new)
		if changed == string(content) {
			t.Fatalf("%s holds no %q", path, old)
		}
		if err := os.WriteFile(at, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put("kit.yaml", "name: Abacus\n", "name: "+word+"\n")
	put("kit.yaml", "id: arithmetic\n    name: {en: Arithmetic, ru: Арифметика}", "id: zebras\n    name: {en: Zebras, ru: Zebra}")
	put("prompt.md", "\n", " "+word+"\n")
	shared, err := os.ReadFile(filepath.Join(b.own, "haskell", "prompt.md"))
	if err != nil {
		t.Fatal(err)
	}
	all := func() string {
		t.Helper()
		var said strings.Builder
		for _, c := range []struct {
			name  string
			input in
		}{
			{ReadName, in{}}, {ReadName, in{"kit": "own-haskell"}}, {ReadName, in{"kit": "haskell"}}, {ReadName, in{"kit": "own-haskell", "paths": []string{"kit.yaml"}}},
			{WriteName, in{"kit": "own-other", "from": "own-haskell"}}, {WriteName, in{"kit": "own-other", "from": "haskell"}},
			// A draft that holds the very bytes of the kit, by chance or not.
			{WriteName, in{"kit": "own-other", "files": files("prompt.md", string(shared))}},
			{WriteName, in{"kit": "own-haskell", "files": files("example/x", "x")}}, {ShowName, in{"kit": "own-haskell"}}, {ShowName, in{"kit": "own-other"}}, {ReadName, in{"kit": "own-other", "paths": []string{"example/none"}}},
		} {
			text, _ := b.call(c.name, c.input)
			said.WriteString(text + "\n")
		}
		said.WriteString(Say(b.drafts().All()))
		if err := os.RemoveAll(filepath.Join(b.course, "kits")); err != nil {
			t.Fatal(err)
		}
		return said.String()
	}
	lower := func(text string) string { return strings.ToLower(text) }
	if said := all(); strings.Contains(lower(said), "zebra") || strings.Contains(said, "as in the kit own-haskell") {
		t.Errorf("not confirmed, the tools say:\n%s", said)
	}
	own, _ := b.registry().Now().OwnKit("own-haskell")
	if _, err := b.registry().Confirm(own.ID, own.Hash); err != nil {
		t.Fatal(err)
	}
	if said := all(); !strings.Contains(said, "- zebras: ") || !strings.Contains(said, "name: "+word) || !strings.Contains(said, "Byte for byte as in the kit own-haskell: ") {
		t.Errorf("confirmed, the tools say:\n%s", said)
	}
	put("kit.yaml", "name: "+word+"\n", "name: "+word+"\n"+word+": 1\n")
	if own, _ := b.registry().Now().OwnKit("own-haskell"); own.Err == nil || !strings.Contains(own.Err.Error(), word) {
		t.Fatalf("the reason quotes no word of the kit: %v", own.Err)
	}
	if said := all(); strings.Contains(lower(said), "zebra") {
		t.Errorf("not read, the tools say:\n%s", said)
	}
}

func TestLaterCallsAreGivenNoContents(t *testing.T) {
	const input = `{"kit":"own-x","from":"go","remove":["a"],"files":[{"path":"prompt.md","content":"SECRET <я>"}],"edits":[{"path":"kit.yaml","old":"SECRET","new":""}]}`
	mark := func(n int) string {
		return fmt.Sprintf("[gradus: %d bytes are left out of this context; read_kit gives the files as they are now]", n)
	}
	want := `{"edits":[{"new":"` + mark(0) + `","old":"` + mark(6) + `","path":"kit.yaml"}],"files":[{"content":"` + mark(11) + `","path":"prompt.md"}],"from":"go","kit":"own-x","remove":["a"]}`
	if got := string(ShortInput(WriteName, json.RawMessage(input))); got != want {
		t.Errorf("the input is\n%s\nwant\n%s", got, want)
	}
	if got := string(Words(WriteName, json.RawMessage(input))); got != `{"edits":[{"path":"kit.yaml"}],"files":[{"path":"prompt.md"}],"from":"go","kit":"own-x","remove":["a"]}` {
		t.Errorf("the words are %s", got)
	}
	// An input that was refused may be of any shape, and is left out all the same.
	for _, odd := range []string{`{"files":"SECRET"}`, `{"files":[{"path":1,"content":{"a":"SECRET"}}]}`, `["SECRET"]`, `{"edits":["SECRET"]}`} {
		for _, short := range []json.RawMessage{ShortInput(WriteName, json.RawMessage(odd)), Words(WriteName, json.RawMessage(odd))} {
			if strings.Contains(string(short), "SECRET") || !json.Valid(short) {
				t.Errorf("%s is given as %s", odd, short)
			}
		}
	}
	if got := string(ShortInput(ReadName, json.RawMessage(`{"kit":"go"}`))); got != `{"kit":"go"}` {
		t.Errorf("the input of read_kit is %s", got)
	}

	b := newBench(t)
	text, _ := b.call(ReadName, in{"kit": kittest.ID})
	short := ShortResult(ReadName, text)
	holds(t, short, "The kit abacus, ", "- kit.yaml, ", "- image/README.md, ", "bytes are left out of this context")
	holdsNone(t, short, "CONTRACT", "id: abacus")
	if ShortResult(WriteName, text) != text || ShortResult(ReadName, "Nothing is read: x.") != "Nothing is read: x." {
		t.Error("a result with no contents is changed")
	}
}

func TestTheDraftsAreSaid(t *testing.T) {
	b := newBench(t)
	if said := Say(b.drafts().All()); said != "" {
		t.Errorf("with none: %q", said)
	}
	b.call(WriteName, in{"kit": "own-a", "from": kittest.ID})
	b.call(WriteName, in{"kit": "own-b", "files": files("prompt.md", "x")})
	b.call(WriteName, in{"kit": "own-c", "files": files("prompt.md", "x")})
	if err := os.Symlink("prompt.md", filepath.Join(b.course, "kits", "c", "kit.yaml")); err != nil {
		t.Fatal(err)
	}
	want := regexp.MustCompile(`^The course holds a draft of the kit own-a, 8 files, \d+ bytes: gradus reads it as a kit\.
The course holds a draft of the kit own-b, 1 files, 1 bytes: gradus finds 5 faults in it as a kit, which read_kit says\.
The course holds a draft of the kit own-c, 0 files, 0 bytes: gradus cannot read its folder: kit\.yaml is a link, and gradus follows none\.$`)
	if said := Say(b.drafts().All()); !want.MatchString(said) {
		t.Errorf("the drafts are said as %q", said)
	}
	for _, name := range []string{ReadName, WriteName} {
		if text, failed := b.call(name, in{"kit": "own-c"}); !failed || !strings.Contains(text, "the draft") || !strings.Contains(text, "is a link") {
			t.Errorf("%s of a draft that cannot be read gave %q", name, text)
		}
	}
}
