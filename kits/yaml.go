package kits

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// yamlFault is a fault the reader of YAML finds in a file of a kit, said in the words of a kit's file and
// not in the reader's, which name types of Go: in English to the tutor and in the log, and to the learner,
// who may have written the file by hand, in the language of the interface (Said).
type yamlFault struct{ language.Words }

func (f *yamlFault) Error() string { return f.En }

// Said is why a kit cannot be read, err, as the learner is told it: a fault of the YAML of a file, which
// stands last in err after the name of the file, in the language lang of the interface, and any other in
// English, as gradus's errors are.
func Said(err error, lang string) string {
	said := err.Error()
	if fault := new(yamlFault); errors.As(err, &fault) {
		if before, found := strings.CutSuffix(said, fault.En); found {
			return before + fault.In(lang)
		}
	}
	return said
}

// readYAML reads the one document of a file of a kit into the value, strictly: a field the value does not
// have, or a second document, which would be dropped unread, fails it.
func readYAML(raw []byte, into any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(into); err != nil {
		return yamlFaultOf(raw, err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return &yamlFault{language.Words{En: "the file holds more than one document", Ru: "в файле больше одного документа"}}
	}
	return nil
}

// The faults the reader finds in the fields, by its words, each with its line: a value of another kind than
// the field's, a field the file does not have there, and one given twice.
var (
	otherKind    = regexp.MustCompile(`(?s)^line (\d+): cannot unmarshal .* into (\S+)$`)
	unknownField = regexp.MustCompile(`(?s)^line (\d+): field (.*) not found in type \S+$`)
	twice        = regexp.MustCompile(`(?s)^line (\d+): mapping key (".*") already defined at line (\d+)$`)
)

// kindOf is the kind of a value a field takes, by the name of the type of Go its value is read into.
func kindOf(name string) language.Words {
	switch {
	case name == "string":
		return language.Words{En: "a text", Ru: "текст"}
	case name == "bool":
		return language.Words{En: "true or false", Ru: "true или false"}
	case name == "time.Duration":
		return language.Words{En: "a time such as 2m or 30s", Ru: "время, например 2m или 30s"}
	case strings.HasPrefix(name, "[]"):
		return language.Words{En: "a list", Ru: "список"}
	}
	return language.Words{En: "a set of fields, each a name and its value,", Ru: "набор полей, у каждого имя и значение"}
}

// lineFrom is where the line of a fault of the syntax is taken from.
type lineFrom int

const (
	// lineSaid is the line the reader says, or, if it says none, the one lineFound is.
	lineSaid lineFrom = iota
	// lineAfter is the line after the one the reader says: it counts from zero here.
	lineAfter
	// lineFound is the first line the reader cannot go on from: it says the one the whole block begins on.
	lineFound
)

// syntax are the faults of the syntax of YAML that a file written by hand meets, by the reader's words;
// one that is not among them is said in the reader's words. The reader's lines are counted by its marks: a
// fault it finds in a character is on the line it says, one in the order of the parts on another.
var syntax = map[string]struct {
	at    lineFrom
	words language.Words
}{
	"mapping values are not allowed in this context": {lineSaid, language.Words{
		En: "a colon where no field may begin: the indent of the line is wrong, or its value holds a colon and needs quotes",
		Ru: "двоеточие там, где поле не может начаться: у строки не тот отступ, или в её значении есть двоеточие и нужны кавычки"}},
	"found character that cannot start any token": {lineSaid, language.Words{
		En: "a line may not begin with a tab, nor a value with this character: spaces are needed, or quotes",
		Ru: "строка не может начинаться с табуляции, а значение — с этого символа: нужны пробелы или кавычки"}},
	"could not find expected ':'": {lineSaid, language.Words{
		En: "there is no colon after the name of a field",
		Ru: "после имени поля нет двоеточия"}},
	"found unexpected end of stream": {lineSaid, language.Words{
		En: "a quote opened here is not closed",
		Ru: "кавычка, открытая здесь, не закрыта"}},
	"did not find expected key": {lineFound, language.Words{
		En: "the line does not go on from those above it: its indent is another, or something follows a value in quotes",
		Ru: "строка не продолжает те, что выше: у неё другой отступ, или после значения в кавычках что-то есть"}},
	"did not find expected '-' indicator": {lineFound, language.Words{
		En: "an item of the list above, begun with a hyphen, was expected here",
		Ru: "здесь ожидался пункт списка, начатого выше, — с дефисом"}},
	"did not find expected node content": {lineAfter, language.Words{
		En: "a value was expected here, or a bracket above is not closed",
		Ru: "здесь ожидалось значение, или скобка выше не закрыта"}},
	"did not find expected ',' or ']'": {lineAfter, language.Words{
		En: "a bracket [ is not closed, or a comma is missing",
		Ru: "скобка [ не закрыта, или не хватает запятой"}},
	"did not find expected ',' or '}'": {lineAfter, language.Words{
		En: "a bracket { is not closed, or a comma is missing",
		Ru: "скобка { не закрыта, или не хватает запятой"}},
}

// syntaxAt takes the words of a fault of the syntax apart: its line, if the reader says one, and the rest.
var syntaxAt = regexp.MustCompile(`(?s)^(?:yaml: )?(?:line (\d+): )?(.*)$`)

// yamlFaultOf is the fault the reader found in the file, raw, in the words of a kit's file.
func yamlFaultOf(raw []byte, err error) error {
	if errors.Is(err, io.EOF) {
		return &yamlFault{language.Words{En: "the file holds nothing", Ru: "в файле ничего нет"}}
	}
	if fields := new(yaml.TypeError); errors.As(err, &fields) {
		said := make([]language.Words, len(fields.Errors))
		for i, fault := range fields.Errors {
			said[i] = fieldFault(fault)
		}
		return &yamlFault{joined(said)}
	}
	parts := syntaxAt.FindStringSubmatch(err.Error())
	line, _ := strconv.Atoi(parts[1])
	fault, found := syntax[parts[2]]
	if !found {
		fault.words = language.Words{En: "this is not YAML: " + parts[2], Ru: "это не YAML: " + parts[2]}
	}
	switch {
	case fault.at == lineAfter:
		line++
	case fault.at == lineFound || line == 0:
		line = firstLine(raw, parts[2])
	}
	return &yamlFault{atLine(strconv.Itoa(line), fault.words)}
}

// fieldFault is a fault of a field in the words of a kit's file; one of other words is said as it is.
func fieldFault(fault string) language.Words {
	if parts := otherKind.FindStringSubmatch(fault); parts != nil {
		kind := kindOf(parts[2])
		return atLine(parts[1], language.Words{En: kind.En + " is expected here", Ru: "здесь ожидается " + kind.Ru})
	}
	if parts := unknownField.FindStringSubmatch(fault); parts != nil {
		return atLine(parts[1], language.Words{En: "there is no field " + parts[2] + " here", Ru: "поля " + parts[2] + " здесь не бывает"})
	}
	if parts := twice.FindStringSubmatch(fault); parts != nil {
		return atLine(parts[1], language.Words{
			En: fmt.Sprintf("the field %s is given on line %s already", parts[2], parts[3]),
			Ru: fmt.Sprintf("поле %s уже есть на строке %s", parts[2], parts[3]),
		})
	}
	return language.Words{En: fault, Ru: fault}
}

// firstLine is the number of the first line of the file with which the reader fails in these words: the
// beginning of a file that ends sooner, between two lines of a block, is YAML.
func firstLine(raw []byte, words string) int {
	lines := bytes.SplitAfter(raw, []byte("\n"))
	return 1 + sort.Search(len(lines)-1, func(i int) bool {
		err := yaml.Unmarshal(bytes.Join(lines[:i+1], nil), new(yaml.Node))
		return err != nil && strings.HasSuffix(err.Error(), words)
	})
}

// atLine are the words with the number of the line they are of before them.
func atLine(line string, words language.Words) language.Words {
	return language.Words{En: "line " + line + ": " + words.En, Ru: "строка " + line + ": " + words.Ru}
}

// joined are the faults in one line of words, one after another.
func joined(faults []language.Words) language.Words {
	var en, ru []string
	for _, fault := range faults {
		en, ru = append(en, fault.En), append(ru, fault.Ru)
	}
	return language.Words{En: strings.Join(en, "; "), Ru: strings.Join(ru, "; ")}
}
