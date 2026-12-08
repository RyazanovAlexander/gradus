//go:build !linux && !darwin

package sandbox

import (
	"context"
	"fmt"
	"os"
	"runtime"
)

// Available says whether commands run here: on this OS gradus has no sandbox, so they do not.
func Available() error {
	return fmt.Errorf("%w: gradus has no sandbox for %s", ErrNone, runtime.GOOS)
}

// run is never reached: Run refuses first.
func run(context.Context, Spec) (Result, error) {
	return Result{}, Available()
}

// Main is the helper of Linux, which this OS has not.
func Main([]string) int {
	_, _ = fmt.Fprintln(os.Stderr, "gradus "+Command+":", Available())
	return 127
}
