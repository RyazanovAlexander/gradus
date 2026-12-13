package teacher

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Kits are the kits built into the binary, as the page of kits shows them (DECISIONS.md, entry
// 36): one today, Go, whose description is kit.yaml. Read once, as the list of commands is; a
// description that cannot be read is a fault of gradus, found by its first test.
var Kits = func() []Kit {
	kit, err := ReadKit(rawKit)
	if err != nil {
		panic(fmt.Sprintf("kit.yaml: %v", err))
	}
	return []Kit{kit}
}()

//go:embed kit.yaml
var rawKit []byte

// Kit is a kit's description: the kit in its address, the name of its tile and of its page, what
// it is for, one line, and its description, a few sentences. It holds no version and no command:
// those are the image's and teacher.yaml's.
type Kit struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Purpose     string `yaml:"purpose"`
	Description string `yaml:"description"`
}

// kitID is the rule of a kit's id: lowercase Latin letters, digits and hyphens, a letter first.
var kitID = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// ReadKit reads a kit's description, strictly, as ReadList reads the list of commands: a field it
// does not know, a field missing or empty, an id of other characters, a name or a purpose of more
// than one line, or a second document after the kit's fails it.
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
		{"id", kit.ID}, {"name", kit.Name}, {"purpose", kit.Purpose}, {"description", kit.Description},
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
	if strings.ContainsAny(kit.Purpose, "\r\n") {
		return Kit{}, errors.New("the purpose is more than one line")
	}
	return kit, nil
}
