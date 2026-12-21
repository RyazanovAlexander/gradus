package container

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/kits"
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

// TestTheProfileIsDockersAndTheRulesOfTheNames: gradus's profile is Docker's, every part as Docker
// has it and every rule of Docker's in its place, and after them the rules of the names the kit
// widens its boundary by, in gradus's order: for namespaces one, which allows unshare, setns and
// clone with no condition on their arguments or on the capabilities, clone3 and mount left as Docker
// has them; for aslr one for each value of personality Docker's allows, with ADDR_NO_RANDOMIZE
// added and nothing else. tun adds no rule: it is a device.
func TestTheProfileIsDockersAndTheRulesOfTheNames(t *testing.T) {
	var docker map[string]any
	if err := json.Unmarshal(dockerProfile, &docker); err != nil {
		t.Fatal(err)
	}
	namespaces := map[string]any{"names": []any{"clone", "setns", "unshare"}, "action": "SCMP_ACT_ALLOW"}
	var aslr []map[string]any
	for _, value := range []float64{0x40000, 0x40008, 0x60000, 0x60008} {
		aslr = append(aslr, map[string]any{
			"names": []any{"personality"}, "action": "SCMP_ACT_ALLOW",
			"args": []any{map[string]any{"index": float64(0), "value": value, "op": "SCMP_CMP_EQ"}},
		})
	}
	for name, test := range map[string]struct {
		widen []kits.Widening
		rules []map[string]any
	}{
		"namespaces":         {[]kits.Widening{kits.Namespaces}, []map[string]any{namespaces}},
		"namespaces and tun": {[]kits.Widening{kits.TUN, kits.Namespaces}, []map[string]any{namespaces}},
		"aslr":               {[]kits.Widening{kits.ASLR}, aslr},
		"all three":          {[]kits.Widening{kits.ASLR, kits.TUN, kits.Namespaces}, append([]map[string]any{namespaces}, aslr...)},
	} {
		profile, err := seccompProfile(kits.Container{Widen: test.widen})
		if err != nil {
			t.Fatal(err)
		}
		var gradus map[string]any
		if err := json.Unmarshal(profile, &gradus); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(slices.Sorted(maps.Keys(gradus)), slices.Sorted(maps.Keys(docker))) {
			t.Fatalf("%s: gradus's profile has the parts %v, Docker's %v", name, slices.Sorted(maps.Keys(gradus)), slices.Sorted(maps.Keys(docker)))
		}
		for part := range docker {
			if part != "syscalls" && !reflect.DeepEqual(gradus[part], docker[part]) {
				t.Errorf("%s: the part %s is %v, Docker's %v", name, part, gradus[part], docker[part])
			}
		}
		ours, theirs := gradus["syscalls"].([]any), docker["syscalls"].([]any)
		if len(ours) != len(theirs)+len(test.rules) || !reflect.DeepEqual(ours[:len(theirs)], theirs) {
			t.Fatalf("%s: gradus's rules are not Docker's %d and %d more: %d", name, len(theirs), len(test.rules), len(ours))
		}
		for i, want := range test.rules {
			rule := ours[len(theirs)+i].(map[string]any)
			comment, _ := rule["comment"].(string)
			delete(rule, "comment")
			if !reflect.DeepEqual(rule, want) || !strings.Contains(comment, "entry 44") {
				t.Errorf("%s: gradus's rule %d is %v, %q; want %v", name, i, rule, comment, want)
			}
		}
	}
}

// The values of personality Docker's profile allows are those gradus adds ADDR_NO_RANDOMIZE to,
// and 0xffffffff, which only asks.
func TestTheValuesOfPersonalityAreDockers(t *testing.T) {
	var docker struct {
		Syscalls []struct {
			Names []string
			Args  []struct{ Index, Value uint64 }
		}
	}
	if err := json.Unmarshal(dockerProfile, &docker); err != nil {
		t.Fatal(err)
	}
	var values []uint64
	for _, rule := range docker.Syscalls {
		if slices.Contains(rule.Names, "personality") {
			if len(rule.Args) != 1 || rule.Args[0].Index != 0 {
				t.Fatalf("Docker's rule of personality has the conditions %+v", rule.Args)
			}
			values = append(values, rule.Args[0].Value)
		}
	}
	if want := append(slices.Clone(dockerPersonalities), 0xffffffff); !slices.Equal(values, want) {
		t.Errorf("Docker's profile allows personality with %#x, gradus's rules are written for %#x", values, want)
	}
}

// The profile's file is the learner's alone, holds the profile of the kit's names, and the function
// it gives removes it.
func TestTheProfilesFileIsWrittenAndRemoved(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	kit := kits.Container{Widen: []kits.Widening{kits.Namespaces, kits.ASLR}}
	path, remove, err := writeProfile(kit)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the file is %v, %v, want one of 0600", info, err)
	}
	written, err := os.ReadFile(path)
	want, _ := seccompProfile(kit)
	if err != nil || string(written) != string(want) {
		t.Errorf("the file holds %d bytes, %v; want the profile's %d", len(written), err, len(want))
	}
	remove()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the file is left after its removal: %v", err)
	}
}

// Which kits start with gradus's profile: those of namespaces or aslr, not tun alone, which the
// strict reading refuses anyway, nor none.
func TestWhichKitsHaveTheProfile(t *testing.T) {
	for widen, want := range map[string]bool{"": false, "namespaces": true, "aslr": true, "tun": false, "namespaces tun": true} {
		var names []kits.Widening
		for _, name := range strings.Fields(widen) {
			names = append(names, kits.Widening(name))
		}
		if got := seccompProfiled(kits.Container{Widen: names}); got != want {
			t.Errorf("widen %q: the profile %v, want %v", widen, got, want)
		}
	}
}
