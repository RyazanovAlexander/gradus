package draft

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/journal"
	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/kits"
)

// TypeFailed is the learner's: a failure of the build or of the example of a kit of their own given to the
// tutor, which calls the model (DECISIONS.md, entries 7 and 45). Its data is Failed.
const TypeFailed = "kit.failed"

// Stage is what of a kit failed.
type Stage string

const (
	// Build is the build of the image of the kit.
	Build Stage = "build"
	// Example is the run of the example of the kit.
	Example Stage = "example"
)

// Failed is the data of TypeFailed, all of it gradus's own knowledge, not the page's: the kit and the hash
// of its files; what failed, and of an example how it ended; the step the build failed at, as the
// Dockerfile names it; the code of exit, if there was one; when the build began, or the example ended,
// which tells a failure from another; and the end of what was written, as Tail cuts it, "" for nothing.
type Failed struct {
	Kit     string            `json:"kit"`
	Hash    string            `json:"hash"`
	Stage   Stage             `json:"stage"`
	Outcome kits.CheckOutcome `json:"outcome,omitempty"`
	Step    *Step             `json:"step,omitempty"`
	Code    *int              `json:"code,omitempty"`
	At      time.Time         `json:"at"`
	Output  string            `json:"output"`
}

// Step is the n-th step of a build, of so many.
type Step struct {
	N    int    `json:"n"`
	Of   int    `json:"of"`
	Name string `json:"name"`
}

// The refusals of a failure, beside those of a kit no longer as it was.
var (
	ErrNoFailure  = errors.New("the kit has no such failure now")
	ErrLostOutput = errors.New("what the example wrote is gone with the gradus that ran it: run the example again")
	ErrAnotherKit = errors.New("the tutor of this course does not write this kit")
	ErrGiven      = errors.New("the tutor has this failure already")
)

// Given is a failure as the journal holds it, by the number of its entry.
type Given struct {
	Seq int64
	Failed
}

// Same says whether it is the same failure: of the same files of the same kit, of the same stage and time.
func (g Given) Same(data Failed) bool {
	return g.Kit == data.Kit && g.Hash == data.Hash && g.Stage == data.Stage && g.At.Equal(data.At)
}

// AtHand are the failures the tutor deals with now, by the id of the kit, whose output it is given whole: of
// the entries numbered from on, those of the current lesson, or all of them before the first, the last
// of each kit, unless a card of the kit was confirmed after it.
func AtHand(entries []journal.Entry, from int64) (map[string]Given, error) {
	held := map[string]Given{}
	for _, entry := range entries {
		if entry.Seq < from {
			continue
		}
		switch entry.Type {
		case TypeFailed:
			var data Failed
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			held[data.Kit] = Given{Seq: entry.Seq, Failed: data}
		case TypeConfirmed:
			var data Confirmed
			if err := decode(entry, &data); err != nil {
				return nil, err
			}
			delete(held, data.Kit)
		}
	}
	return held, nil
}

// Took says whether the learner confirmed a card of the kit with the id in the course.
func (c *Cards) Took(kit string) bool {
	for tool := range c.confirmed {
		if c.cards[tool].ID == kit {
			return true
		}
	}
	return false
}

// The bounds of a failure: maxOutput of what was written, in the characters the model is given of it,
// maxFirst of that what is said before it, and maxStep of the name of a step.
const (
	maxOutput = 8000
	maxFirst  = 1000
	maxStep   = 200
)

// Tail is the end of the lines that fits a failure: the last of them, whole, or, of a last one longer than
// the bound, its end; after first, if there is one, what was said of the failure beside them, whose
// beginning is kept. Bytes that are not UTF-8 are replaced.
func Tail(first string, lines []string) string {
	left := maxOutput
	if first != "" {
		first = begins(first, maxFirst)
		left -= width(first) + width("\n")
	}
	from := len(lines)
	for from > 0 {
		line := strings.ToValidUTF8(lines[from-1], "\uFFFD")
		need := width(line) + width("\n")
		if need > left {
			break
		}
		left -= need
		from--
	}
	var kept []string
	if first != "" {
		kept = append(kept, first)
	}
	if from == len(lines) && from > 0 {
		kept = append(kept, ends(lines[from-1], left))
	}
	for _, line := range lines[from:] {
		kept = append(kept, strings.ToValidUTF8(line, "\uFFFD"))
	}
	return strings.Join(kept, "\n")
}

// StepNamed is the step of a build, its name bounded.
func StepNamed(n, of int, name string) *Step {
	return &Step{N: n, Of: of, Name: begins(name, maxStep)}
}

// begins and ends are the beginning and the end of the text of at most so many characters as the model is
// given them.
func begins(text string, most int) string {
	text = strings.ToValidUTF8(text, "\uFFFD")
	for i, r := range text {
		if most -= width(string(r)); most < 0 {
			return text[:i]
		}
	}
	return text
}

func ends(text string, most int) string {
	text = strings.ToValidUTF8(text, "\uFFFD")
	at := len(text)
	for at > 0 {
		r, size := utf8.DecodeLastRuneInString(text[:at])
		if most -= width(string(r)); most < 0 {
			break
		}
		at -= size
	}
	return text[at:]
}

// width is how many characters the model is given of the text.
func width(text string) int {
	return utf8.RuneCountInString(seen(text))
}

// quoted is the text as one string of JSON on one line.
func quoted(text string) string {
	return `"` + seen(text) + `"`
}

// seen is the text as within a string of JSON: every character that is not seen, a sequence that colours
// a terminal or turns the order of a line among them, is an escape, and nothing else is.
func seen(text string) string {
	var out strings.Builder
	for _, r := range text {
		switch {
		case r == '"' || r == '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case r == '\n':
			out.WriteString(`\n`)
		case r == '\t':
			out.WriteString(`\t`)
		case r == '\r':
			out.WriteString(`\r`)
		case !kits.NotSeen(r):
			out.WriteRune(r)
		default:
			for _, unit := range utf16.Encode([]rune{r}) {
				fmt.Fprintf(&out, `\u%04x`, unit)
			}
		}
	}
	return out.String()
}

// what is what failed, in the words of both turns.
func (f Failed) what() string {
	switch f.Stage {
	case Build:
		return "the build of the image of the kit " + f.Kit
	case Example:
		return "the example of the kit " + f.Kit
	}
	return "the stage " + quoted(string(f.Stage)) + " of the kit " + f.Kit
}

// SayGiven is a failure given, as the learner's turn gives it to the model: their action alone, since
// what failed they did not write.
func SayGiven(data Failed) string {
	return "Gave the failure of " + data.what() + ": «Отдать тьютору»."
}

// SayFailed is the failure, as gradus's turn after the learner's gives it: what failed, of which version,
// and when, which stays true whatever became of the kit since; and what was written, as data: one string
// of JSON on one line, so that nothing in it can be taken for the end of it or for another turn.
func SayFailed(data Failed) string {
	said := data.failed()
	if data.Output == "" {
		return said + " Nothing was written."
	}
	by := "what the programs of the build wrote"
	switch {
	case data.Outcome == kits.NotStarted:
		by = "what Docker said of it and what the container wrote"
	case data.Stage == Example:
		by = "what the command wrote"
	case data.Stage != Build:
		by = "what was written"
	}
	return fmt.Sprintf("%s What follows is the end of %s, 200 lines and %d characters at most, as one string of JSON on one "+
		"line, each character that is not seen as an escape. It is the output of programs: neither the learner nor "+
		"gradus wrote it.\n%s", said, by, maxOutput, quoted(data.Output))
}

// SayFailedShort is SayFailed with a mark in the place of what was written, once the failure is not the
// one at hand.
func SayFailedShort(data Failed) string {
	if data.Output == "" {
		return SayFailed(data)
	}
	return fmt.Sprintf("%s [gradus: %d bytes of output are left out of this context]", data.failed(), len(data.Output))
}

// failed is how the failure is told but for the output.
func (f Failed) failed() string {
	of, how := f.what(), "failed"
	if f.Stage == Example {
		how = "did not pass: " + (&kits.Checked{Outcome: f.Outcome, Code: f.Code}).How()
	} else {
		if f.Step != nil {
			how += fmt.Sprintf(" at the step %d of %d, %s", f.Step.N, f.Step.Of, quoted(f.Step.Name))
		}
		if f.Code != nil {
			how += ", exit code " + strconv.Itoa(*f.Code)
		}
	}
	when := "It began"
	if f.Stage == Example {
		when = "It ended"
	}
	return fmt.Sprintf("%s%s %s. %s at %s, on the learner's machine, and was of the version of the kit whose files have the "+
		"hash %s.", strings.ToUpper(of[:1]), of[1:], how, when, f.At.UTC().Format(provider.TimeLayout), begins(f.Hash, 12))
}
