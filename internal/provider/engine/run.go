package engine

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
)

// Start starts an engine's process, cmd, made by exec.CommandContext in running: in a group of
// its own, the conversation on its stdin, its stderr kept by stderr, and waitDelay given to
// stderr once the process has ended. It gives the process's stdout. A process that left the group
// would keep the stream open past the call's end, so once running ends the pipe is closed, and
// the reading ends with it. name is the engine's, as an error says it.
func Start(running context.Context, cmd *exec.Cmd, stdin string, stderr *Tail, waitDelay time.Duration, name string) (io.ReadCloser, error) {
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stderr = stderr
	cmd.WaitDelay = waitDelay
	OwnGroup(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", name, err)
	}
	if err := cmd.Start(); err != nil {
		return nil, &provider.FailedError{Detail: "start " + name + ": " + err.Error()}
	}
	context.AfterFunc(running, func() { _ = stdout.Close() })
	return stdout, nil
}

// Read takes an engine's stream line by line, each line not blank to take, up to maxLine long,
// until ended says the stream is done, until it ends, or until take stops the call. name is the
// engine's, as an error says it.
func Read(r io.Reader, maxLine int, ended func() bool, take func([]byte) error, name string) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64<<10), maxLine)
	for !ended() && scanner.Scan() {
		if len(bytes.TrimSpace(scanner.Bytes())) == 0 {
			continue
		}
		if err := take(scanner.Bytes()); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return &provider.FailedError{Detail: "read " + name + "'s stream: " + err.Error()}
	}
	return nil
}
