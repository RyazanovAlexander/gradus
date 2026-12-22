package container

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/kits"
)

// saves is how long the first program of a container has to end by itself, asked by `docker stop`, before
// Docker kills it: code-server ends the save of a file under way.
const saves = 5 * time.Second

// RemoveKit removes the containers of the courses of the kit with the id, one of the learner's own that
// was deleted (DECISIONS.md, entry 45), whatever their versions, whatever page is open or command runs in
// them: a command cut so is ErrAnotherVersion, by which its caller finds that the kit is gone. Each is
// asked to end by itself first. It waits until they, and those of the kit a stop left before, are removed,
// or until ctx ends, and gives why one may be there still; one Docker did not remove is removed when it is
// asked again. The containers of the kit's example are its
// caller's, which gives the example up. Those a gradus before this one left are removed first (clean).
// Nothing of the kit starts after it: a start asks for the kit under the lock this takes once the kit is
// gone.
func (m *Manager) RemoveKit(ctx context.Context, id string) error {
	select {
	case <-m.cleaned:
	case <-ctx.Done():
		return ctx.Err()
	}
	m.mu.Lock()
	var left []*box
	for _, c := range m.courses {
		if isExample(c.id) {
			continue
		}
		if c.leaving != nil && c.leaving.kit.ID == id {
			left = append(left, c.leaving)
		}
		b := c.box
		if b == nil || b.kit.ID != id || m.ending() {
			continue
		}
		left = append(left, b)
		c.box = nil
		c.notify()
		if b.ended {
			continue // It crashed, and is removed by the one that ended it.
		}
		c.leaving = b
		b.stopping = true
		created := b.created
		m.running.Add(1)
		go func() {
			defer m.running.Done()
			if created {
				_ = m.docker(m.ctx, saves+docker.Timeout, "stop", "-t", strconv.Itoa(int(saves.Seconds())), b.name)
			}
			m.stop(c, b)
		}()
	}
	for course, kit := range m.stuck {
		if c := m.course(course); kit == id && c.box == nil && c.leaving == nil && !m.ending() {
			left = append(left, m.unstick(c, kit))
		} else {
			// Another container of the course has the name, or takes it, and this one is in its way: the
			// start of that one removes it, or fails.
			m.forget(c)
		}
	}
	m.mu.Unlock()
	var errs []error
	for _, b := range left {
		select {
		case <-b.gone:
			if b.removeErr != nil {
				errs = append(errs, fmt.Errorf("the container %s was not removed: %w", b.name, b.removeErr))
			}
		case <-ctx.Done():
			errs = append(errs, fmt.Errorf("the container %s was not removed in time: %w", b.name, ctx.Err()))
		}
	}
	return errors.Join(errs...)
}

// unstick removes, in the background, the container of the course that Docker did not remove before, of
// the kit with the id, and gives it: it leaves the course as any that was stopped, so that a start waits
// for it, and is not removed in its place. mu is held, and gradus does not stop.
func (m *Manager) unstick(c *course, kit string) *box {
	ctx, cancel := context.WithCancel(m.ctx)
	b := &box{
		name:     Name(m.uid, c.id),
		kit:      kits.Kit{ID: kit},
		created:  true,
		stopping: true,
		ctx:      ctx,
		cancel:   cancel,
		gone:     make(chan struct{}),
	}
	b.transport = m.transport(b)
	c.leaving = b
	m.running.Add(1)
	go func() {
		defer m.running.Done()
		m.end(c, b, nil)
	}()
	return b
}

// deletedKit says whether the kit, one of the learner's own, is there no more.
func (m *Manager) deletedKit(kit kits.Kit) bool {
	return kit.Own() && m.named != nil && m.named(kit.ID).Standing == kits.Gone
}
