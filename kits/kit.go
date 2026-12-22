package kits

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// Kit is a kit as gradus knows it. Its description, kit.yaml (DECISIONS.md, entries 36 and 41): the
// kit in its address, the name of its page and the text of its tile's picture, what it is for, one
// line, under that picture, and its description, a few sentences, these two in each language of the
// interface; its categories, one or more, by which the page of kits filters its tiles; what the
// tutor is told of it before the goal, so that it can choose it, a few sentences in English; its
// examples of courses, for its page; and, optional, the hosts the build of its image reaches — nil
// where the kit does not say, empty where it says there is none — and the facts of its build, for the card of a build, the names in English of the steps its Dockerfile
// names in Russian, what gradus needs to run its image, its container (container.go), and whether
// CI's stock runner builds its image (OnCI). Beside it, in the kit's folder: the picture of its
// tile, kit.svg; its part of the teacher's prompt, prompt.md; what the model may run, teacher.yaml;
// the folder of its image, with the description of its environment; and, in the repository's
// folder alone, not in the binary, its example.
type Kit struct {
	ID          string            `yaml:"id"`
	Name        string            `yaml:"name"`
	Purpose     language.Words    `yaml:"purpose"`
	Description language.Words    `yaml:"description"`
	Categories  []Category        `yaml:"categories"`
	Tutor       string            `yaml:"tutor"`
	Examples    []Example         `yaml:"examples"`
	Hosts       []Host            `yaml:"hosts"`
	Steps       map[string]string `yaml:"steps"`
	Build       Build             `yaml:"build"`
	Container   Container         `yaml:"container"`
	// CI is `ci` of kit.yaml, false for a kit whose image no stock runner of CI builds, which its
	// author checks by `just check` alone; absent, true. gradus does nothing with it: the tests with
	// Docker read it, by OnCI.
	CI          *bool       `yaml:"ci"`
	Picture     []byte      `yaml:"-"`
	Prompt      string      `yaml:"-"`
	Commands    List        `yaml:"-"`
	Environment Environment `yaml:"-"`
	Image       Image       `yaml:"-"`
	// Example are the files of the kit's example/, a lesson, which Commands.Example passes; nil
	// for a kit of the binary, which embeds no example.
	Example fs.FS `yaml:"-"`
	// Files are the files of the kit's folder, in the order of their paths: of a kit of the binary
	// without its example. The tutor begins another kit from them.
	Files []File `yaml:"-"`
	// Confirmed is, of a kit of the learner's own, the hash of its files that the learner confirmed
	// (DECISIONS.md, entry 45), of which this kit was made; "" for one not confirmed, which nothing
	// builds or runs (Usable), and for a kit of the binary, which needs no confirmation. The registry
	// alone sets it.
	Confirmed string `yaml:"-"`
	// Home is, of a kit of the learner's own confirmed, eight hex digits that name the folder of the
	// learner's own kits it lies in: with it the names in Docker of what is the kit's (package image) are
	// apart from those of a kit of the same id in another folder of courses. The registry alone sets it.
	Home string `yaml:"-"`
	// Checked is, of a kit of the learner's own confirmed, how its example ended when gradus ran it in a
	// container of the kit's image (DECISIONS.md, entry 45); nil while it has not. The registry alone
	// sets it.
	Checked *Checked `yaml:"-"`
}

// Usable says whether the kit may be built, run and told to the model: one of the binary, or one of
// the learner's own whose very files they confirmed.
func (k Kit) Usable() bool {
	return !k.Own() || k.Confirmed != ""
}

// Is says whether the two are one version of one kit: of the learner's own, of the same files; of the
// binary, which has one version while gradus runs, of the same id.
func (k Kit) Is(other Kit) bool {
	return k.ID == other.ID && k.Confirmed == other.Confirmed
}

// Category is a category of kits (DECISIONS.md, entry 41): its key, by which the categories of two
// kits are one and the page of kits names the one it shows in its address, and its name, one line
// in each language of the interface. gradus knows no category by its name: the filter of the page
// of kits is built from the categories of the kits.
type Category struct {
	ID   string         `yaml:"id"`
	Name language.Words `yaml:"name"`
}

// Example is an example of a course on a kit (DECISIONS.md, entry 41): its title, a short name; its
// level, in the kit's own words, since what a level is differs by subject; the request a course may
// start from, which the kit's page puts into the field of the start screen; and its topics, one or
// more — each in both languages of the interface, one line. They are words for the learner alone:
// the tutor is told none of them, and chooses the kit by the request, as by any.
type Example struct {
	Title   language.Words   `yaml:"title"`
	Level   language.Words   `yaml:"level"`
	Request language.Words   `yaml:"request"`
	Topics  []language.Words `yaml:"topics"`
}

// maxExamples is the most examples a kit has: as many as a row of its page holds.
const maxExamples = 3

// Host is what the build of a kit's image fetches from some hosts (DECISIONS.md, entries 35 and
// 41): what it is, in each language of the interface, and the hosts, by their names.
type Host struct {
	What  language.Words `yaml:"what" json:"what"`
	Hosts []string       `yaml:"hosts" json:"hosts"`
}

// StepIn is the name of a step of the kit's Dockerfile, as its mark names it, in the language of
// the interface: in Russian as it is, in English by the kit's steps, or as it is where the kit
// gives it no English name, as a name of programs and versions alone, the same in either language.
func (k Kit) StepIn(name, lang string) string {
	if lang == language.Russian {
		return name
	}
	if english, found := k.Steps[name]; found {
		return english
	}
	return name
}

// hostName is the rule of a host's name: lowercase Latin letters, digits and hyphens in labels
// joined by dots.
var hostName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// svgSpace is the namespace of SVG, which every element of a kit's picture is in.
const svgSpace = "http://www.w3.org/2000/svg"

// pictureElements are the elements a kit's picture may hold: shapes, text, groups and paint. None
// of them runs a script, holds a page of another language or loads a file: no script, style,
// foreignObject, image, a, use, animation or filter.
var pictureElements = map[string]bool{
	"svg": true, "g": true, "defs": true, "title": true, "desc": true,
	"path": true, "rect": true, "circle": true, "ellipse": true, "line": true, "polyline": true, "polygon": true,
	"text": true, "tspan": true,
	"linearGradient": true, "radialGradient": true, "stop": true, "clipPath": true, "mask": true,
}

// ReadPicture checks a kit's picture, strictly, as ReadKit checks its description: one element of
// SVG at its root, every element in SVG's namespace and of pictureElements, no attribute of a
// script, on*, no style attribute, and no reference to anything outside the picture — an href, or
// a url() in a value, that is not to an id of its own, "#…", a base of references, xml:base, or an
// escape of CSS, which could hide a url(). A file that is empty, not XML, holds a declaration of a
// document type, an instruction other than XML's declaration at its start, text outside its root
// or a second root fails it.
func ReadPicture(raw []byte) error {
	// A mark of the byte order, which an editor may write first, is no text of the file.
	decoder := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))))
	depth, roots, first := 0, 0, true
	for ; ; first = false {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		switch token := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				if roots++; roots > 1 {
					return errors.New("the file holds more than one root")
				}
				if token.Name.Local != "svg" {
					return fmt.Errorf("the root is %s, not svg", token.Name.Local)
				}
			}
			if err := checkPictureElement(token); err != nil {
				return err
			}
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(token)) > 0 {
				return errors.New("the file holds text outside its root")
			}
		case xml.Directive:
			return errors.New("the file declares a document type")
		case xml.ProcInst:
			if token.Target != "xml" || !first {
				return fmt.Errorf("the file holds the instruction %s, not as XML's declaration at its start", token.Target)
			}
		}
	}
	if roots == 0 {
		return errors.New("the file holds no svg")
	}
	return nil
}

// checkPictureElement checks an element of a kit's picture and its attributes.
func checkPictureElement(element xml.StartElement) error {
	name := element.Name
	if name.Space != svgSpace {
		return fmt.Errorf("the element %s is not in the namespace of SVG", name.Local)
	}
	if !pictureElements[name.Local] {
		return fmt.Errorf("the element %s is not one a picture may hold", name.Local)
	}
	for _, attribute := range element.Attr {
		local, value := strings.ToLower(attribute.Name.Local), strings.TrimSpace(attribute.Value)
		switch {
		case strings.HasPrefix(local, "on"):
			return fmt.Errorf("the element %s has the attribute of a script %s", name.Local, attribute.Name.Local)
		case local == "style":
			return fmt.Errorf("the element %s has a style attribute", name.Local)
		case local == "base":
			return fmt.Errorf("the element %s sets a base of its references", name.Local)
		case strings.Contains(value, `\`):
			// An escape of CSS, in a value read as CSS, could spell a url() the check below misses.
			return fmt.Errorf("the element %s has an escape in the value of %s", name.Local, attribute.Name.Local)
		case local == "href" && !strings.HasPrefix(value, "#"):
			return fmt.Errorf("the element %s refers to %q, outside the picture", name.Local, value)
		case outsideURL(value):
			return fmt.Errorf("the element %s refers to %q, outside the picture", name.Local, value)
		}
	}
	return nil
}

// outsideURL is whether a value holds a url() that is not to an id of the picture's own.
func outsideURL(value string) bool {
	rest := strings.ToLower(value)
	for {
		at := strings.Index(rest, "url(")
		if at < 0 {
			return false
		}
		rest = rest[at+len("url("):]
		if !strings.HasPrefix(strings.TrimLeft(rest, " \t\n'\""), "#") {
			return true
		}
	}
}

// kitID is the rule of a kit's id: lowercase Latin letters, digits and hyphens, a letter first, 64
// characters at most, the bound of the kit the draft of the goal names (internal/widget, draft_goal).
var kitID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// ReadKit reads a kit's description, strictly, as ReadList reads the list of commands: a field it
// does not know, a field missing or empty — the purpose or the description in either language, or
// what the tutor is told, among them —, an id of other characters, a name or a purpose of more than
// one line, categories that checkCategories refuses, examples that checkExamples refuses, hosts
// that checkHosts refuses, a step with a name empty or of more than one line, facts of the build
// that checkBuild refuses, a container that checkContainer refuses, or a second document after the
// kit's fails it.
func ReadKit(raw []byte) (Kit, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	var kit Kit
	if err := decoder.Decode(&kit); err != nil {
		return Kit{}, err
	}
	// One kit, one document: a second after it would be dropped unread.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return Kit{}, errors.New("the file holds more than one document")
	}
	for _, field := range []struct{ name, value string }{
		{"id", kit.ID}, {"name", kit.Name},
		{"purpose.en", kit.Purpose.En}, {"purpose.ru", kit.Purpose.Ru},
		{"description.en", kit.Description.En}, {"description.ru", kit.Description.Ru},
		{"tutor", kit.Tutor},
	} {
		if strings.TrimSpace(field.value) == "" {
			return Kit{}, fmt.Errorf("the field %s is missing or empty", field.name)
		}
	}
	if !kitID.MatchString(kit.ID) {
		return Kit{}, fmt.Errorf("the id %q is not lowercase Latin letters, digits and hyphens, a letter first, 64 at most", kit.ID)
	}
	if strings.ContainsAny(kit.Name, "\r\n") {
		return Kit{}, errors.New("the name is more than one line")
	}
	if strings.ContainsAny(kit.Purpose.En, "\r\n") || strings.ContainsAny(kit.Purpose.Ru, "\r\n") {
		return Kit{}, errors.New("the purpose is more than one line")
	}
	if err := checkCategories(kit.Categories); err != nil {
		return Kit{}, err
	}
	if err := checkExamples(kit.Examples); err != nil {
		return Kit{}, err
	}
	if err := checkHosts(kit.Hosts); err != nil {
		return Kit{}, err
	}
	for name, english := range kit.Steps {
		if line(name) == "" || line(english) == "" {
			return Kit{}, fmt.Errorf("the step %q is named %q: each name is one line, not empty", name, english)
		}
	}
	if err := checkBuild(kit.Build); err != nil {
		return Kit{}, err
	}
	if err := checkContainer(kit.Container); err != nil {
		return Kit{}, fmt.Errorf("the container: %w", err)
	}
	return kit, nil
}

// checkCategories checks the categories of a kit: at least one, each with a key of the rule of a
// kit's id and a name of one line in both languages, and no key twice.
func checkCategories(categories []Category) error {
	if len(categories) == 0 {
		return errors.New("the field categories is missing or empty")
	}
	seen := map[string]bool{}
	for i, category := range categories {
		if !kitID.MatchString(category.ID) {
			return fmt.Errorf("the category %d: the id %q is not lowercase Latin letters, digits and hyphens, a letter first, 64 at most", i+1, category.ID)
		}
		if line(category.Name.En) == "" || line(category.Name.Ru) == "" {
			return fmt.Errorf("the category %s: its name is missing, empty or more than one line in a language", category.ID)
		}
		if seen[category.ID] {
			return fmt.Errorf("the category %s is named twice", category.ID)
		}
		seen[category.ID] = true
	}
	return nil
}

// checkExamples checks the examples of courses on a kit: one to maxExamples, each with its title,
// its level, its request and at least one topic, every word of them one line in both languages.
func checkExamples(examples []Example) error {
	if len(examples) == 0 {
		return errors.New("the field examples is missing or empty")
	}
	if len(examples) > maxExamples {
		return fmt.Errorf("the kit has %d examples, more than %d", len(examples), maxExamples)
	}
	for i, example := range examples {
		if len(example.Topics) == 0 {
			return fmt.Errorf("the example %d: the field topics is missing or empty", i+1)
		}
		names := []string{"title", "level", "request"}
		words := []language.Words{example.Title, example.Level, example.Request}
		for j, topic := range example.Topics {
			names = append(names, fmt.Sprintf("topic %d", j+1))
			words = append(words, topic)
		}
		for j, word := range words {
			if line(word.En) == "" || line(word.Ru) == "" {
				return fmt.Errorf("the example %d: its %s is missing, empty or more than one line in a language", i+1, names[j])
			}
		}
	}
	return nil
}

// checkHosts checks the hosts of a kit's build: each what it is in both languages, one line each,
// and at least one host, each a name of a host.
func checkHosts(hosts []Host) error {
	for i, host := range hosts {
		if line(host.What.En) == "" || line(host.What.Ru) == "" {
			return fmt.Errorf("the hosts %d: what is fetched is missing, empty or more than one line in a language", i+1)
		}
		if len(host.Hosts) == 0 {
			return fmt.Errorf("the hosts %d, %s: there is no host", i+1, host.What.En)
		}
		for _, name := range host.Hosts {
			if !hostName.MatchString(name) {
				return fmt.Errorf("the hosts %d, %s: %q is not the name of a host", i+1, host.What.En, name)
			}
		}
	}
	return nil
}

// line is the text, trimmed, if it is one line, and "" if it is more.
func line(text string) string {
	if strings.ContainsAny(text, "\r\n") {
		return ""
	}
	return strings.TrimSpace(text)
}

// OnCI reports whether CI's stock runner builds the kit's image and passes its example
// (DECISIONS.md, entry 41): true but for a kit whose kit.yaml says `ci: false`, an image built in
// more time or memory than the runner has, which its author checks by `just check` on a machine
// that has them.
func (kit Kit) OnCI() bool {
	return kit.CI == nil || *kit.CI
}
