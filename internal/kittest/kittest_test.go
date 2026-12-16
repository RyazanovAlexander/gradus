package kittest

import (
	"slices"
	"testing"

	"github.com/RyazanovAlexander/gradus/kits"
)

func TestTheKitsAreTheBinarysAndTheTests(t *testing.T) {
	all := Kits(t)
	if len(all) != len(kits.Builtin)+1 {
		t.Fatalf("the kits are %d, want those of the binary and one more", len(all))
	}
	if !slices.IsSortedFunc(all, func(a, b kits.Kit) int {
		if a.ID < b.ID {
			return -1
		}
		return 1
	}) {
		t.Error("the kits are not in the order of their ids")
	}
	if !slices.ContainsFunc(all, func(kit kits.Kit) bool { return kit.ID == ID }) {
		t.Errorf("there is no kit %s", ID)
	}
}

// The kits with their examples are the same kits, each with the files of its example.
func TestTheExamplesAreOfTheSameKits(t *testing.T) {
	examples := Examples(t)
	if !slices.Equal(kits.IDs(examples), kits.IDs(Kits(t))) {
		t.Fatalf("the kits with examples are %v, want %v", kits.IDs(examples), kits.IDs(Kits(t)))
	}
	for _, kit := range examples {
		if kit.Example == nil {
			t.Errorf("the kit %s has no example", kit.ID)
		}
	}
}
