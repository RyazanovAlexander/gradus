package container

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strconv"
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
// added and nothing else; for perf one that allows perf_event_open of a pid not under 0 with no
// PERF_FLAG_PID_CGROUP, and two that refuse it otherwise by EACCES. tun adds no rule: it is a device.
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
	masked := func(index, mask, value float64) any {
		return map[string]any{"index": index, "value": mask, "valueTwo": value, "op": "SCMP_CMP_MASKED_EQ"}
	}
	perf := []map[string]any{
		{"names": []any{"perf_event_open"}, "action": "SCMP_ACT_ALLOW", "args": []any{masked(1, 0x80000000, 0), masked(4, 4, 0)}},
		{"names": []any{"perf_event_open"}, "action": "SCMP_ACT_ERRNO", "errnoRet": float64(13), "args": []any{masked(1, 0x80000000, 0x80000000)}},
		{"names": []any{"perf_event_open"}, "action": "SCMP_ACT_ERRNO", "errnoRet": float64(13), "args": []any{masked(4, 4, 4)}},
	}
	for name, test := range map[string]struct {
		widen []kits.Widening
		rules []map[string]any
	}{
		"namespaces":         {[]kits.Widening{kits.Namespaces}, []map[string]any{namespaces}},
		"namespaces and tun": {[]kits.Widening{kits.TUN, kits.Namespaces}, []map[string]any{namespaces}},
		"aslr":               {[]kits.Widening{kits.ASLR}, aslr},
		"all three":          {[]kits.Widening{kits.ASLR, kits.TUN, kits.Namespaces}, append([]map[string]any{namespaces}, aslr...)},
		"perf":               {[]kits.Widening{kits.Perf}, perf},
		"all four":           {[]kits.Widening{kits.Perf, kits.ASLR, kits.TUN, kits.Namespaces}, append(append([]map[string]any{namespaces}, aslr...), perf...)},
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

// Which kits start with gradus's profile: those of namespaces, aslr or perf, not tun alone, which the
// strict reading refuses anyway, nor none.
func TestWhichKitsHaveTheProfile(t *testing.T) {
	for widen, want := range map[string]bool{"": false, "namespaces": true, "aslr": true, "tun": false, "namespaces tun": true, "perf": true} {
		var names []kits.Widening
		for _, name := range strings.Fields(widen) {
			names = append(names, kits.Widening(name))
		}
		if got := seccompProfiled(kits.Container{Widen: names}); got != want {
			t.Errorf("widen %q: the profile %v, want %v", widen, got, want)
		}
	}
}

// What gradus's profile does with perf_event_open in a container of perf, read as the filter reads
// it: the rules of the call, but Docker's own for CAP_PERFMON and CAP_SYS_ADMIN, which a container
// of no capability has not, each matching when every condition of its holds. For each pid and flags
// a caller may pass, the bits above the 32 of an int as the caller left them, exactly one action:
// allowed for the caller, pid 0, and a process of the container, the flags of descriptors as they
// come; refused by EACCES for every process of a CPU, pid -1, and of a cgroup.
func TestPerfIsAllowedForAProcessAlone(t *testing.T) {
	profile, err := seccompProfile(kits.Container{Widen: []kits.Widening{kits.Perf}})
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Syscalls []struct {
			Names    []string
			Action   string
			ErrnoRet *uint64
			Args     []struct {
				Index           int
				Value, ValueTwo uint64
				Op              string
			}
			Includes struct{ Caps []string }
		}
	}
	if err := json.Unmarshal(profile, &parsed); err != nil {
		t.Fatal(err)
	}
	action := func(pid, flags uint64) string {
		args := [6]uint64{0x7ffd2000, pid, 0xffffffffffffffff, 0xffffffffffffffff, flags}
		var actions []string
		for _, rule := range parsed.Syscalls {
			if !slices.Contains(rule.Names, "perf_event_open") || len(rule.Includes.Caps) > 0 {
				continue
			}
			matches := true
			for _, arg := range rule.Args {
				if arg.Op != "SCMP_CMP_MASKED_EQ" {
					t.Fatalf("a rule of perf_event_open compares by %s", arg.Op)
				}
				matches = matches && args[arg.Index]&arg.Value == arg.ValueTwo
			}
			if matches {
				said := rule.Action
				if rule.ErrnoRet != nil {
					said += " " + strconv.FormatUint(*rule.ErrnoRet, 10)
				}
				actions = append(actions, said)
			}
		}
		slices.Sort(actions)
		if actions = slices.Compact(actions); len(actions) != 1 {
			return strings.Join(actions, ", ")
		}
		return actions[0]
	}
	const (
		allowed = "SCMP_ACT_ALLOW"
		refused = "SCMP_ACT_ERRNO 13"
	)
	for _, test := range []struct {
		pid, flags uint64
		want       string
	}{
		{0, 0, allowed},
		{0, 8, allowed}, // PERF_FLAG_FD_CLOEXEC, as perf opens its events
		{4242, 8 | 2 | 1, allowed},
		{0x7fffffff, 0, allowed},
		{0xffffffff00000007, 0, allowed}, // a positive int, the bits above it left by the caller
		{0xffffffffffffffff, 0, refused}, // -1 as a long
		{0xffffffff, 8, refused},         // -1 as an int, the bits above it zero
		{0xfffffffe, 0, refused},
		{3, 4, refused}, // PERF_FLAG_PID_CGROUP, the pid a descriptor of a cgroup
		{3, 4 | 8, refused},
		{0xffffffffffffffff, 4, refused},
	} {
		if got := action(test.pid, test.flags); got != test.want {
			t.Errorf("perf_event_open with the pid %#x and the flags %#x: %q, want %q", test.pid, test.flags, got, test.want)
		}
	}
}
