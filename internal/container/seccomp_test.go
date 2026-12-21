package container

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"
)

// The profile of Docker's repository at the commit pinned, byte for byte (DECISIONS.md, entry 44).
const (
	dockerProfileSize   = 18182
	dockerProfileSHA256 = "3320527d4568265ac97a077609b1bfd4cfd0d789eeb9239b7e094b1526675406"
)

// TestTheProfileIsDockersAtTheCommitPinned holds the embedded file to Docker's default profile of
// seccomp at the commit of moby/profiles pinned, by its size and its sha256.
func TestTheProfileIsDockersAtTheCommitPinned(t *testing.T) {
	sum := sha256.Sum256(dockerProfile)
	if len(dockerProfile) != dockerProfileSize || hex.EncodeToString(sum[:]) != dockerProfileSHA256 {
		t.Errorf("seccomp/default.json is %d bytes of sha256 %x, want moby/profiles' at the commit pinned: %d bytes, %s",
			len(dockerProfile), sum, dockerProfileSize, dockerProfileSHA256)
	}
}

// TestTheProfileIsDockersAndOneRule: gradus's profile is Docker's, every part as Docker has it and
// every rule of Docker's in its place, and one rule more, last, which allows unshare, setns and
// clone with no condition on their arguments or on the capabilities; clone3 and mount are left as
// Docker has them.
func TestTheProfileIsDockersAndOneRule(t *testing.T) {
	var docker, gradus map[string]any
	if err := json.Unmarshal(dockerProfile, &docker); err != nil {
		t.Fatal(err)
	}
	profile, err := namespacesProfile()
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(profile, &gradus); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(slices.Sorted(maps.Keys(gradus)), slices.Sorted(maps.Keys(docker))) {
		t.Fatalf("gradus's profile has the parts %v, Docker's %v", slices.Sorted(maps.Keys(gradus)), slices.Sorted(maps.Keys(docker)))
	}
	for part := range docker {
		if part != "syscalls" && !reflect.DeepEqual(gradus[part], docker[part]) {
			t.Errorf("the part %s is %v, Docker's %v", part, gradus[part], docker[part])
		}
	}
	ours, theirs := gradus["syscalls"].([]any), docker["syscalls"].([]any)
	if len(ours) != len(theirs)+1 || !reflect.DeepEqual(ours[:len(theirs)], theirs) {
		t.Fatalf("gradus's rules are not Docker's %d and one more: %d", len(theirs), len(ours))
	}
	rule := ours[len(theirs)].(map[string]any)
	if !reflect.DeepEqual(rule["names"], []any{"clone", "setns", "unshare"}) || rule["action"] != "SCMP_ACT_ALLOW" {
		t.Errorf("gradus's rule is %v", rule)
	}
	for part := range rule {
		if part != "names" && part != "action" && part != "comment" {
			t.Errorf("gradus's rule has a condition, %s: %v", part, rule[part])
		}
	}
	for _, name := range []string{"clone3", "mount", "bpf", "perf_event_open"} {
		if slices.Contains(rule["names"].([]any), any(name)) {
			t.Errorf("gradus's rule allows %s", name)
		}
	}
}

// The profile's file is the learner's alone, and the function it gives removes it.
func TestTheProfilesFileIsWrittenAndRemoved(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	path, remove, err := writeProfile()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the file is %v, %v, want one of 0600", info, err)
	}
	written, err := os.ReadFile(path)
	want, _ := namespacesProfile()
	if err != nil || string(written) != string(want) {
		t.Errorf("the file holds %d bytes, %v; want the profile's %d", len(written), err, len(want))
	}
	remove()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the file is left after its removal: %v", err)
	}
}
