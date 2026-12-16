package counter

import (
	"sync"
	"testing"
)

// TestAddFromManyGoroutines adds from goroutines that run at the same time, as the counter's use
// would: a counter that is not safe for them loses an addition, or go test -race reports the race.
func TestAddFromManyGoroutines(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 64 {
		wg.Go(func() {
			for range 100 {
				c.Add()
			}
		})
	}
	wg.Wait()
	if got := c.Value(); got != 6400 {
		t.Fatalf("the counter is %d, want 6400", got)
	}
}
