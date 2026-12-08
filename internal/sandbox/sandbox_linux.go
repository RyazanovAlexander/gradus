package sandbox

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

// MinABI is the oldest Landlock the sandbox takes: ABI 6, Linux 6.12, the first that scopes signals
// and abstract sockets. Under an older one the boundary would hold in part, so it counts as none.
const MinABI = 6

// landlockABI is the kernel's Landlock ABI; an error if it has none or has it switched off.
var landlockABI = func() (int, error) {
	abi, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	if errno != 0 {
		return 0, errno
	}
	return int(abi), nil
}

// Available says whether commands run here: nil, or ErrNone with the reason.
func Available() error {
	if auditArch == 0 {
		return fmt.Errorf("%w: gradus has no seccomp filter for %s", ErrNone, runtime.GOARCH)
	}
	abi, err := landlockABI()
	if err != nil {
		return fmt.Errorf("%w: the kernel has no Landlock, or has it switched off (%w)", ErrNone, err)
	}
	if abi < MinABI {
		return fmt.Errorf("%w: the kernel's Landlock is at ABI %d, and the sandbox needs %d at least (Linux 6.12)", ErrNone, abi, MinABI)
	}
	return nil
}

// The rights of Landlock the sandbox handles, so that what a rule does not give is refused: every
// right of the files up to ABI 6, connecting and binding over TCP, and the two scopes of ABI 6.
const (
	fsAll = unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_WRITE_FILE |
		unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_READ_DIR |
		unix.LANDLOCK_ACCESS_FS_REMOVE_DIR | unix.LANDLOCK_ACCESS_FS_REMOVE_FILE |
		unix.LANDLOCK_ACCESS_FS_MAKE_CHAR | unix.LANDLOCK_ACCESS_FS_MAKE_DIR |
		unix.LANDLOCK_ACCESS_FS_MAKE_REG | unix.LANDLOCK_ACCESS_FS_MAKE_SOCK |
		unix.LANDLOCK_ACCESS_FS_MAKE_FIFO | unix.LANDLOCK_ACCESS_FS_MAKE_BLOCK |
		unix.LANDLOCK_ACCESS_FS_MAKE_SYM | unix.LANDLOCK_ACCESS_FS_REFER |
		unix.LANDLOCK_ACCESS_FS_TRUNCATE | unix.LANDLOCK_ACCESS_FS_IOCTL_DEV
	netAll   = unix.LANDLOCK_ACCESS_NET_BIND_TCP | unix.LANDLOCK_ACCESS_NET_CONNECT_TCP
	scopeAll = unix.LANDLOCK_SCOPE_ABSTRACT_UNIX_SOCKET | unix.LANDLOCK_SCOPE_SIGNAL

	// fileRights are the rights a rule on a file, not a folder, may give.
	fileRights = unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_WRITE_FILE |
		unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_TRUNCATE |
		unix.LANDLOCK_ACCESS_FS_IOCTL_DEV
	// readRights read files and folders and run programs.
	readRights = unix.LANDLOCK_ACCESS_FS_EXECUTE | unix.LANDLOCK_ACCESS_FS_READ_FILE |
		unix.LANDLOCK_ACCESS_FS_READ_DIR
	// nullRights are /dev/null's: read it, write it, open it truncated, ask it whether it is a
	// terminal.
	nullRights = unix.LANDLOCK_ACCESS_FS_READ_FILE | unix.LANDLOCK_ACCESS_FS_WRITE_FILE |
		unix.LANDLOCK_ACCESS_FS_TRUNCATE | unix.LANDLOCK_ACCESS_FS_IOCTL_DEV
)

// system are the folders every command reads and runs programs from: the system's programs and
// libraries and its settings. Those a system lacks are passed over. /proc is not among them: a
// program starts without it, and it shows the command lines of the learner's other processes.
var system = []string{"/usr", "/bin", "/sbin", "/lib", "/lib32", "/lib64", "/libx32", "/etc"}

// devNull is the one file outside the folders of the spec that the command writes.
const devNull = "/dev/null"

// child is the command, to be started from this thread, which it binds first: no_new_privs,
// Landlock and the seccomp filter, which a process forked from the thread inherits. The caller has
// locked the goroutine to the thread.
func child(write, read, argv []string) (*exec.Cmd, error) {
	if err := restrict(write, read); err != nil {
		return nil, err
	}
	return exec.Command(argv[0], argv[1:]...), nil
}

// restrict binds this thread, and what it starts, to the sandbox. A failure is ErrNone.
func restrict(write, read []string) error {
	if err := Available(); err != nil {
		return err
	}
	if err := bind(write, read); err != nil {
		return fmt.Errorf("%w: %w", ErrNone, err)
	}
	return nil
}

func bind(write, read []string) error {
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("no_new_privs: %w", err)
	}
	attr := unix.LandlockRulesetAttr{Access_fs: fsAll, Access_net: netAll, Scoped: scopeAll}
	fd, _, errno := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&attr)), unsafe.Sizeof(attr), 0)
	if errno != 0 {
		return fmt.Errorf("a ruleset of Landlock: %w", errno)
	}
	ruleset := int(fd)
	defer func() { _ = unix.Close(ruleset) }()
	for _, path := range system {
		if err := allow(ruleset, path, readRights); err != nil && !errors.Is(err, unix.ENOENT) {
			return err
		}
	}
	for _, path := range read {
		if err := allow(ruleset, path, readRights); err != nil {
			return err
		}
	}
	for _, path := range write {
		if err := allow(ruleset, path, fsAll); err != nil {
			return err
		}
	}
	if err := allow(ruleset, devNull, nullRights); err != nil {
		return err
	}
	if _, _, errno := unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, uintptr(ruleset), 0, 0); errno != 0 {
		return fmt.Errorf("the kernel refused to restrict by Landlock: %w", errno)
	}
	prog := filter()
	fprog := unix.SockFprog{Len: uint16(len(prog)), Filter: &prog[0]}
	if _, _, errno := unix.Syscall(unix.SYS_SECCOMP, unix.SECCOMP_SET_MODE_FILTER, 0, uintptr(unsafe.Pointer(&fprog))); errno != 0 {
		return fmt.Errorf("the seccomp filter was refused: %w", errno)
	}
	return nil
}

// allow gives the rights beneath path, those of a file alone when it is a file.
func allow(ruleset int, path string, rights uint64) error {
	fd, err := unix.Open(path, unix.O_PATH|unix.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	defer func() { _ = unix.Close(fd) }()
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if stat.Mode&unix.S_IFMT != unix.S_IFDIR {
		rights &= fileRights
	}
	rule := unix.LandlockPathBeneathAttr{Allowed_access: rights, Parent_fd: int32(fd)}
	if _, _, errno := unix.Syscall6(unix.SYS_LANDLOCK_ADD_RULE, uintptr(ruleset), unix.LANDLOCK_RULE_PATH_BENEATH, uintptr(unsafe.Pointer(&rule)), 0, 0, 0); errno != 0 {
		return fmt.Errorf("a rule of Landlock for %s: %w", path, errno)
	}
	return nil
}
