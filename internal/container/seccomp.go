package container

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"

	"github.com/RyazanovAlexander/gradus/kits"
)

// dockerProfile is Docker's default profile of seccomp as Docker's repository of profiles holds it,
// byte for byte (DECISIONS.md, entry 44): github.com/moby/profiles, the commit
// 8c7b0d245fcc96dcb12ded02e1c2a976933cda90 of 2026-12-14, seccomp/default.json, 18,182 bytes,
// sha256 3320527d4568265ac97a077609b1bfd4cfd0d789eeb9239b7e094b1526675406, under Apache-2.0, which
// NOTICE gives. A test holds it to that sum; it is raised by hand, with the sum, the commit here and
// the entry.
//
//go:embed seccomp/default.json
var dockerProfile []byte

// namespacesRule is the rule gradus's profile has over Docker's for a kit of namespaces: unshare,
// setns and clone whatever their flags, so that the learner's uid makes user namespaces and, in
// them, networks of its own. clone3, mount and the rest of what Docker keeps for CAP_SYS_ADMIN stay
// refused: glibc falls back to clone when clone3 is refused as Docker refuses it, with ENOSYS.
var namespacesRule = map[string]any{
	"names":   []string{"clone", "setns", "unshare"},
	"action":  "SCMP_ACT_ALLOW",
	"comment": "gradus: a kit's container that widens its boundary by namespaces (gradus's DECISIONS.md, entry 44)",
}

// addrNoRandomize is ADDR_NO_RANDOMIZE of linux/personality.h, the flag of personality by which a
// process turns off the randomization of its own addresses and its children's.
const addrNoRandomize = 0x0040000

// dockerPersonalities are the values of personality Docker's profile allows, each by a rule of its
// own with the value equal: PER_LINUX, PER_LINUX32, UNAME26 and the two together, and 0xffffffff,
// which only asks for the current one. A test holds them to Docker's file.
var dockerPersonalities = []uint64{0x0, 0x8, 0x20000, 0x20008}

// aslrRules are the rules gradus's profile has over Docker's for a kit of aslr: personality with
// ADDR_NO_RANDOMIZE added to each value Docker's allows, the value equal, as Docker's own rules of
// personality are written. ThreadSanitizer and MemorySanitizer start a program again with the flag
// added to the personality it has, PER_LINUX in a container; gdb starts the program it debugs so.
// Every other flag of personality — READ_IMPLIES_EXEC, MMAP_PAGE_ZERO, ADDR_COMPAT_LAYOUT, the
// domains of other systems — stays refused, as Docker refuses it.
func aslrRules() []any {
	rules := make([]any, 0, len(dockerPersonalities))
	for _, value := range dockerPersonalities {
		rules = append(rules, map[string]any{
			"names":   []string{"personality"},
			"action":  "SCMP_ACT_ALLOW",
			"args":    []map[string]any{{"index": 0, "value": value | addrNoRandomize, "op": "SCMP_CMP_EQ"}},
			"comment": "gradus: a kit's container that widens its boundary by aslr (gradus's DECISIONS.md, entry 44)",
		})
	}
	return rules
}

// seccompProfiled says whether the kit's container starts with gradus's profile of seccomp: it
// widens its boundary by a name the profile opens, namespaces or aslr.
func seccompProfiled(c kits.Container) bool {
	return c.Widens(kits.Namespaces) || c.Widens(kits.ASLR)
}

// seccompProfile is gradus's profile of seccomp for a kit's container that widens its boundary by
// the names of c (entry 44): Docker's default, dockerProfile, with the rules of each name after its
// own, namespacesRule for namespaces and aslrRules for aslr, in the order of kits.Widenings, every
// other part as Docker has it.
func seccompProfile(c kits.Container) ([]byte, error) {
	var profile map[string]json.RawMessage
	if err := json.Unmarshal(dockerProfile, &profile); err != nil {
		return nil, fmt.Errorf("docker's profile of seccomp is not JSON: %w", err)
	}
	var rules []json.RawMessage
	if err := json.Unmarshal(profile["syscalls"], &rules); err != nil {
		return nil, fmt.Errorf("docker's profile of seccomp has no list of syscalls: %w", err)
	}
	var ours []any
	for _, name := range c.Widened() {
		switch name {
		case kits.Namespaces:
			ours = append(ours, namespacesRule)
		case kits.ASLR:
			ours = append(ours, aslrRules()...)
		}
	}
	for _, rule := range ours {
		raw, err := json.Marshal(rule)
		if err != nil {
			return nil, err
		}
		rules = append(rules, raw)
	}
	var err error
	if profile["syscalls"], err = json.Marshal(rules); err != nil {
		return nil, err
	}
	return json.Marshal(profile)
}

// writeProfile writes gradus's profile of seccomp for the kit's container into a file of its own in
// the system's folder of temporary files, the learner's alone, for `docker run`: the docker program
// reads the profile from the file its flag names, on the learner's machine, and sends the daemon
// what it read. The file is removed by the function it gives, once `docker run` has returned: the
// daemon keeps the profile with the container, and nothing of it is left on the disk.
func writeProfile(c kits.Container) (string, func(), error) {
	profile, err := seccompProfile(c)
	if err != nil {
		return "", nil, err
	}
	file, err := os.CreateTemp("", "gradus-seccomp-*.json")
	if err != nil {
		return "", nil, fmt.Errorf("the profile of seccomp could not be written: %w", err)
	}
	remove := func() { _ = os.Remove(file.Name()) }
	_, err = file.Write(profile)
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		remove()
		return "", nil, fmt.Errorf("the profile of seccomp could not be written: %w", err)
	}
	return file.Name(), remove, nil
}
