package example

import (
	"context"
	"sync"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// What follows deletes a kit of the learner's own (DECISIONS.md, entry 45), on their action: the registry
// takes it out of use at once; then its build ends, and the containers of its courses and of its example;
// then its images and the volume of its cache leave Docker; and then the registry erases the mark of its
// confirmation and its files. A course of the kit stays, and is told as any of a kit that is gone. Where
// Docker does not answer, or refuses, the kit is erased all the same, and the registry keeps the sign of
// its deletion, by which the next gradus, or the learner's action again, removes what Docker holds.

// endLimit is how long the deletion waits for the builds and the containers of the kit to end: each has
// its own bound inside it. A variable, so that a test need not wait as long.
var endLimit = 30 * time.Second

// Delete deletes the kit of the learner's own with the id, whatever its state, and gives what of it stays
// in Docker, nil for nothing, or for a kit never confirmed that a Docker silent holds nothing of, as far as
// gradus knows. A kit that is not there, one of the binary among them, is kits.ErrNoOwn; one
// whose deletion is not over is deleted on. Another error says that the kit was not taken out of use, or
// that its files could not all be erased: the deletion may be asked for again. It ends with gradus, whoever
// asked for it, and once gradus stops it is container.ErrStopping.
func (e *Environment) Delete(id string) (*image.Left, error) {
	done, ok := e.beginDeletion(id)
	if !ok {
		return nil, container.ErrStopping
	}
	defer done()
	removal, err := e.registry.Remove(id)
	if err != nil {
		return nil, err
	}
	left := e.clean(removal.Kit)
	if err := e.registry.Erase(id, left == nil); err != nil {
		return left, err
	}
	if left != nil && left.Silent && !removal.InDocker {
		// Hardly anything is there, and the learner is not alarmed for it: the next start looks.
		e.logf("gradus: Docker did not say whether it holds something of the kit %s, which was deleted and, as far as gradus knows, never confirmed: %s", id, left.Error)
		return nil, nil
	}
	return left, nil
}

// FinishDeletions goes on, in the background, with the deletions an earlier gradus did not end, whose
// files the registry has erased (kits.Registry.Recover): what Docker holds of those kits leaves it.
func (e *Environment) FinishDeletions() {
	for _, kit := range e.registry.Removals() {
		done, ok := e.beginDeletion(kit.ID)
		if !ok {
			return
		}
		go func() {
			defer done()
			if left := e.clean(kit); left != nil {
				e.logf("gradus: something of the kit %s, which was deleted, may be in Docker still, and the next start of gradus removes it: %s", kit.ID, left.Error)
			} else if err := e.registry.Erase(kit.ID, true); err != nil {
				e.logf("gradus: the deletion of the kit %s is not over: %s", kit.ID, err)
			}
		}()
	}
}

// beginDeletion takes the deletion of the kit with the id, once the one before it is over, and gives what
// lets it go; false once gradus stops.
func (e *Environment) beginDeletion(id string) (done func(), ok bool) {
	e.mu.Lock()
	if e.closed || e.ctx.Err() != nil {
		e.mu.Unlock()
		return nil, false
	}
	one, found := e.deleting[id]
	if !found {
		one = &sync.Mutex{}
		e.deleting[id] = one
	}
	e.running.Add(1)
	e.mu.Unlock()
	one.Lock()
	return func() {
		one.Unlock()
		e.running.Done()
	}, true
}

// clean ends what works with the kit, which the registry has taken out of use, and removes what Docker
// holds of it: it gives what stays, nil for nothing.
func (e *Environment) clean(kit kits.Kit) *image.Left {
	still := func() bool { return e.registry.Removing(kit.ID) }
	if !still() {
		return nil
	}
	e.mu.Lock()
	example, containers := e.byKit[kit.ID], e.containers
	delete(e.byKit, kit.ID)
	if example != nil {
		example.cancel()
	}
	e.mu.Unlock()
	ending, cancel := context.WithTimeout(e.ctx, endLimit)
	defer cancel()
	var ends sync.WaitGroup
	ends.Go(func() {
		if err := e.Stop(ending, kit.ID); err != nil {
			e.logf("gradus: the build of the kit %s, which was deleted, did not end: %s", kit.ID, err)
		}
	})
	if containers != nil {
		ends.Go(func() {
			if err := containers.RemoveKit(ending, kit.ID); err != nil {
				e.logf("gradus: the containers of the kit %s, which was deleted, may be there still: %s", kit.ID, err)
			}
		})
	}
	if example != nil {
		ends.Go(func() {
			select {
			case <-example.done:
			case <-ending.Done():
			}
		})
	}
	// The pages see the kit gone before what it ran has ended.
	e.wake(kit.ID)
	ends.Wait()
	return e.Remove(e.ctx, kit, still)
}

// wake tells the pages of the kit with the id, and those of the courses, that the kit is another now.
func (e *Environment) wake(id string) {
	e.Wake(id)
	e.mu.Lock()
	containers := e.containers
	e.mu.Unlock()
	if containers != nil {
		containers.Wake()
	}
}
