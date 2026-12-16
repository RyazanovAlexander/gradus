package kits

import (
	"strings"
	"testing"
)

// Until a course records its kit, the binary has one, which every course takes.
func TestEveryCourseTakesTheOneKitOfTheBinary(t *testing.T) {
	if len(Builtin) != 1 {
		t.Fatalf("the binary has %d kits, and a course does not name its own", len(Builtin))
	}
	if Only().ID != Builtin[0].ID {
		t.Errorf("the kit of a course is %s, want %s", Only().ID, Builtin[0].ID)
	}
	saved := Builtin
	t.Cleanup(func() { Builtin = saved })
	Builtin = append([]Kit{{ID: "another"}}, saved...)
	defer func() {
		if r, _ := recover().(string); !strings.Contains(r, "the binary has 2 kits") {
			t.Errorf("a binary of two kits gave %v", r)
		}
	}()
	Only()
}
