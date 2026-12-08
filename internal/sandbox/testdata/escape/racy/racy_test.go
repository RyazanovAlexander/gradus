// Package racy has a data race, which `go test -race` finds in the sandbox too.
package racy

import (
	"sync"
	"testing"
)

func TestRace(t *testing.T) {
	n := 0
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() { n++ })
	}
	wg.Wait()
	t.Log(n)
}
