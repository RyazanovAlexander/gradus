package kits

import (
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// The words of the reader's faults are its own, so a new version of it that says a fault in others is
// found here: the line and the words are then the reader's.
func TestAFaultOfTheYAMLIsSaidInTheWordsOfAKitsFile(t *testing.T) {
	kit := func(raw string) error { _, err := ReadKit([]byte(raw)); return err }
	list := func(raw string) error { _, err := ReadList([]byte(raw)); return err }
	for name, test := range map[string]struct {
		read   func(string) error
		raw    string
		en, ru string
	}{
		"a text for a list": {kit, "id: go\ncategories: one\n",
			"line 2: a list is expected here", "строка 2: здесь ожидается список"},
		"a list for a text": {kit, "id: [go]\n",
			"line 1: a text is expected here", "строка 1: здесь ожидается текст"},
		"a text for fields": {kit, "id: go\npurpose: |\n  a\n  b\n",
			"line 2: a set of fields, each a name and its value, is expected here", "строка 2: здесь ожидается набор полей, у каждого имя и значение"},
		"a text for the whole file": {kit, "a kit\n",
			"line 1: a set of fields", "строка 1: здесь ожидается набор полей"},
		"a number for true or false": {kit, "id: go\nci: 3\n",
			"line 2: true or false is expected here", "строка 2: здесь ожидается true или false"},
		"faults of the fields, each with its line": {list, "limit: soon\ncommands:\n  - run: go\nlimits: 3\n",
			"line 1: a time such as 2m or 30s is expected here; line 3: a list is expected here; line 4: there is no field limits here",
			"строка 1: здесь ожидается время, например 2m или 30s; строка 3: здесь ожидается список; строка 4: поля limits здесь не бывает"},
		"a field twice": {kit, "id: go\nname: Go\nid: rust\n",
			`line 3: the field "id" is given on line 1 already`, `строка 3: поле "id" уже есть на строке 1`},
		"nothing but a comment": {kit, "# a kit\n",
			"the file holds nothing", "в файле ничего нет"},
		"two documents": {list, "commands: []\n---\ncommands: []\n",
			"the file holds more than one document", "в файле больше одного документа"},
		"a colon in a value": {kit, "id: go\nname: Go: the language\n",
			"line 2: a colon where no field may begin", "строка 2: двоеточие там, где поле не может начаться"},
		"a colon in the first line": {kit, "name: Go: the language\n",
			"line 1: a colon", "строка 1: двоеточие"},
		"a tab": {kit, "id: go\npurpose:\n\ten: x\n",
			"line 3: a line may not begin with a tab", "строка 3: строка не может начинаться с табуляции"},
		"no colon": {kit, "id: go\nname\ntutor: x\n",
			"line 2: there is no colon", "строка 2: после имени поля нет двоеточия"},
		"no value": {kit, "id: go\nname: ]\n",
			"line 2: a value was expected here", "строка 2: здесь ожидалось значение"},
		"a quote not closed": {kit, "id: go\nname: \"Go\ntutor: x\n",
			"line 2: a quote opened here is not closed", "строка 2: кавычка, открытая здесь, не закрыта"},
		// The reader says the line the block begins on, counted from zero.
		"another indent": {kit, "# a kit\nid: go\npurpose:\n    en: x\n  ru: y\ntutor: x\n",
			"line 5: the line does not go on from those above it", "строка 5: строка не продолжает те, что выше"},
		"words after quotes": {kit, "id: go\npurpose:\n  ru: y\n  en: \"x\" y\n",
			"line 4: the line does not go on", "строка 4: строка не продолжает"},
		"a field in a list": {kit, "id: go\ncategories:\n  - id: a\n  id: b\n",
			"line 4: an item of the list above", "строка 4: здесь ожидался пункт списка"},
		"a list not closed": {kit, "id: go\nname: x\nhosts: [a, b\ntutor: x\n",
			"line 3: a bracket [ is not closed", "строка 3: скобка [ не закрыта"},
		"fields not closed": {kit, "id: go\nname: x\npurpose: {en: a\ntutor: x\n",
			"line 3: a bracket { is not closed", "строка 3: скобка { не закрыта"},
		"a fault said in the reader's words": {kit, "id: go\nname: \"\\d\"\n",
			"line 2: this is not YAML: found unknown escape character", "строка 2: это не YAML: found unknown escape character"},
		"one the reader gives no line of": {kit, "id: go\nname: \x01\n",
			"line 2: this is not YAML: control characters are not allowed", "строка 2: это не YAML: control characters are not allowed"},
	} {
		t.Run(name, func(t *testing.T) {
			err := test.read(test.raw)
			if err == nil {
				t.Fatal("the file is read")
			}
			if said := err.Error(); !strings.HasPrefix(said, test.en) || said != Said(err, language.English) {
				t.Errorf("in English: %q, want %q", said, test.en)
			}
			if said := Said(err, language.Russian); !strings.HasPrefix(said, test.ru) {
				t.Errorf("in Russian: %q, want %q", said, test.ru)
			}
			for _, word := range []string{"kits.", "[]", "!!", "unmarshal", "yaml:"} {
				if strings.Contains(err.Error(), word) {
					t.Errorf("%q says %s, a word of the reader's", err, word)
				}
			}
		})
	}
}
