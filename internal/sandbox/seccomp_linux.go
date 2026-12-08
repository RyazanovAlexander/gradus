package sandbox

import "golang.org/x/sys/unix"

// refused are the calls the seccomp filter refuses, with EPERM: every way to make a socket — of
// any family, so no network and no socket file, Docker's or an SSH agent's, is reached —;
// io_uring, which would do what the calls do outside the filter's sight; and leaving the group of
// processes, which would leave a process out of the kill at the command's limit.
var refused = []uint32{
	unix.SYS_SOCKET,
	unix.SYS_SOCKETPAIR,
	unix.SYS_SETSID,
	unix.SYS_SETPGID,
	unix.SYS_IO_URING_SETUP,
	unix.SYS_IO_URING_ENTER,
	unix.SYS_IO_URING_REGISTER,
}

// The parts of a program of classic BPF the filter is made of.
const (
	loadWord = unix.BPF_LD | unix.BPF_W | unix.BPF_ABS
	jumpEq   = unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K
	jumpGe   = unix.BPF_JMP | unix.BPF_JGE | unix.BPF_K
	ret      = unix.BPF_RET | unix.BPF_K
	// The offsets of the call's number and of its architecture in struct seccomp_data.
	offsetNr   = 0
	offsetArch = 4
	// x32Bit marks a call of the x32 ABI on amd64, whose numbers differ.
	x32Bit = 0x40000000
)

// filter is the seccomp program: a call of another architecture than gradus's, or of x32, kills
// the process, since its numbers are other; a call of refused fails with EPERM; the rest pass.
func filter() []unix.SockFilter {
	prog := []unix.SockFilter{
		{Code: loadWord, K: offsetArch},
		{Code: jumpEq, Jt: 1, K: auditArch},
		{Code: ret, K: unix.SECCOMP_RET_KILL_PROCESS},
		{Code: loadWord, K: offsetNr},
	}
	if hasX32 {
		prog = append(prog,
			unix.SockFilter{Code: jumpGe, Jf: 1, K: x32Bit},
			unix.SockFilter{Code: ret, K: unix.SECCOMP_RET_KILL_PROCESS})
	}
	for _, nr := range refused {
		prog = append(prog,
			unix.SockFilter{Code: jumpEq, Jf: 1, K: nr},
			unix.SockFilter{Code: ret, K: unix.SECCOMP_RET_ERRNO | uint32(unix.EPERM)})
	}
	return append(prog, unix.SockFilter{Code: ret, K: unix.SECCOMP_RET_ALLOW})
}
