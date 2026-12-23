package container

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/internal/image"
)

// The limits of a course's container Docker may be unable to hold (DECISIONS.md, entry 44), as
// image.State.Lacks names them.
const (
	lacksMemory = "memory"
	lacksPids   = "pids"
	lacksSwap   = "swap"
)

// daemon is what gradus takes of `docker info` before each start of a container: the memory Docker has,
// which limits it can hold, and whether it is rootless, among its SecurityOptions. A limit it cannot is
// dropped, and the container starts: with no cgroup of its own to write to, as a rootless Docker outside systemd, `docker run` says nothing, and `docker
// inspect` gives the limit that was asked for. `docker info` alone tells, measured (entry 44). A field it
// does not say is nil.
type daemon struct {
	MemTotal    *int64
	MemoryLimit *bool
	SwapLimit   *bool
	PidsLimit   *bool

	SecurityOptions []string
}

// daemon asks Docker for it at each start, so that a change of the memory of Docker Desktop's virtual
// machine, or of the machine's cgroups, is taken at the next one. An answer that leaves any of it unsaid,
// or has too little memory for a limit, is an error.
func (m *Manager) daemon(ctx context.Context) (daemon, error) {
	asked, cancel := context.WithTimeout(ctx, docker.Timeout)
	defer cancel()
	out, err := m.cli.Run(asked, "info", "--format", "{{json .}}")
	switch {
	case err != nil && ctx.Err() == nil && errors.Is(asked.Err(), context.DeadlineExceeded):
		return daemon{}, fmt.Errorf("the daemon did not say how much memory it has and which limits it holds in %v", docker.Timeout)
	case err != nil:
		return daemon{}, fmt.Errorf("the daemon did not say how much memory it has and which limits it holds: %w", err)
	}
	var d daemon
	if err := json.Unmarshal(out, &d); err != nil {
		return daemon{}, fmt.Errorf("the daemon said what `docker info` could not be read from: %w", err)
	}
	switch {
	case d.MemTotal == nil || d.MemoryLimit == nil || d.SwapLimit == nil || d.PidsLimit == nil:
		return daemon{}, errors.New("the daemon did not say, in `docker info`, how much memory it has and which limits it holds")
	case memoryLimit(*d.MemTotal) <= 0:
		return daemon{}, fmt.Errorf("the daemon said it has %d bytes of memory, too little for a limit of a mebibyte", *d.MemTotal)
	}
	return d, nil
}

// limits asks Docker before the start of the box's container, and gives the limit of its memory; a Docker no
// container may start on is an error (refused). One that holds no limit of swap starts it, and its state and
// gradus's log say so: a program short of memory then swaps, and slows the machine, but does not take it.
func (m *Manager) limits(b *box) (int64, error) {
	d, err := m.daemon(b.ctx)
	if err == nil {
		err = d.refused()
	}
	if err != nil {
		return 0, err
	}
	if !*d.SwapLimit {
		m.mu.Lock()
		b.state.Lacks = []string{lacksSwap}
		m.mu.Unlock()
		m.swapSaid.Do(func() {
			m.logf("gradus: Docker on this machine cannot limit the swap of a container: a program short of memory in a course's container swaps, and may slow the machine")
		})
	}
	return memoryLimit(*d.MemTotal), nil
}

// refused is why no container starts on this Docker, nil if one may: in a rootless one a container's
// programs cannot write in the course's workspace (DECISIONS.md, entry 35), whatever its limits; with no
// limit of memory, or of processes, a program run away in the container takes the learner's whole machine.
func (d daemon) refused() error {
	if docker.IsRootless(d.SecurityOptions) {
		return &unsuitedError{image.State{State: image.Unsupported, Cause: docker.CauseRootless, Error: docker.RootlessDetail}}
	}
	var lacks []string
	if !*d.MemoryLimit {
		lacks = append(lacks, lacksMemory)
	}
	if !*d.PidsLimit {
		lacks = append(lacks, lacksPids)
	}
	if len(lacks) == 0 {
		return nil
	}
	of := map[string]string{lacksMemory: "the memory", lacksPids: "the number of processes"}
	var named []string
	for _, limit := range lacks {
		named = append(named, of[limit])
	}
	why := "Docker on this machine cannot limit " + strings.Join(named, " and ") + " of a container, and gradus starts none without that limit"
	return &unsuitedError{image.State{State: NoLimits, Lacks: lacks, Error: why}}
}

// unsuitedError is a start refused because of what Docker here is: the state of the course says why.
type unsuitedError struct {
	state image.State
}

func (e *unsuitedError) Error() string {
	return e.state.Error
}
