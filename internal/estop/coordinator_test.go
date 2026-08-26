package estop

import (
	"sync"
	"testing"
)

// resetWhileNewOverloadSurfaces reproduces the reported race deterministically:
// the reset probe fires a fresh overload exactly in the window between the
// safety check and the latch clear. Before the fix, Reset() checked active
// alarms once under a read lock, released the lock, ran the probe, then
// cleared the latch using the STALE result — so it returned true (armed) even
// though the alarm list now held an active event. After the fix, active alarms
// are re-checked under the write lock immediately before the latch is cleared,
// so the surfaced overload is observed and Reset() returns false.
func TestResetWhileNewOverloadSurfaces(t *testing.T) {
	c := NewController()
	c.SetResetProbe(func() {
		// Simulate a new overload surfacing during the reset window. The probe
		// runs outside the controller lock, so this Trigger can acquire it.
		c.Trigger("overload", "hoist", 1)
	})

	ok := c.Reset()
	if ok {
		t.Fatalf("Reset() returned true while an active alarm surfaced during the window")
	}
	if c.Armed() {
		t.Fatalf("controller armed while an active alarm exists")
	}
	if active := c.Active(); len(active) != 1 {
		t.Fatalf("expected 1 active alarm after refused reset, got %d", len(active))
	}
}

// resetRejectsConcurrentTrigger stresses the race with real concurrency: many
// reset attempts race against many triggers. The invariant is that whenever
// Armed() reports true there must be zero active alarms — the controller can
// never be armed with a live event in the list.
func TestResetRejectsConcurrentTrigger(t *testing.T) {
	c := NewController()

	var wg sync.WaitGroup
	const workers = 64
	wg.Add(workers * 2)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			c.Trigger("overload", "hoist", 1)
		}()
		go func() {
			defer wg.Done()
			if c.Reset() {
				// Every successful reset must observe an empty alarm list:
				// the safety check and latch clear are now atomic.
				if active := c.Active(); len(active) != 0 {
					t.Errorf("Reset() returned true but %d active alarms remain", len(active))
				}
			}
		}()
	}
	wg.Wait()
}
