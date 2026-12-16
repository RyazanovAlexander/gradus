// Package counter is the example of the Go kit: a lesson's task, a counter that goroutines add to at
// the same time, solved, and the test that checks it as the tutor checks a solution, by go test -race.
package counter

import "sync"

// Counter counts what goroutines add to it at the same time.
type Counter struct {
	mu sync.Mutex
	n  int
}

// Add adds one.
func (c *Counter) Add() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// Value is what has been added.
func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
