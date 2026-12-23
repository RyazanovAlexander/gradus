package workspace

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// Seen is what the tutor has last seen of the files of the workspace (DECISIONS.md, entry 38): of each
// file the version it wrote, read or was given with the learner's check, by the hash of the whole
// file, so that write_file replaces no other. A file read in pages is seen once every page of one
// version is read. A call begins with what the journal holds of the open lesson, whose calls and
// checks its context gives whole, and adds what it does itself. It is not safe to use from several
// goroutines: State guards the one it is given.
type Seen struct {
	files map[string]sight
}

// sight is a version of a file as the tutor saw it: its hash, how many pages it has and those read.
type sight struct {
	sum   string
	pages int
	read  map[int]bool
}

// whole says whether every page of the version is read.
func (s sight) whole() bool {
	return s.pages > 0 && len(s.read) == s.pages
}

// NewSeen is a tutor who has seen no file.
func NewSeen() *Seen {
	return &Seen{files: map[string]sight{}}
}

// Given is a file the tutor was given whole, its path counted from the workspace.
func (s *Seen) Given(path, text string) {
	s.page(path, sumOf([]byte(text)), 1, 1)
}

// Called is a call of a tool of an earlier call of the model, with its input, and its result, which
// did not fail: a file written, or a page read, which the first line of the result names. Any other
// tool, or a result of no such line, an earlier gradus's, shows nothing.
func (s *Seen) Called(name string, input json.RawMessage, result string) {
	switch name {
	case WriteName:
		var in writeInput
		if json.Unmarshal(input, &in) == nil {
			s.Given(in.Path, in.Content)
		}
	case ReadName:
		var in readInput
		m := pageHead.FindStringSubmatch(result)
		if m == nil || json.Unmarshal(input, &in) != nil {
			return
		}
		page, err := strconv.Atoi(m[2])
		if err != nil {
			return
		}
		if pages, err := strconv.Atoi(m[3]); err == nil {
			s.page(in.Path, m[1], page, pages)
		}
	}
}

// page keeps that a page of the version of the file is read: of another version than the one seen
// before, it is the first page of it read; of one seen whole, by a write or a check too, which have no
// pages, it takes nothing away.
func (s *Seen) page(path, sum string, page, pages int) {
	key := keyOf(path)
	seen := s.files[key]
	if seen.sum == sum && seen.whole() {
		return
	}
	if seen.sum != sum || seen.pages != pages {
		seen = sight{sum: sum, pages: pages, read: map[int]bool{}}
	}
	seen.read[page] = true
	s.files[key] = seen
}

// changed says whether the tutor saw another version of the file than the one of the hash.
func (s *Seen) changed(path, sum string) bool {
	seen, ok := s.files[keyOf(path)]
	return ok && seen.sum != sum
}

// check is nil if the tutor has seen the whole of the version of the file at path that data is, else
// why not, and what read_file gives.
func (s *Seen) check(path string, data []byte) error {
	seen, ok := s.files[keyOf(path)]
	switch {
	case !ok:
		return fmt.Errorf("%q is there already, and you have not seen what it holds, which read_file gives", path)
	case seen.sum != sumOf(data):
		return fmt.Errorf("%q has changed since you last saw it, and stays as it is; read_file gives it as it is now", path)
	case !seen.whole():
		var left []string
		for page := 1; page <= seen.pages; page++ {
			if !seen.read[page] {
				left = append(left, strconv.Itoa(page))
			}
		}
		return fmt.Errorf("a write replaces the whole of %q, of whose %d pages you have not seen %s, which read_file gives", path, seen.pages, strings.Join(left, ", "))
	}
	return nil
}

// keyOf is the path of a file as Seen keeps it: one for every way to write it.
func keyOf(path string) string {
	return filepath.ToSlash(filepath.Clean(filepath.FromSlash(path)))
}

// sumOf is the hash of a file as read_file says it: the start of its sha256, enough to tell the
// versions of a file apart.
func sumOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:6])
}

// pageRoom is how many bytes as JSON a page of a file has at most: the rest of a result an engine
// gives whole is for its first line, which holds the path.
const pageRoom = provider.ResultLimit - 4_000

// pageHead reads the first line of a result of read_file, as sayPage writes it: the hash, the page and
// how many there are.
var pageHead = regexp.MustCompile(`^"(?:[^"\\\n]|\\.)*", \d+ bytes, sha256 ([0-9a-f]{12}), page (\d+) of (\d+)[;:]`)

// sayPage is the result of read_file: a line of gradus's — the file, its size, the hash of the whole of
// it, the page, how much of the file is left after it, and whether the pages read before are of another
// version —, and the page.
func sayPage(path string, size int, sum string, page int, pages []string, changed bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%q, %d bytes, sha256 %s, page %d of %d", filepath.ToSlash(path), size, sum, page, len(pages))
	left := 0
	for _, later := range pages[page:] {
		left += len(later)
	}
	if left > 0 {
		fmt.Fprintf(&b, "; %d bytes are left, from page %d", left, page+1)
	}
	if changed {
		b.WriteString("; the file has changed since you last saw it, its other pages too")
	}
	b.WriteString(":\n" + pages[page-1])
	return b.String()
}
