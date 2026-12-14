package teacher

import (
	"bytes"
	_ "embed"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// Kits are the kits built into the binary, as the page of kits shows them (DECISIONS.md, entry
// 36): one today, Go, whose description is kit.yaml and whose picture is kit.svg. Read once, as the
// list of commands is; a description or a picture that cannot be read is a fault of gradus, found by
// its first test.
var Kits = func() []Kit {
	kit, err := ReadKit(rawKit)
	if err != nil {
		panic(fmt.Sprintf("kit.yaml: %v", err))
	}
	if err := ReadPicture(rawPicture); err != nil {
		panic(fmt.Sprintf("kit.svg: %v", err))
	}
	kit.Picture = rawPicture
	return []Kit{kit}
}()

//go:embed kit.yaml
var rawKit []byte

// rawPicture is the picture of the kit Go, drawn for gradus: the word Go, bold, in the blue of the
// language, in the system's font as the rest of the interface is.
//
//go:embed kit.svg
var rawPicture []byte

// Kit is a kit's description: the kit in its address, the name of its tile and of its page, what
// it is for, one line, and its description, a few sentences, these two in each language of the
// interface; and the picture of its tile, an SVG file of its own beside the description. It holds
// no version and no command: those are the image's and teacher.yaml's.
type Kit struct {
	ID          string         `yaml:"id"`
	Name        string         `yaml:"name"`
	Purpose     language.Words `yaml:"purpose"`
	Description language.Words `yaml:"description"`
	Picture     []byte         `yaml:"-"`
}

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

// kitID is the rule of a kit's id: lowercase Latin letters, digits and hyphens, a letter first.
var kitID = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// ReadKit reads a kit's description, strictly, as ReadList reads the list of commands: a field it
// does not know, a field missing or empty — the purpose or the description in either language
// among them —, an id of other characters, a name or a purpose of more than one line, or a second
// document after the kit's fails it.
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
	} {
		if strings.TrimSpace(field.value) == "" {
			return Kit{}, fmt.Errorf("the field %s is missing or empty", field.name)
		}
	}
	if !kitID.MatchString(kit.ID) {
		return Kit{}, fmt.Errorf("the id %q is not lowercase Latin letters, digits and hyphens, a letter first", kit.ID)
	}
	if strings.ContainsAny(kit.Name, "\r\n") {
		return Kit{}, errors.New("the name is more than one line")
	}
	if strings.ContainsAny(kit.Purpose.En, "\r\n") || strings.ContainsAny(kit.Purpose.Ru, "\r\n") {
		return Kit{}, errors.New("the purpose is more than one line")
	}
	return kit, nil
}
