// Package language holds the languages of the interface (DECISIONS.md, entry 24): English, the one
// with none chosen, and Russian. They change the interface and the words of the server the learner
// reads — a refusal of the page of the settings, a kit's description, the names of the steps of its
// image —, never the tutor's, who answers in the learner's own.
package language

import (
	"errors"
	"fmt"
)

// The languages of the interface, as the settings and <html lang> name them.
const (
	English = "en"
	Russian = "ru"
)

// ErrUnknown is a language the interface is not in.
var ErrUnknown = errors.New("the interface is in en or ru")

// Check refuses a language the interface is not in, wrapping ErrUnknown.
func Check(language string) error {
	if language != English && language != Russian {
		return fmt.Errorf("%w, not %q", ErrUnknown, language)
	}
	return nil
}

// Words is a text the learner reads, in each language of the interface; in a file of gradus's own,
// a map of the two:
//
//	purpose:
//	  en: Go courses: the tutor checks your solutions by running them.
//	  ru: the same, in Russian
type Words struct {
	En string `yaml:"en" json:"en"`
	Ru string `yaml:"ru" json:"ru"`
}

// In is the text in the language: Russian in Russian, English in any other.
func (w Words) In(language string) string {
	if language == Russian {
		return w.Ru
	}
	return w.En
}
