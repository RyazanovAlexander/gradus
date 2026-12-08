package sandbox

import "golang.org/x/sys/unix"

// The architecture the filter takes, and whether it has x32 to refuse.
const (
	auditArch = unix.AUDIT_ARCH_X86_64
	hasX32    = true
)
