package workspace

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// in is an input of a tool, for a test.
type in = map[string]any

// holds wants the file of the workspace to hold the text.
func (c course) holds(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(filepath.Join(c.workspace, filepath.FromSlash(path))); err != nil || string(got) != want {
		t.Errorf("%s holds %.80q, %v, want %.80q", path, got, err, want)
	}
}

// done calls a tool and wants it not refused; it gives the result.
func (c course) done(t *testing.T, name string, input any) string {
	t.Helper()
	text, failed := c.call(t, name, input)
	if failed {
		t.Fatalf("%s: %s", name, text)
	}
	return text
}

// page is the page of a result of read_file, after its first line.
func page(t *testing.T, result string) string {
	t.Helper()
	head, text, ok := strings.Cut(result, "\n")
	if !ok || !pageHead.MatchString(head) {
		t.Fatalf("the first line is %q", head)
	}
	return text
}

// TestAWriteKeepsTheLearnersEdits: what the learner saved between the tutor's read_file and its
// write_file stays, and the tutor is told to read the file again; read again, it is written.
func TestAWriteKeepsTheLearnersEdits(t *testing.T) {
	c := newCourse(t, "lesson-1")
	const path = "lesson-1/main.go"
	write(t, filepath.Join(c.workspace, path), "package main\n")
	c.done(t, ReadName, in{"path": path})
	write(t, filepath.Join(c.workspace, path), "package main\n\n// The learner's.\n")

	const why = "has changed since you last saw it, and stays as it is; read_file gives it as it is now"
	c.refused(t, WriteName, in{"path": path, "content": "package tutor\n"}, why)
	c.refused(t, WriteName, in{"path": path, "content": "package tutor\n"}, why)
	c.holds(t, path, "package main\n\n// The learner's.\n")

	c.done(t, ReadName, in{"path": path})
	c.done(t, WriteName, in{"path": path, "content": "package tutor\n\n// The learner's.\n"})
	c.holds(t, path, "package tutor\n\n// The learner's.\n")

	// The tutor's own file, edited by the learner since.
	write(t, filepath.Join(c.workspace, path), "package learner\n")
	c.refused(t, WriteName, in{"path": path, "content": "x"}, why)
	c.holds(t, path, "package learner\n")
}

// TestAWriteNeedsNoReading: a file the tutor wrote it writes again with no read_file between, however
// its path is written; and of a file it has not seen, one that is empty or holds what is written
// already is written, since nothing of it is lost.
func TestAWriteNeedsNoReading(t *testing.T) {
	c := newCourse(t, "lesson-1")
	for _, write := range []in{
		{"path": "lesson-1/main.go", "content": "package blank\n"},
		{"path": "lesson-1/./main.go", "content": "package solved\n"},
		{"path": "lesson-1/sub/../main.go", "content": "package blank\n"},
	} {
		c.done(t, WriteName, write)
	}
	c.holds(t, "lesson-1/main.go", "package blank\n")

	write(t, filepath.Join(c.workspace, "lesson-1", "empty.go"), "")
	c.done(t, WriteName, in{"path": "lesson-1/empty.go", "content": "x"})
	write(t, filepath.Join(c.workspace, "lesson-1", "same.go"), "same")
	c.done(t, WriteName, in{"path": "lesson-1/same.go", "content": "same"})
	c.done(t, WriteName, in{"path": "lesson-1/same.go", "content": "other"})
	c.holds(t, "lesson-1/same.go", "other")
}

func TestAWriteOverWhatTheTutorHasNotSeen(t *testing.T) {
	c := newCourse(t, "lesson-1")
	for name, content := range map[string]string{"notes.md": "mine", "binary": "\x7fELF\x00", "large": strings.Repeat("x", ReadLimit+1)} {
		write(t, filepath.Join(c.workspace, "lesson-1", name), content)
	}
	for name, why := range map[string]string{
		"notes.md": "is there already, and you have not seen what it holds, which read_file gives",
		"binary":   "is there already, is not text, which read_file reads, and stays as it is until the learner removes it",
		"large":    "is there already, with more than the 65536 bytes read_file reads, and stays as it is until the learner removes it",
	} {
		c.refused(t, WriteName, in{"path": "lesson-1/" + name, "content": "x"}, why)
	}
	c.holds(t, "lesson-1/notes.md", "mine")
}

// long is a text of n bytes, of numbered lines, so that no two of its pages are alike.
func long(n int) string {
	var b strings.Builder
	for i := 0; b.Len() < n; i++ {
		b.WriteString("\tline " + strconv.Itoa(i) + " of the file, no other like it\n")
	}
	return b.String()[:n]
}

// TestReadALongFile: a file longer than an engine gives whole comes in pages, which put together are
// the file; each says what is left, and each result is one an engine gives whole.
func TestReadALongFile(t *testing.T) {
	c := newCourse(t, "lesson-1")
	for name, text := range map[string]string{
		"code.go":        long(60_000),
		"слова.md":       strings.Repeat("Строка о гонках данных.\n", 1500)[:60_000],
		"one-line.txt":   strings.Repeat("x", ReadLimit),
		"quotes.json":    strings.Repeat(`{"id":"a","x":1},`, 3800),
		"escapes.ndjson": strings.Repeat(`"\"\\"`+"\n", ReadLimit/7),
	} {
		path := "lesson-1/" + name
		write(t, filepath.Join(c.workspace, path), text)
		var got strings.Builder
		for n := 1; got.Len() < len(text); n++ {
			said := c.done(t, ReadName, in{"path": path, "page": n})
			if size := jsonSize(t, said); size > provider.ResultLimit {
				t.Errorf("%s: the page %d has %d bytes as JSON", name, n, size)
			}
			part := page(t, said)
			if part == "" {
				t.Fatalf("%s: the page %d is empty", name, n)
			}
			got.WriteString(part)
			head, _, _ := strings.Cut(said, "\n")
			left := len(text) - got.Len()
			if want := "; " + strconv.Itoa(left) + " bytes are left, from page " + strconv.Itoa(n+1); strings.Contains(head, want) != (left > 0) || strings.Contains(head, "left") != (left > 0) {
				t.Errorf("%s: with %d bytes left the page %d says %q", name, left, n, head)
			}
			if left == 0 {
				c.refused(t, ReadName, in{"path": path, "page": n + 1}, "has "+strconv.Itoa(n)+" pages, and no page "+strconv.Itoa(n+1))
			}
		}
		if got.String() != text {
			t.Errorf("%s: the pages are not the file", name)
		}
		c.done(t, WriteName, in{"path": path, "content": "short"})
	}
	c.refused(t, ReadName, in{"path": "lesson-1/code.go", "page": 0}, "page")
	c.refused(t, ReadName, in{"path": "lesson-1/code.go", "page": 1.5}, "page")
}

// jsonSize is how many bytes the text takes as JSON, as an engine writes it.
func jsonSize(t *testing.T, text string) int {
	t.Helper()
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(text); err != nil {
		t.Fatal(err)
	}
	return b.Len()
}

// TestAWriteOverAFileReadInPart: a write replaces a file whole, so it waits for every page of one
// version of the file; a file that changed between two pages is another version, which its page says.
func TestAWriteOverAFileReadInPart(t *testing.T) {
	c := newCourse(t, "lesson-1")
	const path = "lesson-1/long.go"
	text := long(60_000)
	write(t, filepath.Join(c.workspace, path), text)

	c.done(t, ReadName, in{"path": path})
	c.done(t, ReadName, in{"path": path, "page": 1})
	c.refused(t, WriteName, in{"path": path, "content": "x"}, "of whose 2 pages you have not seen 2, which read_file gives")

	edited := "// The learner's.\n" + text[:len(text)-100]
	write(t, filepath.Join(c.workspace, path), edited)
	if head, _, _ := strings.Cut(c.done(t, ReadName, in{"path": path, "page": 2}), "\n"); !strings.HasSuffix(head, "; the file has changed since you last saw it, its other pages too:") {
		t.Errorf("a page of a file changed since the first says %q", head)
	}
	c.refused(t, WriteName, in{"path": path, "content": "x"}, "of whose 2 pages you have not seen 1, which")
	c.holds(t, path, edited)
	c.done(t, ReadName, in{"path": path, "page": 1})
	c.done(t, WriteName, in{"path": path, "content": "x"})
	c.holds(t, path, "x")
}

// TestSeenBefore: what earlier calls wrote and read, and a check gave, as Seen is told of it, is seen
// by the tools of the next call; a result of an earlier gradus's, with no line of its own, is not.
func TestSeenBefore(t *testing.T) {
	c := newCourse(t, "lesson-1")
	text := long(60_000)
	files := map[string]string{"wrote.go": "wrote", "given.go": "given", "read.go": text, "part.go": text, "old.go": "old"}
	for name, content := range files {
		write(t, filepath.Join(c.workspace, "lesson-1", name), content)
	}
	seen := NewSeen()
	called := func(name string, input in, result string) {
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		seen.Called(name, raw, result)
	}
	called(WriteName, in{"path": "lesson-1/wrote.go", "content": "wrote"}, "")
	seen.Given("lesson-1/given.go", "given")
	for _, n := range []int{2, 1} {
		read := in{"path": "lesson-1/./read.go", "page": n}
		called(ReadName, read, c.done(t, ReadName, read))
	}
	part := in{"path": "lesson-1/part.go"}
	called(ReadName, part, c.done(t, ReadName, part))
	called(ReadName, in{"path": "lesson-1/old.go"}, "old")
	called(RunName, in{"command": []string{"go"}, "dir": "lesson-1"}, "Run run-0: go exited with code 0, with no output.")
	seen.Called(ReadName, json.RawMessage(`[]`), `"x", 1 bytes, sha256 000000000000, page 1 of 1:`)
	seen.Called(WriteName, json.RawMessage(`[]`), "")

	next := New(Env{Workspace: c.workspace, Lesson: func() string { return "lesson-1" }, Seen: seen})
	c.tools = map[string]provider.Tool{}
	for _, tool := range next.Tools() {
		c.tools[tool.Name] = tool
	}
	for _, name := range []string{"wrote.go", "given.go", "read.go"} {
		c.done(t, WriteName, in{"path": "lesson-1/" + name, "content": "next"})
	}
	c.refused(t, WriteName, in{"path": "lesson-1/part.go", "content": "next"}, "you have not seen 2,")
	c.refused(t, WriteName, in{"path": "lesson-1/old.go", "content": "next"}, "you have not seen what it holds")
	// The page left, read by this call, makes the file seen.
	c.done(t, ReadName, in{"path": "lesson-1/part.go", "page": 2})
	c.done(t, WriteName, in{"path": "lesson-1/part.go", "content": "next"})
}

// TestAPageOfAFileSeenWholeForgetsNothing: a long file the tutor wrote, or was given with a check, is seen
// whole still once it reads a page of it again; one the learner changed meanwhile is not.
func TestAPageOfAFileSeenWholeForgetsNothing(t *testing.T) {
	c := newCourse(t, "lesson-1")
	text := long(60_000)
	path := "lesson-1/long.go"
	c.done(t, WriteName, in{"path": path, "content": text})
	c.done(t, ReadName, in{"path": path, "page": 2})
	c.done(t, WriteName, in{"path": path, "content": "next"})
	c.holds(t, path, "next")

	c.done(t, WriteName, in{"path": path, "content": text})
	write(t, filepath.Join(c.workspace, path), text+"// The learner's.\n")
	c.done(t, ReadName, in{"path": path, "page": 2})
	c.refused(t, WriteName, in{"path": path, "content": "next"}, "you have not seen 1,")
}

// TestTheFirstLineOfAPageIsReadBack: whatever the file is named, the line names the page to Seen.
func TestTheFirstLineOfAPageIsReadBack(t *testing.T) {
	for _, path := range []string{"a.go", `quote".go`, `back\slash`, "line\nbreak", "урок, 1 bytes, sha256 000000000000, page 9 of 9:"} {
		said := sayPage(path, 7, "0123456789ab", 1, []string{"abcd", "efg"}, true)
		if m := pageHead.FindStringSubmatch(said); m == nil || m[1] != "0123456789ab" || m[2] != "1" || m[3] != "2" {
			t.Errorf("%q: %q in %q", path, m, said)
		}
	}
}
