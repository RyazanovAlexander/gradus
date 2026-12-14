package language

import (
	"errors"
	"strings"
	"testing"
)

func TestTheInterfaceIsInEnglishAndRussian(t *testing.T) {
	for _, language := range []string{English, Russian} {
		if err := Check(language); err != nil {
			t.Errorf("Check %q says %v", language, err)
		}
	}
	for _, language := range []string{"", "de", "EN", "ru-RU"} {
		if err := Check(language); !errors.Is(err, ErrUnknown) || !strings.Contains(err.Error(), `"`+language+`"`) {
			t.Errorf("Check %q says %v", language, err)
		}
	}
}

func TestWordsAreInTheLanguageOrInEnglish(t *testing.T) {
	said := Words{En: "Saved", Ru: "Сохранено"}
	for language, want := range map[string]string{English: "Saved", Russian: "Сохранено", "de": "Saved", "": "Saved"} {
		if got := said.In(language); got != want {
			t.Errorf("In %q is %q, want %q", language, got, want)
		}
	}
}
