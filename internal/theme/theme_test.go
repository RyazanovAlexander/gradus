package theme

import (
	"errors"
	"testing"
)

func TestTheInterfaceIsDarkOrLight(t *testing.T) {
	for _, known := range []string{Dark, Light} {
		if err := Check(known); err != nil {
			t.Errorf("Check(%q) is %v", known, err)
		}
	}
	for _, unknown := range []string{"", "Dark", "system", "light "} {
		if err := Check(unknown); !errors.Is(err, ErrUnknown) {
			t.Errorf("Check(%q) is %v, want ErrUnknown", unknown, err)
		}
	}
}
