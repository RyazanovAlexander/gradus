package kits_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The images of a retired kit are removed from the learner's disk: none may be of a kit the binary has, of
// the learner's own, or of the tests, and none is there twice.
func TestARetiredKitIsNoneThereIs(t *testing.T) {
	there := kits.IDs(kittest.Kits(t))
	for i, id := range kits.Retired {
		switch {
		case slices.Contains(there, id):
			t.Errorf("the kit %s is retired, and is there", id)
		case (kits.Kit{ID: id}).Own() || id == "" || strings.ToLower(id) != id:
			t.Errorf("%q is no id of a kit of the binary", id)
		case slices.Contains(kits.Retired[:i], id):
			t.Errorf("the kit %s is retired twice", id)
		}
	}
}
