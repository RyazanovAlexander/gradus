// Package theme holds the themes of the interface (DECISIONS.md, entry 24): dark, the one with none
// chosen, and light. A theme changes every screen of gradus and, with them, the IDE of a course's
// container and the colours of the code in the chat, which repeat the IDE's (entry 35).
package theme

import (
	"errors"
	"fmt"
)

// The themes of the interface, as the settings and <html data-theme> name them.
const (
	Dark  = "dark"
	Light = "light"
)

// ErrUnknown is a theme the interface does not have.
var ErrUnknown = errors.New("the interface is dark or light")

// Check refuses a theme the interface does not have, wrapping ErrUnknown.
func Check(theme string) error {
	if theme != Dark && theme != Light {
		return fmt.Errorf("%w, not %q", ErrUnknown, theme)
	}
	return nil
}
