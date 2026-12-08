package sandbox

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// withABI makes the kernel's Landlock look as abi and err say, for the test's length.
func withABI(t *testing.T, abi int, err error) {
	t.Helper()
	saved := landlockABI
	landlockABI = func() (int, error) { return abi, err }
	t.Cleanup(func() { landlockABI = saved })
}

// TestOldLandlock: under Landlock older than ABI 6, or none, nothing runs.
func TestOldLandlock(t *testing.T) {
	for name, kernel := range map[string]struct {
		abi int
		err error
	}{
		"ABI 5":       {5, nil},
		"no Landlock": {0, unix.EOPNOTSUPP},
	} {
		t.Run(name, func(t *testing.T) {
			withABI(t, kernel.abi, kernel.err)
			spec := Spec{Self: "/nonexistent", Dir: t.TempDir(), Argv: []string{"/bin/true"}, Limit: time.Second}
			spec.Write = []string{spec.Dir}
			if _, err := Run(context.Background(), spec); !errors.Is(err, ErrNone) {
				t.Errorf("got %v, want ErrNone", err)
			}
		})
	}
}

// TestHelperRefuses: a helper whose sandbox cannot be set runs nothing, and Run says there is no
// sandbox. The helper, in its own process, sees the kernel as it is; it is told to give a folder
// that is not there, which Landlock cannot take. run is called past resolve, which would refuse it.
func TestHelperRefuses(t *testing.T) {
	need(t)
	l := newLab(t)
	_, err := run(context.Background(), Spec{Self: self(t), Dir: l.workspace, Read: []string{"/nonexistent-gradus"}, Write: []string{l.workspace}, Argv: []string{"/bin/true"}, Limit: time.Minute})
	if !errors.Is(err, ErrNone) {
		t.Errorf("got %v, want ErrNone", err)
	}
}

// TestNoNewGroup: the command cannot leave the group of processes, which the kill at its limit
// reaches.
func TestNoNewGroup(t *testing.T) {
	need(t)
	if _, err := os.Stat("/usr/bin/setsid"); err != nil {
		t.Skip("no setsid here")
	}
	l := newLab(t)
	res, err := Run(context.Background(), l.spec(t, nil, "/usr/bin/setsid", "/bin/true"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.Output), "not permitted") {
		t.Errorf("setsid ran: code %d, %q", res.Code, res.Output)
	}
}

// seccompData is struct seccomp_data, as much of it as the filter reads.
type seccompData struct {
	nr   uint32
	arch uint32
}

// evaluate runs a program of classic BPF of the kinds the filter uses on a call, and gives what
// it returns.
func evaluate(t *testing.T, prog []unix.SockFilter, data seccompData) uint32 {
	t.Helper()
	var acc uint32
	for pc := 0; pc < len(prog); pc++ {
		ins := prog[pc]
		switch ins.Code {
		case loadWord:
			switch ins.K {
			case offsetNr:
				acc = data.nr
			case offsetArch:
				acc = data.arch
			default:
				t.Fatalf("a load at %d", ins.K)
			}
		case jumpEq, jumpGe:
			taken := acc == ins.K
			if ins.Code == jumpGe {
				taken = acc >= ins.K
			}
			if taken {
				pc += int(ins.Jt)
			} else {
				pc += int(ins.Jf)
			}
		case ret:
			return ins.K
		default:
			t.Fatalf("an instruction %#x", ins.Code)
		}
	}
	t.Fatal("the program ran off its end")
	return 0
}

func TestFilter(t *testing.T) {
	if auditArch == 0 {
		t.Skip("no filter for this architecture")
	}
	prog := filter()
	eperm := unix.SECCOMP_RET_ERRNO | uint32(unix.EPERM)
	for _, nr := range refused {
		if got := evaluate(t, prog, seccompData{nr: nr, arch: auditArch}); got != eperm {
			t.Errorf("call %d: %#x, want EPERM", nr, got)
		}
	}
	for _, nr := range []uint32{unix.SYS_READ, unix.SYS_WRITE, unix.SYS_EXECVE, unix.SYS_CLONE, unix.SYS_CONNECT, unix.SYS_OPENAT} {
		if got := evaluate(t, prog, seccompData{nr: nr, arch: auditArch}); got != unix.SECCOMP_RET_ALLOW {
			t.Errorf("call %d: %#x, want it allowed", nr, got)
		}
	}
	if got := evaluate(t, prog, seccompData{nr: unix.SYS_SOCKET, arch: 0x40000003}); got != unix.SECCOMP_RET_KILL_PROCESS {
		t.Errorf("another architecture: %#x, want the process killed", got)
	}
	if hasX32 {
		if got := evaluate(t, prog, seccompData{nr: x32Bit | 41, arch: auditArch}); got != unix.SECCOMP_RET_KILL_PROCESS {
			t.Errorf("x32: %#x, want the process killed", got)
		}
	}
}
