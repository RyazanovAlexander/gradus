package tutor

import (
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/finish"
)

// The finish reads the end of a call by the name the tutor writes it with.
func TestTheFinishNamesTheEndOfACallAsTheTutorDoes(t *testing.T) {
	if finish.TypeCallEnded != TypeCallEnded {
		t.Errorf("finish reads %q, the tutor writes %q", finish.TypeCallEnded, TypeCallEnded)
	}
}
