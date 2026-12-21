package kittest

import (
	"slices"
	"strings"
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

// The reference is a kit of the binary that runs go test, chosen by what it runs.
func TestTheReferenceRunsGoTest(t *testing.T) {
	kit := Reference(t)
	if kit.ID == ID || kit.Commands.Allow([]string{"go", "test", "-race", "."}) != nil {
		t.Errorf("the reference is %s", kit.ID)
	}
}

func TestTheKitsChosen(t *testing.T) {
	ids := []string{"abacus", "go", "lean", "rattle"}
	for _, test := range []struct {
		named string
		set   bool
		want  []string
	}{
		{"", false, []string{"abacus", "go"}},
		{"", true, []string{"abacus"}},
		{"lean", true, []string{"abacus", "lean"}},
		{" lean  rattle\n", true, []string{"abacus", "lean", "rattle"}},
		{"go", true, []string{"abacus", "go"}},
		{"abacus", true, []string{"abacus"}},
	} {
		var got []string
		for _, id := range ids {
			chosen, err := choose(id, test.named, test.set, "go", ids)
			if err != nil {
				t.Fatalf("%q, %v: %v", test.named, test.set, err)
			}
			if chosen {
				got = append(got, id)
			}
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%q, set %v: chosen %v, want %v", test.named, test.set, got, test.want)
		}
	}
	if _, err := choose("go", "lean leen", true, "go", ids); err == nil || !strings.Contains(err.Error(), `"leen", which is no kit`) {
		t.Errorf("a name of no kit gave %v", err)
	}
}

// Chosen reads the variable: unset, the reference alone of the kits of the binary.
func TestChosenReadsTheVariable(t *testing.T) {
	reference := Reference(t)
	t.Setenv(Variable, "")
	if Chosen(t, reference) {
		t.Error("the reference is chosen by a variable that names no kit")
	}
	t.Setenv(Variable, reference.ID)
	if !Chosen(t, reference) {
		t.Error("the reference is not chosen by a variable that names it")
	}
}

func TestSkipOffCI(t *testing.T) {
	off := false
	for _, test := range []struct {
		ci   string
		kit  kits.Kit
		skip bool
	}{
		{"true", kits.Kit{ID: "a"}, false},
		{"true", kits.Kit{ID: "a", CI: &off}, true},
		{"", kits.Kit{ID: "a", CI: &off}, false},
		{"false", kits.Kit{ID: "a", CI: &off}, false},
	} {
		t.Setenv("CI", test.ci)
		var skipped bool
		t.Run("", func(t *testing.T) {
			defer func() { skipped = t.Skipped() }()
			SkipOffCI(t, test.kit)
		})
		if skipped != test.skip {
			t.Errorf("CI=%q, on CI %v: skipped %v, want %v", test.ci, test.kit.OnCI(), skipped, test.skip)
		}
	}
}

// SkipUnlessChosen skips a kit not chosen and runs one chosen.
func TestSkipUnlessChosen(t *testing.T) {
	t.Setenv("CI", "")
	t.Setenv(Variable, "")
	for _, test := range []struct {
		kit  kits.Kit
		skip bool
	}{{Reference(t), true}, {kits.Kit{ID: ID}, false}} {
		var skipped bool
		t.Run(test.kit.ID, func(t *testing.T) {
			defer func() { skipped = t.Skipped() }()
			SkipUnlessChosen(t, test.kit)
		})
		if skipped != test.skip {
			t.Errorf("%s: skipped %v, want %v", test.kit.ID, skipped, test.skip)
		}
	}
}
