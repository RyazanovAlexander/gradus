//go:build linux && !amd64 && !arm64

package sandbox

// gradus has no filter for this architecture: Available refuses, and nothing runs.
const (
	auditArch = 0
	hasX32    = false
)
