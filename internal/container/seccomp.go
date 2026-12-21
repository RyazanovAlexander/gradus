package container

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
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

// namespacesRule is the one rule gradus's profile has over Docker's: unshare, setns and clone
// whatever their flags, so that the learner's uid makes user namespaces and, in them, networks of
// its own. clone3, mount and the rest of what Docker keeps for CAP_SYS_ADMIN stay refused: glibc
// falls back to clone when clone3 is refused as Docker refuses it, with ENOSYS.
var namespacesRule = map[string]any{
	"names":   []string{"clone", "setns", "unshare"},
	"action":  "SCMP_ACT_ALLOW",
	"comment": "gradus: a kit's container that widens its boundary by namespaces (gradus's DECISIONS.md, entry 44)",
}

// namespacesProfile is gradus's profile of seccomp for a kit of namespaces (entry 44): Docker's
// default, dockerProfile, with namespacesRule after its own rules, every other part as Docker has it.
func namespacesProfile() ([]byte, error) {
	var profile map[string]json.RawMessage
	if err := json.Unmarshal(dockerProfile, &profile); err != nil {
		return nil, fmt.Errorf("docker's profile of seccomp is not JSON: %w", err)
	}
	var rules []json.RawMessage
	if err := json.Unmarshal(profile["syscalls"], &rules); err != nil {
		return nil, fmt.Errorf("docker's profile of seccomp has no list of syscalls: %w", err)
	}
	rule, err := json.Marshal(namespacesRule)
	if err != nil {
		return nil, err
	}
	if profile["syscalls"], err = json.Marshal(append(rules, rule)); err != nil {
		return nil, err
	}
	return json.Marshal(profile)
}

// writeProfile writes gradus's profile of seccomp into a file of its own in the system's folder of
// temporary files, the learner's alone, for `docker run`: the docker program reads the profile from
// the file its flag names, on the learner's machine, and sends the daemon what it read. The file is
// removed by the function it gives, once `docker run` has returned: the daemon keeps the profile
// with the container, and nothing of it is left on the disk.
func writeProfile() (string, func(), error) {
	profile, err := namespacesProfile()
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
