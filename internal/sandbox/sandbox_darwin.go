package sandbox

import (
	_ "embed"
	"fmt"
	"os/exec"
	"sync"
)

// sandboxExec is macOS's sandbox: deprecated by Apple, with no public replacement (DECISIONS.md,
// entry 31). If a release drops it, Available refuses there.
const sandboxExec = "/usr/bin/sandbox-exec"

// profile is the sandbox's profile: what a command may reach, the folders of the spec given as
// its parameters, never written into its text.
//
//go:embed profile.sb
var profile string

// available is whether sandbox-exec takes a profile here, asked once.
var available = sync.OnceValue(func() error {
	if err := exec.Command(sandboxExec, "-p", "(version 1)(allow default)", "/usr/bin/true").Run(); err != nil {
		return fmt.Errorf("%w: %s does not run (%w)", ErrNone, sandboxExec, err)
	}
	return nil
})

// Available says whether commands run here: nil, or ErrNone with the reason.
func Available() error {
	return available()
}

// maxFolders is how many folders of each kind the profile reads.
const maxFolders = 4

// child is the command under sandbox-exec, with the profile and the folders as its parameters,
// WRITE0… and READ0…, which the profile reads up to the count it knows. macOS has no call to leave
// the group of processes refused, as the filter of Linux refuses it.
func child(write, read, argv []string) (*exec.Cmd, error) {
	if err := Available(); err != nil {
		return nil, err
	}
	if len(write) > maxFolders || len(read) > maxFolders {
		return nil, fmt.Errorf("%w: the profile takes %d folders of each kind at most", ErrNone, maxFolders)
	}
	args := []string{"-p", profile}
	for i := range maxFolders {
		args = append(args, "-D", fmt.Sprintf("WRITE%d=%s", i, folder(write, i)), "-D", fmt.Sprintf("READ%d=%s", i, folder(read, i)))
	}
	args = append(append(args, "--"), argv...)
	return exec.Command(sandboxExec, args...), nil
}

// folder is the i-th folder, or, past the last, a path no folder has: the profile's rule on it
// gives nothing.
func folder(folders []string, i int) string {
	if i < len(folders) {
		return folders[i]
	}
	return "/var/empty/gradus-none"
}
